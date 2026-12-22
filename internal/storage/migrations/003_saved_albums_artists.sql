CREATE TABLE IF NOT EXISTS saved_albums (
    album_id TEXT PRIMARY KEY,
    saved_at INTEGER NOT NULL,
    FOREIGN KEY (album_id) REFERENCES albums(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS saved_artists (
    artist_id TEXT PRIMARY KEY,
    saved_at INTEGER NOT NULL,
    FOREIGN KEY (artist_id) REFERENCES artists(id) ON DELETE CASCADE
);
