-- 7-day application-closure-based session expiration, crash-recovery heartbeat,
-- and hashed refresh-token representation for rotation & reuse detection.

ALTER TABLE account_sessions ADD COLUMN refresh_token_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE account_sessions ADD COLUMN last_successful_launch_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE account_sessions ADD COLUMN last_application_closed_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE account_sessions ADD COLUMN is_running INTEGER NOT NULL DEFAULT 0;
ALTER TABLE account_sessions ADD COLUMN last_heartbeat_at INTEGER NOT NULL DEFAULT 0;
ALTER TABLE account_sessions ADD COLUMN session_expires_at INTEGER NOT NULL DEFAULT 0;
