# OVERTUNE — AUTHENTICATION & SESSION ARCHITECTURE

## 1. Google OAuth 2.0 / OIDC Configuration
Overtune authenticates users via Google OAuth 2.0 / OpenID Connect **Authorization Code Flow with PKCE (`S256`)** using the system browser and an ephemeral loopback redirect (`http://127.0.0.1:<port>/oauth/callback`).

- **Scopes Requested:** `openid profile email` (minimal identity scopes only).
- **Validation Enforced in Go (`internal/auth/oidc.go`):**
  - Cryptographically random `state` (24 bytes) and `nonce` (24 bytes).
  - Exact loopback `redirect_uri` matching.
  - RS256 ID token signature verification against cached Google JWKS (`https://www.googleapis.com/oauth2/v3/certs`).
  - `iss` (`https://accounts.google.com` / `accounts.google.com`), `aud` (matches Overtune Client ID), `exp`/`iat` (with 60s skew), `nonce`, and non-empty `sub`.
- **Configuration:**
  - Public Client ID is configured via `OVERTUNE_GOOGLE_CLIENT_ID` (or `DefaultGoogleClientID` in `internal/auth/oidc.go`).
  - Runtime-only `OVERTUNE_GOOGLE_CLIENT_SECRET` (required by Google's `/token` endpoint for Desktop clients) is read from `.env` (gitignored, `0600`) or environment variables — never committed to source control.

---

## 2. Internal Overtune Account Identity
- Google's stable `sub` claim (`(provider='google', provider_sub)`) is mapped to a permanent internal **Overtune UUID** in SQLite (`accounts.id`).
- Email address is **never** used as the primary key, and two distinct `sub` identities are **never** merged automatically even if their email addresses match.
- Account-scoped data (`liked_tracks`, `playlists`, `listening_history`, `saved_albums`, `saved_artists`, `user_settings`, `listening_events`, `track_affinity`, `artist_affinity`, `genre_affinity`, `language_affinity`, `album_affinity`, `search_history`, `recommendation_history`, `recommendation_feedback`, `recommendation_cache`, `profile_state`) is keyed by `user_id` (`'local'` when signed out, Overtune UUID when signed in).
- **Future Purchases:** Purchases and entitlements will be keyed strictly by the internal Overtune UUID (`accounts.id`), never by `device_id`.

---

## 3. Persistent Authentication & Keychain Storage
- Refresh and access tokens are serialized and base64-encoded inside **macOS Keychain** (`com.overtune.player` / `overtune_google_session`) via `security -i` (stdin).
- SQLite `account_sessions` stores **only** session metadata and a non-reversible SHA-256 `refresh_token_hash` for rotation & reuse detection — never raw tokens.
- Access-token expiration triggers silent refresh (`refreshSessionTokens`, guarded by `refreshMu`) without interrupting playback or prompting the user.

---

## 4. Seven-Day Application-Closure Expiration Policy
Overtune enforces a **168-hour (7-day) application-closure expiration policy** (`ClosureExpirationSeconds = 168 * 3600`):
- **While Overtune is running:** `is_running = 1`, `session_expires_at = 0`. Keeping Overtune open indefinitely (e.g., 10+ days) does not trigger closure expiration. System sleep/wake does not close the process.
- **On clean shutdown (`Service.Shutdown`):** Atomically records `is_running = 0`, `last_application_closed_at = now`, and `session_expires_at = now + 168h` in SQLite.
- **On startup (`RestoreSession`):**
  - `< 168h` since closure -> restores session automatically, clears closure timer (`is_running = 1`).
  - `>= 168h` since closure -> revokes session in SQLite, revokes Google token if online, clears Keychain, sets `sessionState = "expired"`.

---

## 5. Crash & Force-Quit Recovery
- While signed in and running, Overtune updates `last_heartbeat_at` every 5 minutes (this marker **never** extends any closure deadline).
- If Overtune crashes (`SIGKILL`, Force Quit, power loss) without running `Shutdown()`, `is_running` remains `1` at next launch.
- On next startup, `RestoreSession` conservatively measures elapsed time since `last_heartbeat_at` (or `last_successful_launch_at`), preventing unbounded session persistence after crashes.
- **Known Limitation:** Time elapsed between the last 5-minute heartbeat and a sudden crash is conservatively treated as closed time (at most ~5 minutes difference).

---

## 6. Offline Behavior
- If Google's `/token` endpoint is unreachable when restoring a session within the 7-day closure window, Overtune restores the local account profile with `sessionState = "unverifiable_offline"`, preserving local playback, cached audio, and offline-first SQLite mutations (`sync_outbox`).
- A session is never falsely expired solely due to temporary lack of connectivity.

---

## 7. Separate YouTube Music Authorization
- YouTube Music authorization (`SetStreamingAuth` / `ClearStreamingAuth`, stored under `youtube_music_cookie` in macOS Keychain) is completely independent of Google OAuth.
- Signing into Overtune does not connect YouTube Music, and disconnecting YouTube Music does not sign the user out of Overtune.
