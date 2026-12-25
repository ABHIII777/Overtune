package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	darwinsecurity "overtune/internal/platform/darwin/security"
)

const (
	keychainSessionAccount   = "overtune_google_session"
	ClosureExpirationSeconds = int64(168 * 3600) // 7 days from application closure
)

var ErrRefreshTokenReused = errors.New("refresh token reuse detected; session revoked")

// HashToken produces a non-reversible SHA-256 hex digest for backend validation.
func HashToken(token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// SessionRecord models persisted session lifecycle state in SQLite (no raw tokens).
type SessionRecord struct {
	ID                      string
	UserID                  string
	DeviceID                string
	RefreshTokenHash        string
	ExpiresAt               int64
	RevokedAt               int64
	CreatedAt               int64
	LastRefreshedAt         int64
	LastSuccessfulLaunchAt  int64
	LastApplicationClosedAt int64
	IsRunning               bool
	LastHeartbeatAt         int64
	SessionExpiresAt        int64
}

// SecretStore abstracts secure credential persistence (macOS Keychain in production).
type SecretStore interface {
	Save(account, secret string) error
	Load(account string) (string, error)
	Delete(account string) error
}

// KeychainSecretStore stores base64-encoded secrets in macOS Keychain.
type KeychainSecretStore struct{}

func (KeychainSecretStore) Save(account, secret string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(secret))
	return darwinsecurity.SaveSecret(account, encoded)
}

func (KeychainSecretStore) Load(account string) (string, error) {
	raw, err := darwinsecurity.LoadSecret(account)
	if err != nil {
		return "", err
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil {
		// Fallback for plain text if ever written directly
		return raw, nil
	}
	return string(decoded), nil
}

func (KeychainSecretStore) Delete(account string) error {
	return darwinsecurity.DeleteSecret(account)
}

// MemorySecretStore is an in-memory SecretStore for unit tests.
type MemorySecretStore struct {
	mu   sync.Mutex
	data map[string]string
}

func NewMemorySecretStore() *MemorySecretStore {
	return &MemorySecretStore{data: make(map[string]string)}
}

func (m *MemorySecretStore) Save(account, secret string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[account] = secret
	return nil
}

func (m *MemorySecretStore) Load(account string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.data[account]
	if !ok {
		return "", fmt.Errorf("secret not found")
	}
	return v, nil
}

func (m *MemorySecretStore) Delete(account string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, account)
	return nil
}

// UserProfile represents a persistent Overtune user account linked to Google OIDC.
type UserProfile struct {
	ID            string `json:"id"` // Internal Overtune UUID (never email)
	Provider      string `json:"provider"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
	DisplayName   string `json:"displayName"`
	AvatarURL     string `json:"avatarUrl"`
	CreatedAt     int64  `json:"createdAt"`
	LastLoginAt   int64  `json:"lastLoginAt"`
}

// DeviceInfo represents the current device registration (separate from account identity).
type DeviceInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Platform   string `json:"platform"`
	LastSeenAt int64  `json:"lastSeenAt"`
}

// SyncStatus summarizes cross-device offline-first sync state for the active account.
type SyncStatus struct {
	PendingCount int    `json:"pendingCount"`
	LastSyncAt   int64  `json:"lastSyncAt"`
	LastError    string `json:"lastError,omitempty"`
}

// StoredSession is serialized into macOS Keychain (never into SQLite).
type StoredSession struct {
	SessionID        string `json:"sessionId"`
	UserID           string `json:"userId"`
	DeviceID         string `json:"deviceId"`
	AccessToken      string `json:"accessToken"`
	RefreshToken     string `json:"refreshToken"`
	IDTokenExpiresAt int64  `json:"idTokenExpiresAt"`
}

// Store handles SQLite account/session/device/outbox persistence + Keychain tokens.
type Store struct {
	db      *sql.DB
	secrets SecretStore
}

// NewStore constructs an auth Store.
func NewStore(db *sql.DB, secrets SecretStore) *Store {
	if secrets == nil {
		secrets = KeychainSecretStore{}
	}
	return &Store{db: db, secrets: secrets}
}

// EnsureDevice registers or updates the current device ID separately from account identity.
func (s *Store) EnsureDevice(ctx context.Context, activeUserID string) (DeviceInfo, error) {
	if s == nil || s.db == nil {
		return DeviceInfo{ID: "local-device", Name: "Mac", Platform: runtime.GOOS}, nil
	}
	if strings.TrimSpace(activeUserID) == "" {
		activeUserID = "local"
	}
	now := time.Now().Unix()

	var deviceID string
	_ = s.db.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = 'local' AND key = 'device_uuid'`).Scan(&deviceID)
	if strings.TrimSpace(deviceID) == "" {
		deviceID = uuid.NewString()
		_, _ = s.db.ExecContext(ctx, `
			INSERT INTO user_settings (user_id, key, value, updated_at) VALUES ('local', 'device_uuid', ?, ?)
			ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			deviceID, now,
		)
	}

	host, _ := os.Hostname()
	host = strings.TrimSpace(host)
	if host == "" {
		host = "Overtune Desktop"
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO devices (id, user_id, device_name, platform, last_seen_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			user_id = excluded.user_id,
			device_name = excluded.device_name,
			last_seen_at = excluded.last_seen_at`,
		deviceID, activeUserID, host, runtime.GOOS, now, now,
	)
	if err != nil {
		return DeviceInfo{}, err
	}

	return DeviceInfo{
		ID:         deviceID,
		Name:       host,
		Platform:   runtime.GOOS,
		LastSeenAt: now,
	}, nil
}

// UpsertGoogleAccount finds or creates a permanent Overtune UUID keyed strictly by
// (provider='google', provider_sub=claims.Subject). Never merges by email alone.
func (s *Store) UpsertGoogleAccount(ctx context.Context, claims IDTokenClaims, now int64) (UserProfile, error) {
	if s == nil || s.db == nil {
		return UserProfile{}, fmt.Errorf("auth store db not initialized")
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return UserProfile{}, fmt.Errorf("missing Google subject identifier")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return UserProfile{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var existingID string
	var createdAt int64
	err = tx.QueryRowContext(ctx, `
		SELECT id, created_at FROM accounts WHERE provider = 'google' AND provider_sub = ?`,
		claims.Subject,
	).Scan(&existingID, &createdAt)

	verifiedInt := 0
	if claims.EmailVerified {
		verifiedInt = 1
	}

	if err == sql.ErrNoRows {
		existingID = uuid.NewString()
		createdAt = now
		if _, insErr := tx.ExecContext(ctx, `
			INSERT INTO accounts (
				id, provider, provider_sub, email, email_verified, display_name, avatar_url,
				created_at, last_login_at, updated_at
			) VALUES (?, 'google', ?, ?, ?, ?, ?, ?, ?, ?)`,
			existingID, claims.Subject, claims.Email, verifiedInt, claims.Name, claims.Picture,
			createdAt, now, now,
		); insErr != nil {
			return UserProfile{}, insErr
		}
	} else if err != nil {
		return UserProfile{}, err
	} else {
		if _, updErr := tx.ExecContext(ctx, `
			UPDATE accounts SET
				email = ?, email_verified = ?, display_name = ?, avatar_url = ?,
				last_login_at = ?, updated_at = ?
			WHERE id = ?`,
			claims.Email, verifiedInt, claims.Name, claims.Picture,
			now, now, existingID,
		); updErr != nil {
			return UserProfile{}, updErr
		}
	}

	if err := tx.Commit(); err != nil {
		return UserProfile{}, err
	}

	return UserProfile{
		ID:            existingID,
		Provider:      "google",
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		DisplayName:   claims.Name,
		AvatarURL:     claims.Picture,
		CreatedAt:     createdAt,
		LastLoginAt:   now,
	}, nil
}

// GetAccountByID loads a persisted account profile by internal Overtune UUID.
func (s *Store) GetAccountByID(ctx context.Context, userID string) (UserProfile, bool, error) {
	if s == nil || s.db == nil || strings.TrimSpace(userID) == "" || userID == "local" {
		return UserProfile{}, false, nil
	}
	var p UserProfile
	var verifiedInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, provider, email, email_verified, display_name, avatar_url, created_at, last_login_at
		FROM accounts WHERE id = ?`, userID,
	).Scan(&p.ID, &p.Provider, &p.Email, &verifiedInt, &p.DisplayName, &p.AvatarURL, &p.CreatedAt, &p.LastLoginAt)
	if err == sql.ErrNoRows {
		return UserProfile{}, false, nil
	}
	if err != nil {
		return UserProfile{}, false, err
	}
	p.EmailVerified = verifiedInt == 1
	return p, true, nil
}

// CreateSession records session metadata in SQLite and stores tokens securely in Keychain.
func (s *Store) CreateSession(ctx context.Context, sess StoredSession, now int64) error {
	if s == nil || s.db == nil {
		return nil
	}
	hash := HashToken(sess.RefreshToken)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO account_sessions (
			id, user_id, device_id, refresh_token_hash, expires_at, revoked_at,
			created_at, last_refreshed_at, last_successful_launch_at,
			last_application_closed_at, is_running, last_heartbeat_at, session_expires_at
		) VALUES (?, ?, ?, ?, ?, 0, ?, ?, ?, 0, 1, ?, 0)`,
		sess.SessionID, sess.UserID, sess.DeviceID, hash, sess.IDTokenExpiresAt,
		now, now, now, now,
	); err != nil {
		return err
	}
	raw, err := json.Marshal(sess)
	if err != nil {
		return err
	}
	return s.secrets.Save(keychainSessionAccount, string(raw))
}

// GetSessionRecord loads lifecycle state for an existing session from SQLite.
func (s *Store) GetSessionRecord(ctx context.Context, sessionID, userID string) (SessionRecord, bool, error) {
	if s == nil || s.db == nil || sessionID == "" {
		return SessionRecord{}, false, nil
	}
	var rec SessionRecord
	var isRun int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, device_id, refresh_token_hash, expires_at, revoked_at,
		       created_at, last_refreshed_at, last_successful_launch_at,
		       last_application_closed_at, is_running, last_heartbeat_at, session_expires_at
		FROM account_sessions
		WHERE id = ? AND user_id = ?`, sessionID, userID,
	).Scan(
		&rec.ID, &rec.UserID, &rec.DeviceID, &rec.RefreshTokenHash, &rec.ExpiresAt, &rec.RevokedAt,
		&rec.CreatedAt, &rec.LastRefreshedAt, &rec.LastSuccessfulLaunchAt,
		&rec.LastApplicationClosedAt, &isRun, &rec.LastHeartbeatAt, &rec.SessionExpiresAt,
	)
	if err == sql.ErrNoRows {
		return SessionRecord{}, false, nil
	}
	if err != nil {
		return SessionRecord{}, false, err
	}
	rec.IsRunning = isRun == 1
	return rec, true, nil
}

// RecordLaunch marks the session as actively running and clears the closure timer.
func (s *Store) RecordLaunch(ctx context.Context, sessionID string, now int64) error {
	if s == nil || s.db == nil || sessionID == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE account_sessions
		SET is_running = 1,
		    last_successful_launch_at = ?,
		    last_heartbeat_at = ?,
		    last_application_closed_at = 0,
		    session_expires_at = 0
		WHERE id = ? AND revoked_at = 0`,
		now, now, sessionID,
	)
	return err
}

// RecordHeartbeat updates the crash-recovery marker while the app is running.
// It does NOT extend or reset any closure deadline.
func (s *Store) RecordHeartbeat(ctx context.Context, sessionID string, now int64) error {
	if s == nil || s.db == nil || sessionID == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE account_sessions
		SET last_heartbeat_at = ?
		WHERE id = ? AND is_running = 1 AND revoked_at = 0`,
		now, sessionID,
	)
	return err
}

// RecordApplicationClose records the exact application closure timestamp and sets
// the 7-day (168h) expiration deadline inside a durable SQLite transaction.
func (s *Store) RecordApplicationClose(ctx context.Context, sessionID string, now int64) error {
	if s == nil || s.db == nil || sessionID == "" {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	deadline := now + ClosureExpirationSeconds
	if _, err := tx.ExecContext(ctx, `
		UPDATE account_sessions
		SET is_running = 0,
		    last_application_closed_at = ?,
		    session_expires_at = ?
		WHERE id = ? AND revoked_at = 0`,
		now, deadline, sessionID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

// LoadKeychainSession restores the StoredSession from Keychain and checks it is not revoked in SQLite.
func (s *Store) LoadKeychainSession(ctx context.Context) (StoredSession, bool, error) {
	if s == nil {
		return StoredSession{}, false, nil
	}
	raw, err := s.secrets.Load(keychainSessionAccount)
	if err != nil || strings.TrimSpace(raw) == "" {
		return StoredSession{}, false, nil
	}
	var sess StoredSession
	if err := json.Unmarshal([]byte(raw), &sess); err != nil {
		return StoredSession{}, false, err
	}
	if s.db != nil && sess.SessionID != "" {
		var revokedAt int64
		err := s.db.QueryRowContext(ctx, `SELECT revoked_at FROM account_sessions WHERE id = ? AND user_id = ?`, sess.SessionID, sess.UserID).Scan(&revokedAt)
		if err == sql.ErrNoRows || (err == nil && revokedAt > 0) {
			_ = s.secrets.Delete(keychainSessionAccount)
			return StoredSession{}, false, nil
		}
	}
	return sess, true, nil
}

// RotateSessionTokens validates the presented refresh token hash (detecting reuse),
// updates the rotated hash and expiration in SQLite, and persists new tokens to Keychain.
func (s *Store) RotateSessionTokens(ctx context.Context, presentedRefreshToken string, next StoredSession, now int64) error {
	if s.db != nil && next.SessionID != "" {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()

		var storedHash string
		var revokedAt int64
		err = tx.QueryRowContext(ctx, `SELECT refresh_token_hash, revoked_at FROM account_sessions WHERE id = ?`, next.SessionID).Scan(&storedHash, &revokedAt)
		if err != nil {
			return err
		}
		if revokedAt > 0 {
			return ErrRefreshTokenReused
		}
		if storedHash != "" && presentedRefreshToken != "" && HashToken(presentedRefreshToken) != storedHash {
			_, _ = tx.ExecContext(ctx, `UPDATE account_sessions SET revoked_at = ?, is_running = 0 WHERE id = ?`, now, next.SessionID)
			_ = tx.Commit()
			_ = s.secrets.Delete(keychainSessionAccount)
			return ErrRefreshTokenReused
		}

		nextHash := storedHash
		if next.RefreshToken != "" {
			nextHash = HashToken(next.RefreshToken)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE account_sessions
			SET refresh_token_hash = ?, expires_at = ?, last_refreshed_at = ?
			WHERE id = ?`,
			nextHash, next.IDTokenExpiresAt, now, next.SessionID,
		); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	return s.secrets.Save(keychainSessionAccount, string(raw))
}

// RevokeSession marks the session revoked in SQLite and clears Keychain credentials.
func (s *Store) RevokeSession(ctx context.Context, sessionID string, now int64) error {
	if s.db != nil && sessionID != "" {
		_, _ = s.db.ExecContext(ctx, `UPDATE account_sessions SET revoked_at = ? WHERE id = ?`, now, sessionID)
	}
	return s.secrets.Delete(keychainSessionAccount)
}

// EnqueueSyncMutation records an offline-first personalization change for cross-device sync.
func (s *Store) EnqueueSyncMutation(ctx context.Context, userID, deviceID, entityType, entityID, operation string, payload any) error {
	if s == nil || s.db == nil || userID == "" || userID == "local" {
		return nil
	}
	raw, _ := json.Marshal(payload)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO sync_outbox (user_id, device_id, entity_type, entity_id, operation, payload_json, client_ts, synced_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0)`,
		userID, deviceID, entityType, entityID, operation, string(raw), time.Now().Unix(),
	)
	return err
}

// GetSyncStatus returns pending outbox count and last sync timestamp for the active user.
func (s *Store) GetSyncStatus(ctx context.Context, userID string) SyncStatus {
	if s == nil || s.db == nil || userID == "" || userID == "local" {
		return SyncStatus{}
	}
	var st SyncStatus
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM sync_outbox WHERE user_id = ? AND synced_at = 0`, userID).Scan(&st.PendingCount)
	_ = s.db.QueryRowContext(ctx, `SELECT last_sync_at, last_error FROM sync_state WHERE user_id = ?`, userID).Scan(&st.LastSyncAt, &st.LastError)
	return st
}

// MarkPendingSynced marks queued outbox mutations as reconciled (local SQLite checkpoint).
func (s *Store) MarkPendingSynced(ctx context.Context, userID string, now int64) error {
	if s == nil || s.db == nil || userID == "" || userID == "local" {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE sync_outbox SET synced_at = ? WHERE user_id = ? AND synced_at = 0`, now, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sync_state (user_id, last_sync_at, last_cursor, last_error) VALUES (?, ?, '', '')
		ON CONFLICT(user_id) DO UPDATE SET last_sync_at = excluded.last_sync_at, last_error = ''`,
		userID, now,
	); err != nil {
		return err
	}
	return tx.Commit()
}
