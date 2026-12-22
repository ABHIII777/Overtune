# Database Architecture

## Engine & Migrations

Overtune uses **SQLite** via the pure-Go `modernc.org/sqlite` driver (`internal/storage/sqlite.go`), configured with `PRAGMA foreign_keys = ON` and `PRAGMA journal_mode = WAL`.

Schema changes are managed strictly through embedded, versioned SQL migrations in `internal/storage/migrations/`, recorded in `schema_migrations`.

## Core Tables (`001_initial.sql`)

- `artists`, `albums`, `tracks` — Provider-independent metadata with indexes on `title`, `artist_name`, and `source_type`.
- `playlists`, `playlist_tracks` — Ordered playlist membership with `ON DELETE CASCADE`.
- `liked_tracks` — Persistent liked track IDs.
- `listening_history` — Timestamped play log indexed by `played_at DESC`.
- `queue_items` — Persistent queue snapshot.
- `track_analysis` — Flow audio analysis (BPM, Camelot/musical key, loudness LUFS, energy, intro/outro silence, beat grid JSON, confidence, status).
- `local_folders`, `local_files` — Indexed local music paths, file sizes, modification times, and missing-file flags.
- `artwork_cache` — Disk-backed artwork metadata independent of audio caching.
- `lyrics_cache` — Cached plain and synchronized LRC lyrics.
- `user_settings` — Key-value persisted application, playback, and Flow preferences.
