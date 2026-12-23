CREATE TABLE IF NOT EXISTS listening_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    track_id TEXT NOT NULL,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL DEFAULT '',
    genre TEXT NOT NULL DEFAULT '',
    event_type TEXT NOT NULL,
    position_ms INTEGER NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    session_id TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_listening_events_track_time ON listening_events(track_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_listening_events_time ON listening_events(created_at DESC);

CREATE TABLE IF NOT EXISTS track_affinity (
    track_id TEXT PRIMARY KEY,
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    skip_count INTEGER NOT NULL DEFAULT 0,
    disliked INTEGER NOT NULL DEFAULT 0,
    hidden INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_track_affinity_score ON track_affinity(score DESC);

CREATE TABLE IF NOT EXISTS artist_affinity (
    artist_key TEXT PRIMARY KEY,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL DEFAULT '',
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    skip_count INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_artist_affinity_score ON artist_affinity(score DESC);

CREATE TABLE IF NOT EXISTS genre_affinity (
    genre TEXT PRIMARY KEY,
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS recommendation_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    track_id TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT '',
    reason TEXT NOT NULL DEFAULT '',
    score REAL NOT NULL DEFAULT 0,
    session_id TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rec_history_track_time ON recommendation_history(track_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_rec_history_time ON recommendation_history(created_at DESC);
