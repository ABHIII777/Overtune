package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"overtune/internal/recommendations"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
)

func signTestJWT(t *testing.T, priv *rsa.PrivateKey, kid string, claims IDTokenClaims) string {
	t.Helper()
	hdrBytes, _ := json.Marshal(jwtHeader{Alg: "RS256", Kid: kid, Typ: "JWT"})
	claimsBytes, _ := json.Marshal(claims)
	signingInput := base64.RawURLEncoding.EncodeToString(hdrBytes) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)
	sum := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatalf("sign jwt: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestPKCEAndIDTokenVerification(t *testing.T) {
	pkce, err := GeneratePKCE()
	if err != nil {
		t.Fatalf("GeneratePKCE: %v", err)
	}
	if len(pkce.Verifier) < 43 || pkce.Challenge == "" || pkce.Verifier == pkce.Challenge {
		t.Fatalf("invalid PKCE pair")
	}

	authURL := BuildGoogleAuthURL("test-client-id", "http://127.0.0.1:9999/oauth/callback", "st1", "nc1", pkce.Challenge)
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse authURL: %v", err)
	}
	q := parsed.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("scope") != "openid profile email" || q.Get("client_secret") != "" {
		t.Fatalf("unexpected auth URL query: %v", q)
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa key: %v", err)
	}
	const kid = "test-kid-1"
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nB64 := base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes())
		eBytes := big.NewInt(int64(priv.PublicKey.E)).Bytes()
		eB64 := base64.RawURLEncoding.EncodeToString(eBytes)
		w.Header().Set("Cache-Control", "public, max-age=300")
		_ = json.NewEncoder(w).Encode(jwksResponse{
			Keys: []jwkKey{{Kty: "RSA", Alg: "RS256", Use: "sig", Kid: kid, N: nB64, E: eB64}},
		})
	}))
	defer jwksSrv.Close()

	client := &OIDCClient{
		HTTPClient:   jwksSrv.Client(),
		JWKSEndpoint: jwksSrv.URL,
		cachedKeys:   make(map[string]*rsa.PublicKey),
	}

	now := time.Unix(1700000000, 0)
	validClaims := IDTokenClaims{
		Issuer:        "https://accounts.google.com",
		Subject:       "google-sub-123",
		Audience:      "test-client-id",
		ExpiresAt:     now.Add(time.Hour).Unix(),
		IssuedAt:      now.Unix(),
		Nonce:         "nc1",
		Email:         "user@example.com",
		EmailVerified: true,
		Name:          "Test Listener",
		Picture:       "https://example.com/avatar.png",
	}

	validJWT := signTestJWT(t, priv, kid, validClaims)
	got, err := client.VerifyIDToken(context.Background(), validJWT, "test-client-id", "nc1", now)
	if err != nil {
		t.Fatalf("expected valid ID token to pass, got %v", err)
	}
	if got.Subject != "google-sub-123" || got.Email != "user@example.com" {
		t.Fatalf("unexpected claims: %+v", got)
	}

	// Tampered signature must fail
	tampered := validJWT[:len(validJWT)-4] + "AAAA"
	if _, err := client.VerifyIDToken(context.Background(), tampered, "test-client-id", "nc1", now); err == nil {
		t.Fatalf("expected tampered JWT to fail")
	}

	// Wrong nonce, audience, issuer, and expired token must fail
	badNonce := validClaims
	badNonce.Nonce = "wrong"
	if _, err := client.VerifyIDToken(context.Background(), signTestJWT(t, priv, kid, badNonce), "test-client-id", "nc1", now); err == nil {
		t.Fatalf("expected nonce mismatch to fail")
	}

	badAud := validClaims
	badAud.Audience = "other-client"
	if _, err := client.VerifyIDToken(context.Background(), signTestJWT(t, priv, kid, badAud), "test-client-id", "nc1", now); err == nil {
		t.Fatalf("expected audience mismatch to fail")
	}

	badIss := validClaims
	badIss.Issuer = "https://evil.example.com"
	if _, err := client.VerifyIDToken(context.Background(), signTestJWT(t, priv, kid, badIss), "test-client-id", "nc1", now); err == nil {
		t.Fatalf("expected issuer mismatch to fail")
	}

	expired := validClaims
	expired.ExpiresAt = now.Add(-5 * time.Minute).Unix()
	if _, err := client.VerifyIDToken(context.Background(), signTestJWT(t, priv, kid, expired), "test-client-id", "nc1", now); err == nil {
		t.Fatalf("expected expired token to fail")
	}
}

func TestGooglePKCEFlowAccountIsolationAndSessionLifecycle(t *testing.T) {
	t.Setenv("OVERTUNE_GOOGLE_CLIENT_ID", "desktop-client-id")

	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa key: %v", err)
	}
	const kid = "k1"
	now := time.Unix(1700000000, 0)

	var currentSub atomic.Value
	currentSub.Store("sub-user-1")
	var currentNonce atomic.Value
	currentNonce.Store("")
	var revokeCalls atomic.Int32

	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/jwks":
			nB64 := base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes())
			eB64 := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(priv.PublicKey.E)).Bytes())
			_ = json.NewEncoder(w).Encode(jwksResponse{
				Keys: []jwkKey{{Kty: "RSA", Alg: "RS256", Use: "sig", Kid: kid, N: nB64, E: eB64}},
			})
		case "/token":
			_ = r.ParseForm()
			if r.Form.Get("client_secret") != "" {
				t.Errorf("client_secret must never be sent by desktop app")
			}
			sub := currentSub.Load().(string)
			nonce := currentNonce.Load().(string)
			idTok := signTestJWT(t, priv, kid, IDTokenClaims{
				Issuer:        "https://accounts.google.com",
				Subject:       sub,
				Audience:      "desktop-client-id",
				ExpiresAt:     now.Add(time.Hour).Unix(),
				IssuedAt:      now.Unix(),
				Nonce:         nonce,
				Email:         "shared@example.com", // Same email across two different subs must NOT merge accounts!
				EmailVerified: true,
				Name:          "User " + sub,
			})
			_ = json.NewEncoder(w).Encode(OIDCTokenResponse{
				AccessToken:  "access-" + sub,
				RefreshToken: "refresh-" + sub,
				IDToken:      idTok,
				ExpiresIn:    3600,
			})
		case "/revoke":
			revokeCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer oauthSrv.Close()

	secrets := NewMemorySecretStore()
	svc := NewService(db, secrets, nil)
	svc.nowFn = func() time.Time { return now }
	svc.oidc = &OIDCClient{
		HTTPClient:     oauthSrv.Client(),
		TokenEndpoint:  oauthSrv.URL + "/token",
		RevokeEndpoint: oauthSrv.URL + "/revoke",
		JWKSEndpoint:   oauthSrv.URL + "/jwks",
		cachedKeys:     make(map[string]*rsa.PublicKey),
	}
	svc.openBrowser = func(rawURL string) error {
		u, _ := url.Parse(rawURL)
		q := u.Query()
		currentNonce.Store(q.Get("nonce"))
		cb := q.Get("redirect_uri") + "?code=auth-code-1&state=" + url.QueryEscape(q.Get("state"))
		go func() {
			_, _ = http.Get(cb)
		}()
		return nil
	}

	// 1. Login User 1
	st1, err := svc.StartGoogleLogin(context.Background())
	if err != nil {
		t.Fatalf("StartGoogleLogin user 1: %v", err)
	}
	if !st1.SignedIn || st1.User == nil || st1.User.ID == "" || st1.User.ID == "shared@example.com" {
		t.Fatalf("unexpected user 1 status: %+v", st1)
	}
	user1ID := st1.User.ID

	// 2. Scope library & recommendations to User 1
	libRepo := repositories.NewLibraryRepository(db)
	libRepo.SetUserIDProvider(svc.ActiveUserID)
	recRepo := recommendations.NewRepository(db)
	recRepo.SetUserIDProvider(svc.ActiveUserID)

	if _, err := libRepo.CreatePlaylist(context.Background(), "pl-u1", "User 1 Mix", ""); err != nil {
		t.Fatalf("create playlist u1: %v", err)
	}
	if err := recRepo.RecordSearchQuery(context.Background(), "user1 query"); err != nil {
		t.Fatalf("record search u1: %v", err)
	}

	// 3. Session restoration across restart
	svcRestarted := NewService(db, secrets, nil)
	svcRestarted.nowFn = func() time.Time { return now }
	svcRestarted.oidc = svc.oidc
	restored := svcRestarted.RestoreSession(context.Background())
	if !restored.SignedIn || restored.User == nil || restored.User.ID != user1ID {
		t.Fatalf("expected restored session for %s, got %+v", user1ID, restored)
	}

	// 4. Sign out revokes token & isolates data back to "local"
	afterOut, err := svcRestarted.SignOut(context.Background())
	if err != nil {
		t.Fatalf("SignOut: %v", err)
	}
	if afterOut.SignedIn || svcRestarted.ActiveUserID() != "local" || revokeCalls.Load() == 0 {
		t.Fatalf("expected signed out state & token revocation, got %+v", afterOut)
	}

	libRepo.SetUserIDProvider(svcRestarted.ActiveUserID)
	if pls, _ := libRepo.ListPlaylists(context.Background()); len(pls) != 0 {
		t.Fatalf("expected local playlists to be isolated from user 1, got %d", len(pls))
	}

	// 5. Login User 2 with SAME email but DIFFERENT Google sub -> must create NEW UUID (no email merge!)
	currentSub.Store("sub-user-2")
	st2, err := svc.StartGoogleLogin(context.Background())
	if err != nil {
		t.Fatalf("StartGoogleLogin user 2: %v", err)
	}
	if st2.User == nil || st2.User.ID == user1ID {
		t.Fatalf("expected distinct Overtune UUID for different sub, got %+v", st2.User)
	}

	// 6. Re-login User 1 -> must reuse SAME Overtune UUID (no duplicate accounts!)
	currentSub.Store("sub-user-1")
	st1Again, err := svc.StartGoogleLogin(context.Background())
	if err != nil {
		t.Fatalf("StartGoogleLogin user 1 again: %v", err)
	}
	if st1Again.User == nil || st1Again.User.ID != user1ID {
		t.Fatalf("expected same UUID %s on re-login, got %+v", user1ID, st1Again.User)
	}
}

func TestSevenDayClosurePolicyCrashRecoveryAndRefreshRotation(t *testing.T) {
	t.Setenv("OVERTUNE_GOOGLE_CLIENT_ID", "desktop-client-id")

	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa key: %v", err)
	}
	const kid = "k-7day"

	var simTime atomic.Int64
	simTime.Store(1700000000)

	var currentNonce atomic.Value
	currentNonce.Store("")
	var refreshCount atomic.Int32
	var offlineMode atomic.Bool

	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if offlineMode.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		now := time.Unix(simTime.Load(), 0)
		switch r.URL.Path {
		case "/jwks":
			nB64 := base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes())
			eB64 := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(priv.PublicKey.E)).Bytes())
			_ = json.NewEncoder(w).Encode(jwksResponse{
				Keys: []jwkKey{{Kty: "RSA", Alg: "RS256", Use: "sig", Kid: kid, N: nB64, E: eB64}},
			})
		case "/token":
			_ = r.ParseForm()
			grant := r.Form.Get("grant_type")
			nonce := currentNonce.Load().(string)
			if grant == "refresh_token" {
				refreshCount.Add(1)
				nonce = ""
			}
			idTok := signTestJWT(t, priv, kid, IDTokenClaims{
				Issuer:        "https://accounts.google.com",
				Subject:       "sub-7day-user",
				Audience:      "desktop-client-id",
				ExpiresAt:     now.Add(time.Hour).Unix(),
				IssuedAt:      now.Unix(),
				Nonce:         nonce,
				Email:         "7day@example.com",
				EmailVerified: true,
				Name:          "Seven Day User",
			})
			_ = json.NewEncoder(w).Encode(OIDCTokenResponse{
				AccessToken:  "acc-rotated",
				RefreshToken: "ref-rotated-" + string(rune('a'+refreshCount.Load())),
				IDToken:      idTok,
				ExpiresIn:    3600,
			})
		case "/revoke":
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer oauthSrv.Close()

	newTestSvc := func(secrets SecretStore) *Service {
		svc := NewService(db, secrets, nil)
		svc.nowFn = func() time.Time { return time.Unix(simTime.Load(), 0) }
		svc.oidc = &OIDCClient{
			HTTPClient:     oauthSrv.Client(),
			TokenEndpoint:  oauthSrv.URL + "/token",
			RevokeEndpoint: oauthSrv.URL + "/revoke",
			JWKSEndpoint:   oauthSrv.URL + "/jwks",
			cachedKeys:     make(map[string]*rsa.PublicKey),
		}
		svc.openBrowser = func(rawURL string) error {
			u, _ := url.Parse(rawURL)
			q := u.Query()
			currentNonce.Store(q.Get("nonce"))
			cb := q.Get("redirect_uri") + "?code=c1&state=" + url.QueryEscape(q.Get("state"))
			go func() { _, _ = http.Get(cb) }()
			return nil
		}
		return svc
	}

	secrets := NewMemorySecretStore()
	svc := newTestSvc(secrets)
	st, err := svc.StartGoogleLogin(context.Background())
	if err != nil || !st.SignedIn {
		t.Fatalf("initial sign-in failed: %v %+v", err, st)
	}
	userID := st.User.ID

	// Keep running for 10 days (simulate heartbeat advancing, no closure):
	// session must remain valid and closure timer must NOT expire it.
	simTime.Add(10 * 24 * 3600)
	_ = svc.store.RecordHeartbeat(context.Background(), svc.activeSession.SessionID, simTime.Load())
	svc.Shutdown() // Clean close at day 10

	// 1. Reopen after 2 days closed -> restored + silent access token refresh!
	simTime.Add(2 * 24 * 3600)
	svc2 := newTestSvc(secrets)
	st2 := svc2.RestoreSession(context.Background())
	if !st2.SignedIn || st2.User == nil || st2.User.ID != userID || st2.SessionState != SessionStateSignedIn {
		t.Fatalf("expected restored session after 2d closure, got %+v", st2)
	}
	if refreshCount.Load() == 0 {
		t.Fatalf("expected silent token refresh after 2d closure")
	}
	svc2.Shutdown()

	// 2. Reopen after 6 days 23 hours closed -> restored!
	simTime.Add(6*24*3600 + 23*3600)
	svc3 := newTestSvc(secrets)
	st3 := svc3.RestoreSession(context.Background())
	if !st3.SignedIn || st3.User == nil || st3.User.ID != userID {
		t.Fatalf("expected restored session after 6d23h closure, got %+v", st3)
	}

	// 3. Offline reopen within 7 days -> restored gracefully as unverifiable_offline
	svc3.Shutdown()
	simTime.Add(24 * 3600)
	offlineMode.Store(true)
	svc4 := newTestSvc(secrets)
	st4 := svc4.RestoreSession(context.Background())
	if !st4.SignedIn || st4.SessionState != SessionStateUnverifiableOffline {
		t.Fatalf("expected unverifiable_offline restored session when offline within 7d, got %+v", st4)
	}
	offlineMode.Store(false)

	// 4. Simulated crash / Force Quit (Shutdown NOT called) with stale heartbeat 2d ago -> restored!
	simTime.Add(2 * 24 * 3600)
	svc5 := newTestSvc(secrets)
	st5 := svc5.RestoreSession(context.Background())
	if !st5.SignedIn {
		t.Fatalf("expected recovery after 2d post-crash gap, got %+v", st5)
	}
	svc5.Shutdown()

	// 5. Reopen after exactly 7 days (168h) closed -> EXPIRED & REVOKED!
	simTime.Add(168 * 3600)
	svc6 := newTestSvc(secrets)
	st6 := svc6.RestoreSession(context.Background())
	if st6.SignedIn || st6.SessionState != SessionStateExpired {
		t.Fatalf("expected expired session at 168h closure, got %+v", st6)
	}
	if _, err := secrets.Load(keychainSessionAccount); err == nil {
		t.Fatalf("expected Keychain credentials to be cleared on 7-day expiration")
	}

	// 6. Refresh token reuse detection revokes session!
	svc7 := newTestSvc(secrets)
	st7, err := svc7.StartGoogleLogin(context.Background())
	if err != nil || !st7.SignedIn {
		t.Fatalf("re-login failed: %v", err)
	}
	err = svc7.store.RotateSessionTokens(context.Background(), "stale-reused-token", *svc7.activeSession, simTime.Load())
	if err != ErrRefreshTokenReused {
		t.Fatalf("expected ErrRefreshTokenReused, got %v", err)
	}
}

func TestTokenProxyRoutingWithoutClientSecret(t *testing.T) {
	t.Setenv("OVERTUNE_GOOGLE_CLIENT_SECRET", "")

	var gotSecretOnProxy bool
	var gotGrantTypes []string
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("client_secret") != "" {
			gotSecretOnProxy = true
		}
		gotGrantTypes = append(gotGrantTypes, r.Form.Get("grant_type"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"at","refresh_token":"rt","id_token":"idt","expires_in":3600}`))
	}))
	defer proxySrv.Close()

	t.Setenv("OVERTUNE_GOOGLE_TOKEN_PROXY_URL", proxySrv.URL+"/token")
	if got := ResolveGoogleTokenProxyURL(); got != proxySrv.URL+"/token" {
		t.Fatalf("expected proxy URL %q, got %q", proxySrv.URL+"/token", got)
	}

	client := NewOIDCClient()
	if _, err := client.ExchangeCode(context.Background(), DefaultGoogleClientID, "code1", "http://127.0.0.1:9999/oauth/callback", "verifier1"); err != nil {
		t.Fatalf("ExchangeCode via proxy failed: %v", err)
	}
	if _, err := client.RefreshToken(context.Background(), DefaultGoogleClientID, "rt"); err != nil {
		t.Fatalf("RefreshToken via proxy failed: %v", err)
	}
	if gotSecretOnProxy {
		t.Fatal("desktop client must not send client_secret when using token proxy")
	}
	if len(gotGrantTypes) != 2 || gotGrantTypes[0] != "authorization_code" || gotGrantTypes[1] != "refresh_token" {
		t.Fatalf("unexpected grant_types forwarded to proxy: %v", gotGrantTypes)
	}

	// Non-HTTPS non-localhost proxy URLs must be rejected.
	t.Setenv("OVERTUNE_GOOGLE_TOKEN_PROXY_URL", "http://evil.example.com/token")
	if got := ResolveGoogleTokenProxyURL(); got != "" {
		t.Fatalf("expected non-HTTPS remote proxy URL to be rejected, got %q", got)
	}
}
