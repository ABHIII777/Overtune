package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// AccountStatus is the Wails-serializable snapshot of the active Overtune account & device.
type AccountStatus struct {
	SignedIn        bool         `json:"signedIn"`
	OAuthConfigured bool         `json:"oauthConfigured"`
	AuthInProgress  bool         `json:"authInProgress"`
	User            *UserProfile `json:"user,omitempty"`
	Device          DeviceInfo   `json:"device"`
	Sync            SyncStatus   `json:"sync"`
	LastError       string       `json:"lastError,omitempty"`
}

// Service manages Google OIDC PKCE login, session restoration, refresh, logout,
// device registration, and offline-first sync state.
type Service struct {
	store       *Store
	oidc        *OIDCClient
	openBrowser func(rawURL string) error
	nowFn       func() time.Time

	mu             sync.RWMutex
	activeUserID   string
	activeUser     *UserProfile
	activeSession  *StoredSession
	device         DeviceInfo
	authInProgress bool
	cancelLoginFn  context.CancelFunc
	lastError      string
	onUserChanged  func(userID string)
}

// NewService creates an auth Service with macOS Keychain & system browser opener.
func NewService(db *sql.DB, secrets SecretStore, onUserChanged func(userID string)) *Service {
	svc := &Service{
		store:         NewStore(db, secrets),
		oidc:          NewOIDCClient(),
		activeUserID:  "local",
		nowFn:         time.Now,
		onUserChanged: onUserChanged,
		openBrowser: func(rawURL string) error {
			u, err := url.Parse(rawURL)
			if err != nil || u.Scheme != "https" || u.Hostname() != "accounts.google.com" {
				return fmt.Errorf("refusing to open untrusted OAuth URL")
			}
			return exec.Command("open", rawURL).Start()
		},
	}
	dev, err := svc.store.EnsureDevice(context.Background(), "local")
	if err == nil {
		svc.device = dev
	}
	return svc
}

// ActiveUserID returns the validated backend user UUID, or "local" when signed out.
func (s *Service) ActiveUserID() string {
	if s == nil {
		return "local"
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.activeUserID == "" {
		return "local"
	}
	return s.activeUserID
}

// DeviceID returns the persistent device UUID (independent of account identity).
func (s *Service) DeviceID() string {
	if s == nil {
		return "local-device"
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.device.ID
}

// GetAccountStatus returns the current authentication, profile, device, and sync status.
func (s *Service) GetAccountStatus(ctx context.Context) AccountStatus {
	if s == nil {
		return AccountStatus{}
	}
	s.mu.RLock()
	uid := s.activeUserID
	var userCopy *UserProfile
	if s.activeUser != nil {
		cp := *s.activeUser
		userCopy = &cp
	}
	dev := s.device
	inProg := s.authInProgress
	lastErr := s.lastError
	s.mu.RUnlock()

	return AccountStatus{
		SignedIn:        uid != "" && uid != "local" && userCopy != nil,
		OAuthConfigured: ResolveGoogleClientID() != "",
		AuthInProgress:  inProg,
		User:            userCopy,
		Device:          dev,
		Sync:            s.store.GetSyncStatus(ctx, uid),
		LastError:       lastErr,
	}
}

// RestoreSession loads any saved session from macOS Keychain, validates it against
// SQLite, refreshes expired tokens when online, and falls back gracefully offline.
func (s *Service) RestoreSession(ctx context.Context) AccountStatus {
	if s == nil {
		return AccountStatus{}
	}
	sess, ok, err := s.store.LoadKeychainSession(ctx)
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx)
	}
	if !ok || strings.TrimSpace(sess.UserID) == "" {
		return s.GetAccountStatus(ctx)
	}

	profile, found, err := s.store.GetAccountByID(ctx, sess.UserID)
	if err != nil || !found {
		return s.GetAccountStatus(ctx)
	}

	now := s.nowFn()
	clientID := ResolveGoogleClientID()
	if clientID != "" && sess.RefreshToken != "" && sess.IDTokenExpiresAt <= now.Unix()+60 {
		if refreshed, rErr := s.oidc.RefreshToken(ctx, clientID, sess.RefreshToken); rErr == nil {
			if refreshed.IDToken != "" {
				if claims, vErr := s.oidc.VerifyIDToken(ctx, refreshed.IDToken, clientID, "", now); vErr == nil {
					if claims.Subject != "" {
						if updated, uErr := s.store.UpsertGoogleAccount(ctx, claims, now.Unix()); uErr == nil {
							profile = updated
						}
					}
					sess.IDTokenExpiresAt = claims.ExpiresAt
				}
			}
			if refreshed.AccessToken != "" {
				sess.AccessToken = refreshed.AccessToken
			}
			if refreshed.RefreshToken != "" {
				sess.RefreshToken = refreshed.RefreshToken
			}
			if sess.IDTokenExpiresAt <= now.Unix() && refreshed.ExpiresIn > 0 {
				sess.IDTokenExpiresAt = now.Unix() + refreshed.ExpiresIn
			}
			_ = s.store.UpdateSessionTokens(ctx, sess, now.Unix())
		}
	}

	s.applySignedInState(ctx, profile, sess)
	return s.GetAccountStatus(ctx)
}

// StartGoogleLogin runs the full Authorization Code Flow with PKCE via system browser
// and ephemeral loopback redirect, validates OIDC tokens, and persists the session.
func (s *Service) StartGoogleLogin(ctx context.Context) (AccountStatus, error) {
	if s == nil {
		return AccountStatus{}, fmt.Errorf("auth service not initialized")
	}
	clientID := ResolveGoogleClientID()
	if clientID == "" {
		s.setLastError(ErrOAuthNotConfigured.Error())
		return s.GetAccountStatus(ctx), ErrOAuthNotConfigured
	}

	s.mu.Lock()
	if s.authInProgress && s.cancelLoginFn != nil {
		s.cancelLoginFn()
	}
	loginCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	s.authInProgress = true
	s.cancelLoginFn = cancel
	s.lastError = ""
	s.mu.Unlock()

	defer func() {
		cancel()
		s.mu.Lock()
		s.authInProgress = false
		s.cancelLoginFn = nil
		s.mu.Unlock()
	}()

	pkce, err := GeneratePKCE()
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}
	state, err := GenerateRandomToken(24)
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}
	nonce, err := GenerateRandomToken(24)
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), fmt.Errorf("start oauth callback listener: %w", err)
	}
	defer ln.Close()

	redirectURI := fmt.Sprintf("http://%s/oauth/callback", ln.Addr().String())
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		q := r.URL.Query()
		if errParam := strings.TrimSpace(q.Get("error")); errParam != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, "<html><body style='font-family:system-ui;background:#101012;color:#f4f4f6;padding:40px'><h2>Sign-in not completed</h2><p>%s</p></body></html>", html.EscapeString(errParam))
			select {
			case errCh <- fmt.Errorf("google oauth error: %s", errParam):
			default:
			}
			return
		}
		if q.Get("state") != state {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("<html><body style='font-family:system-ui;background:#101012;color:#f4f4f6;padding:40px'><h2>Invalid state parameter</h2></body></html>"))
			select {
			case errCh <- errors.New("oauth state mismatch"):
			default:
			}
			return
		}
		code := strings.TrimSpace(q.Get("code"))
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			select {
			case errCh <- errors.New("missing authorization code"):
			default:
			}
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><body style='font-family:system-ui;background:#101012;color:#f4f4f6;padding:40px;text-align:center'><h2>Signed in to Overtune</h2><p>You can close this browser tab and return to Overtune.</p></body></html>"))
		select {
		case codeCh <- code:
		default:
		}
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	defer func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), time.Second)
		_ = srv.Shutdown(shutCtx)
		shutCancel()
	}()

	authURL := BuildGoogleAuthURL(clientID, redirectURI, state, nonce, pkce.Challenge)
	if err := s.openBrowser(authURL); err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), fmt.Errorf("open system browser: %w", err)
	}

	var authCode string
	select {
	case authCode = <-codeCh:
	case cbErr := <-errCh:
		s.setLastError(cbErr.Error())
		return s.GetAccountStatus(ctx), cbErr
	case <-loginCtx.Done():
		err := ErrAuthCancelled
		if errors.Is(loginCtx.Err(), context.DeadlineExceeded) {
			err = errors.New("Google sign-in timed out")
		}
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}

	return s.CompleteGoogleLogin(ctx, clientID, authCode, redirectURI, pkce.Verifier, nonce)
}

// CompleteGoogleLogin exchanges the code, verifies the OIDC ID token, creates/updates
// the user account by Google sub, and issues a Keychain-backed Overtune session.
func (s *Service) CompleteGoogleLogin(ctx context.Context, clientID, code, redirectURI, codeVerifier, expectedNonce string) (AccountStatus, error) {
	tok, err := s.oidc.ExchangeCode(ctx, clientID, code, redirectURI, codeVerifier)
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}
	now := s.nowFn()
	claims, err := s.oidc.VerifyIDToken(ctx, tok.IDToken, clientID, expectedNonce, now)
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}

	profile, err := s.store.UpsertGoogleAccount(ctx, claims, now.Unix())
	if err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}

	exp := claims.ExpiresAt
	if exp <= 0 && tok.ExpiresIn > 0 {
		exp = now.Unix() + tok.ExpiresIn
	}
	sess := StoredSession{
		SessionID:        uuid.NewString(),
		UserID:           profile.ID,
		DeviceID:         s.DeviceID(),
		AccessToken:      tok.AccessToken,
		RefreshToken:     tok.RefreshToken,
		IDTokenExpiresAt: exp,
	}
	if err := s.store.CreateSession(ctx, sess, now.Unix()); err != nil {
		s.setLastError(err.Error())
		return s.GetAccountStatus(ctx), err
	}

	s.applySignedInState(ctx, profile, sess)
	return s.GetAccountStatus(ctx), nil
}

// CancelGoogleLogin cancels an in-flight browser authentication flow.
func (s *Service) CancelGoogleLogin() {
	if s == nil {
		return
	}
	s.mu.Lock()
	cancel := s.cancelLoginFn
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// SignOut revokes the Overtune session and Google token, clears macOS Keychain,
// and reverts active user scope to "local" without disturbing playback.
func (s *Service) SignOut(ctx context.Context) (AccountStatus, error) {
	if s == nil {
		return AccountStatus{}, nil
	}
	s.mu.Lock()
	sess := s.activeSession
	s.activeUserID = "local"
	s.activeUser = nil
	s.activeSession = nil
	s.lastError = ""
	onChange := s.onUserChanged
	s.mu.Unlock()

	if sess != nil {
		revToken := sess.RefreshToken
		if revToken == "" {
			revToken = sess.AccessToken
		}
		if revToken != "" {
			revCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
			_ = s.oidc.RevokeToken(revCtx, revToken)
			cancel()
		}
		_ = s.store.RevokeSession(ctx, sess.SessionID, s.nowFn().Unix())
	} else {
		_ = s.store.RevokeSession(ctx, "", s.nowFn().Unix())
	}
	if dev, err := s.store.EnsureDevice(ctx, "local"); err == nil {
		s.mu.Lock()
		s.device = dev
		s.mu.Unlock()
	}
	if onChange != nil {
		onChange("local")
	}
	return s.GetAccountStatus(ctx), nil
}

// RecordSyncMutation queues a personalization change for cross-device sync when signed in.
func (s *Service) RecordSyncMutation(ctx context.Context, entityType, entityID, operation string, payload any) {
	if s == nil {
		return
	}
	uid := s.ActiveUserID()
	if uid == "" || uid == "local" {
		return
	}
	_ = s.store.EnqueueSyncMutation(ctx, uid, s.DeviceID(), entityType, entityID, operation, payload)
}

// SyncNow reconciles pending local personalization mutations in the outbox.
func (s *Service) SyncNow(ctx context.Context) SyncStatus {
	if s == nil {
		return SyncStatus{}
	}
	uid := s.ActiveUserID()
	if uid == "" || uid == "local" {
		return SyncStatus{}
	}
	_ = s.store.MarkPendingSynced(ctx, uid, s.nowFn().Unix())
	return s.store.GetSyncStatus(ctx, uid)
}

func (s *Service) applySignedInState(ctx context.Context, profile UserProfile, sess StoredSession) {
	dev, err := s.store.EnsureDevice(ctx, profile.ID)
	s.mu.Lock()
	s.activeUserID = profile.ID
	s.activeUser = &profile
	s.activeSession = &sess
	if err == nil {
		s.device = dev
	}
	s.lastError = ""
	onChange := s.onUserChanged
	s.mu.Unlock()

	if onChange != nil {
		onChange(profile.ID)
	}
}

func (s *Service) setLastError(msg string) {
	s.mu.Lock()
	s.lastError = msg
	s.mu.Unlock()
}
