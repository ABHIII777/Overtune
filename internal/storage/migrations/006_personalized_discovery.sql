CREATE TABLE IF NOT EXISTS track_genres (
    track_id TEXT NOT NULL,
    genre TEXT NOT NULL,
    PRIMARY KEY (track_id, genre),
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_track_genres_genre ON track_genres(genre);

CREATE TABLE IF NOT EXISTS track_languages (
    track_id TEXT NOT NULL,
    language TEXT NOT NULL,
    PRIMARY KEY (track_id, language),
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_track_languages_lang ON track_languages(language);

CREATE TABLE IF NOT EXISTS search_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    query TEXT NOT NULL,
    normalized_query TEXT NOT NULL,
    selected_id TEXT NOT NULL DEFAULT '',
    selected_type TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_search_history_time ON search_history(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_search_history_norm ON search_history(normalized_query, created_at DESC);

CREATE TABLE IF NOT EXISTS language_affinity (
    language TEXT PRIMARY KEY,
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_language_affinity_score ON language_affinity(score DESC);

CREATE TABLE IF NOT EXISTS album_affinity (
    album_id TEXT PRIMARY KEY,
    album_title TEXT NOT NULL DEFAULT '',
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL DEFAULT '',
    score REAL NOT NULL DEFAULT 0,
    play_count INTEGER NOT NULL DEFAULT 0,
    saved INTEGER NOT NULL DEFAULT 0,
    last_played_at INTEGER NOT NULL DEFAULT 0,
    updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_album_affinity_score ON album_affinity(score DESC);

CREATE TABLE IF NOT EXISTS recommendation_feedback (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_id TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT 'track',
    feedback_type TEXT NOT NULL,
    section_id TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_rec_feedback_entity ON recommendation_feedback(entity_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_rec_feedback_time ON recommendation_feedback(created_at DESC);

CREATE TABLE IF NOT EXISTS recommendation_cache (
    section_id TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    score REAL NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT '',
    payload_json TEXT NOT NULL,
    profile_version INTEGER NOT NULL DEFAULT 1,
    generated_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    PRIMARY KEY (section_id, entity_id, entity_type)
);

CREATE INDEX IF NOT EXISTS idx_rec_cache_section ON recommendation_cache(section_id, score DESC);
CREATE INDEX IF NOT EXISTS idx_rec_cache_expires ON recommendation_cache(expires_at);

CREATE TABLE IF NOT EXISTS profile_state (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    version INTEGER NOT NULL DEFAULT 1,
    updated_at INTEGER NOT NULL
);

INSERT OR IGNORE INTO profile_state (id, version, updated_at) VALUES (1, 1, unixepoch());
