-- Phase 1-3 & 7: Google OIDC Account Identity, Sessions, Device Registration,
-- Account-Scoped Personalization Tables, and Offline-First Sync Outbox.

CREATE TABLE IF NOT EXISTS accounts (
    id TEXT PRIMARY KEY,
    provider TEXT NOT NULL DEFAULT 'google',
    provider_sub TEXT NOT NULL,
    email TEXT NOT NULL DEFAULT '',
    email_verified INTEGER NOT NULL DEFAULT 0,
    display_name TEXT NOT NULL DEFAULT '',
    avatar_url TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL,
    last_login_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    UNIQUE(provider, provider_sub)
);

CREATE INDEX IF NOT EXISTS idx_accounts_email ON accounts(email);

CREATE TABLE IF NOT EXISTS account_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    device_id TEXT NOT NULL,
    expires_at INTEGER NOT NULL,
    revoked_at INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL,
    last_refreshed_at INTEGER NOT NULL,
    FOREIGN KEY (user_id) REFERENCES accounts(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_account_sessions_user ON account_sessions(user_id, revoked_at, expires_at DESC);

CREATE TABLE IF NOT EXISTS devices (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL DEFAULT 'local',
    device_name TEXT NOT NULL,
    platform TEXT NOT NULL DEFAULT 'darwin',
    last_seen_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sync_outbox (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT NOT NULL,
    device_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    payload_json TEXT NOT NULL DEFAULT '{}',
    client_ts INTEGER NOT NULL,
    synced_at INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_sync_outbox_pending ON sync_outbox(user_id, synced_at, client_ts ASC);

CREATE TABLE IF NOT EXISTS sync_state (
    user_id TEXT PRIMARY KEY,
    last_sync_at INTEGER NOT NULL DEFAULT 0,
    last_cursor TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT ''
);

-- Add user_id column to append-only / UUID-keyed tables
ALTER TABLE playlists ADD COLUMN user_id TEXT NOT NULL DEFAULT 'local';
CREATE INDEX IF NOT EXISTS idx_playlists_user ON playlists(user_id, updated_at DESC);

ALTER TABLE listening_history ADD COLUMN user_id TEXT NOT NULL DEFAULT 'local';
CREATE INDEX IF NOT EXISTS idx_listening_history_user_time ON listening_history(user_id, played_at DESC);

ALTER TABLE listening_events ADD COLUMN user_id TEXT NOT NULL DEFAULT 'local';
CREATE INDEX IF NOT EXISTS idx_listening_events_user_time ON listening_events(user_id, created_at DESC);

ALTER TABLE recommendation_history ADD COLUMN user_id TEXT NOT NULL DEFAULT 'local';
CREATE INDEX IF NOT EXISTS idx_rec_history_user_time ON recommendation_history(user_id, created_at DESC);

ALTER TABLE search_history ADD COLUMN user_id TEXT NOT NULL DEFAULT 'local';
CREATE INDEX IF NOT EXISTS idx_search_history_user_time ON search_history(user_id, created_at DESC);

ALTER TABLE recommendation_feedback ADD COLUMN user_id TEXT NOT NULL DEFAULT 'local';
CREATE INDEX IF NOT EXISTS idx_rec_feedback_user_time ON recommendation_feedback(user_id, created_at DESC);

-- Recreate single-PK user tables with composite (user_id, ...) primary keys
CREATE TABLE liked_tracks_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    track_id TEXT NOT NULL,
    liked_at INTEGER NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, track_id),
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);
INSERT OR IGNORE INTO liked_tracks_v2 (user_id, track_id, liked_at, position)
SELECT 'local', track_id, liked_at, position FROM liked_tracks;
DROP TABLE liked_tracks;
ALTER TABLE liked_tracks_v2 RENAME TO liked_tracks;
CREATE INDEX IF NOT EXISTS idx_liked_tracks_user_time ON liked_tracks(user_id, liked_at DESC);
CREATE INDEX IF NOT EXISTS idx_liked_tracks_user_pos ON liked_tracks(user_id, position ASC);

CREATE TABLE saved_albums_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    album_id TEXT NOT NULL,
    saved_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, album_id),
    FOREIGN KEY (album_id) REFERENCES albums(id) ON DELETE CASCADE
);
INSERT OR IGNORE INTO saved_albums_v2 (user_id, album_id, saved_at)
SELECT 'local', album_id, saved_at FROM saved_albums;
DROP TABLE saved_albums;
ALTER TABLE saved_albums_v2 RENAME TO saved_albums;
CREATE INDEX IF NOT EXISTS idx_saved_albums_user_time ON saved_albums(user_id, saved_at DESC);

CREATE TABLE saved_artists_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    artist_id TEXT NOT NULL,
    saved_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, artist_id),
    FOREIGN KEY (artist_id) REFERENCES artists(id) ON DELETE CASCADE
);
INSERT OR IGNORE INTO saved_artists_v2 (user_id, artist_id, saved_at)
SELECT 'local', artist_id, saved_at FROM saved_artists;
DROP TABLE saved_artists;
ALTER TABLE saved_artists_v2 RENAME TO saved_artists;
CREATE INDEX IF NOT EXISTS idx_saved_artists_user_time ON saved_artists(user_id, saved_at DESC);

CREATE TABLE track_affinity_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    track_id TEXT NOT NULL,
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    skip_count INTEGER NOT NULL DEFAULT 0,
    disliked INTEGER NOT NULL DEFAULT 0,
    hidden INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, track_id)
);
INSERT OR IGNORE INTO track_affinity_v2 (user_id, track_id, score, play_count, skip_count, disliked, hidden, last_played_at, updated_at)
SELECT 'local', track_id, score, play_count, skip_count, disliked, hidden, last_played_at, updated_at FROM track_affinity;
DROP TABLE track_affinity;
ALTER TABLE track_affinity_v2 RENAME TO track_affinity;
CREATE INDEX IF NOT EXISTS idx_track_affinity_user_score ON track_affinity(user_id, score DESC);

CREATE TABLE artist_affinity_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    artist_key TEXT NOT NULL,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL DEFAULT '',
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    skip_count INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, artist_key)
);
INSERT OR IGNORE INTO artist_affinity_v2 (user_id, artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at)
SELECT 'local', artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at FROM artist_affinity;
DROP TABLE artist_affinity;
ALTER TABLE artist_affinity_v2 RENAME TO artist_affinity;
CREATE INDEX IF NOT EXISTS idx_artist_affinity_user_score ON artist_affinity(user_id, score DESC);

CREATE TABLE genre_affinity_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    genre TEXT NOT NULL,
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, genre)
);
INSERT OR IGNORE INTO genre_affinity_v2 (user_id, genre, score, play_count, last_played_at, updated_at)
SELECT 'local', genre, score, play_count, last_played_at, updated_at FROM genre_affinity;
DROP TABLE genre_affinity;
ALTER TABLE genre_affinity_v2 RENAME TO genre_affinity;

CREATE TABLE language_affinity_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    language TEXT NOT NULL,
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, language)
);
INSERT OR IGNORE INTO language_affinity_v2 (user_id, language, score, play_count, last_played_at, updated_at)
SELECT 'local', language, score, play_count, last_played_at, updated_at FROM language_affinity;
DROP TABLE language_affinity;
ALTER TABLE language_affinity_v2 RENAME TO language_affinity;
CREATE INDEX IF NOT EXISTS idx_language_affinity_user_score ON language_affinity(user_id, score DESC);

CREATE TABLE album_affinity_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    album_id TEXT NOT NULL,
    album_title TEXT NOT NULL DEFAULT '',
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL DEFAULT '',
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    saved INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, album_id)
);
INSERT OR IGNORE INTO album_affinity_v2 (user_id, album_id, album_title, artist_id, artist_name, score, play_count, saved, last_played_at, updated_at)
SELECT 'local', album_id, album_title, artist_id, artist_name, score, play_count, saved, last_played_at, updated_at FROM album_affinity;
DROP TABLE album_affinity;
ALTER TABLE album_affinity_v2 RENAME TO album_affinity;
CREATE INDEX IF NOT EXISTS idx_album_affinity_user_score ON album_affinity(user_id, score DESC);

CREATE TABLE recommendation_cache_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    section_id TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    score REAL NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT '',
    payload_json TEXT NOT NULL,
    profile_version INTEGER NOT NULL DEFAULT 1,
    generated_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, section_id, entity_id, entity_type)
);
INSERT OR IGNORE INTO recommendation_cache_v2 (user_id, section_id, entity_id, entity_type, score, reason, payload_json, profile_version, generated_at, expires_at)
SELECT 'local', section_id, entity_id, entity_type, score, reason, payload_json, profile_version, generated_at, expires_at FROM recommendation_cache;
DROP TABLE recommendation_cache;
ALTER TABLE recommendation_cache_v2 RENAME TO recommendation_cache;
CREATE INDEX IF NOT EXISTS idx_rec_cache_user_section ON recommendation_cache(user_id, section_id, score DESC);

CREATE TABLE profile_state_v2 (
    user_id TEXT PRIMARY KEY,
    version INTEGER NOT NULL DEFAULT 1,
    updated_at INTEGER NOT NULL
);
INSERT OR IGNORE INTO profile_state_v2 (user_id, version, updated_at)
SELECT 'local', version, updated_at FROM profile_state;
DROP TABLE profile_state;
ALTER TABLE profile_state_v2 RENAME TO profile_state;

CREATE TABLE user_settings_v2 (
    user_id TEXT NOT NULL DEFAULT 'local',
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, key)
);
INSERT OR IGNORE INTO user_settings_v2 (user_id, key, value, updated_at)
SELECT 'local', key, value, unixepoch() FROM user_settings;
DROP TABLE user_settings;
ALTER TABLE user_settings_v2 RENAME TO user_settings;
