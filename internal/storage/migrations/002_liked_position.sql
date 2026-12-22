ALTER TABLE liked_tracks ADD COLUMN position INTEGER NOT NULL DEFAULT 0;

UPDATE liked_tracks
SET position = (
    SELECT COUNT(*)
    FROM liked_tracks l2
    WHERE l2.liked_at > liked_tracks.liked_at
       OR (l2.liked_at = liked_tracks.liked_at AND l2.track_id < liked_tracks.track_id)
);

CREATE INDEX IF NOT EXISTS idx_liked_tracks_position ON liked_tracks(position ASC);
