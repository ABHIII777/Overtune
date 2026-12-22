CREATE TABLE IF NOT EXISTS artists (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    image_url TEXT NOT NULL DEFAULT '',
    subscribers TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS albums (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL,
    release_year INTEGER NOT NULL DEFAULT 0,
    artwork_url TEXT NOT NULL DEFAULT '',
    accent_color TEXT NOT NULL DEFAULT '#38bdf8',
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS tracks (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL,
    album_id TEXT NOT NULL DEFAULT '',
    album_title TEXT NOT NULL DEFAULT '',
    duration_ms INTEGER NOT NULL DEFAULT 0,
    artwork_url TEXT NOT NULL DEFAULT '',
    source_type TEXT NOT NULL,
    accent_color TEXT NOT NULL DEFAULT '#38bdf8',
    bpm INTEGER NOT NULL DEFAULT 0,
    musical_key TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tracks_title ON tracks(title);
CREATE INDEX IF NOT EXISTS idx_tracks_artist ON tracks(artist_name);
CREATE INDEX IF NOT EXISTS idx_tracks_source ON tracks(source_type);

CREATE TABLE IF NOT EXISTS playlists (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    artwork_url TEXT NOT NULL DEFAULT '',
    accent_color TEXT NOT NULL DEFAULT '#38bdf8',
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS playlist_tracks (
    playlist_id TEXT NOT NULL,
    track_id TEXT NOT NULL,
    position INTEGER NOT NULL,
    added_at INTEGER NOT NULL,
    PRIMARY KEY (playlist_id, position),
    FOREIGN KEY (playlist_id) REFERENCES playlists(id) ON DELETE CASCADE,
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS liked_tracks (
    track_id TEXT PRIMARY KEY,
    liked_at INTEGER NOT NULL,
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS listening_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    track_id TEXT NOT NULL,
    played_at INTEGER NOT NULL,
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_history_played_at ON listening_history(played_at DESC);

CREATE TABLE IF NOT EXISTS queue_items (
    position INTEGER PRIMARY KEY,
    track_id TEXT NOT NULL,
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS track_analysis (
    track_id TEXT PRIMARY KEY,
    bpm REAL NOT NULL DEFAULT 0,
    musical_key TEXT NOT NULL DEFAULT '',
    loudness_lufs REAL NOT NULL DEFAULT -14.0,
    energy REAL NOT NULL DEFAULT 0.5,
    intro_silence_ms INTEGER NOT NULL DEFAULT 0,
    outro_silence_ms INTEGER NOT NULL DEFAULT 0,
    beat_grid_json TEXT NOT NULL DEFAULT '[]',
    confidence REAL NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    updated_at INTEGER NOT NULL,
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS local_folders (
    path TEXT PRIMARY KEY,
    added_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS local_files (
    path TEXT PRIMARY KEY,
    track_id TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    mod_time INTEGER NOT NULL,
    missing INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_local_files_track ON local_files(track_id);

CREATE TABLE IF NOT EXISTS artwork_cache (
    cache_key TEXT PRIMARY KEY,
    file_path TEXT NOT NULL,
    mime_type TEXT NOT NULL DEFAULT 'image/jpeg',
    byte_size INTEGER NOT NULL DEFAULT 0,
    last_accessed INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS lyrics_cache (
    track_id TEXT PRIMARY KEY,
    plain_lyrics TEXT NOT NULL DEFAULT '',
    synced_lrc TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT '',
    updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS user_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
