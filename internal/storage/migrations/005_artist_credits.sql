CREATE TABLE IF NOT EXISTS track_artists (
    track_id TEXT NOT NULL,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'primary',
    position INTEGER NOT NULL,
    PRIMARY KEY (track_id, position),
    FOREIGN KEY (track_id) REFERENCES tracks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_track_artists_artist_id ON track_artists(artist_id);
CREATE INDEX IF NOT EXISTS idx_track_artists_artist_name ON track_artists(artist_name);

CREATE TABLE IF NOT EXISTS album_artists (
    album_id TEXT NOT NULL,
    artist_id TEXT NOT NULL DEFAULT '',
    artist_name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'primary',
    position INTEGER NOT NULL,
    PRIMARY KEY (album_id, position),
    FOREIGN KEY (album_id) REFERENCES albums(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_album_artists_artist_id ON album_artists(artist_id);

-- Safely backfill existing single-artist credits without inventing or splitting names.
INSERT OR IGNORE INTO track_artists (track_id, artist_id, artist_name, role, position)
SELECT id, artist_id, artist_name, 'primary', 0
FROM tracks
WHERE TRIM(artist_name) <> '';

INSERT OR IGNORE INTO album_artists (album_id, artist_id, artist_name, role, position)
SELECT id, artist_id, artist_name, 'primary', 0
FROM albums
WHERE TRIM(artist_name) <> '';
