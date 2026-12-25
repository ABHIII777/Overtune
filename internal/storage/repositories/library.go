package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"overtune/internal/catalog"
	"overtune/internal/transition"
)

// LibraryRepository provides persistent SQLite operations for tracks, playlists,
// liked songs, listening history, local folders/files, and user settings.
type LibraryRepository struct {
	db       *sql.DB
	userIDFn func() string
}

func NewLibraryRepository(db *sql.DB) *LibraryRepository {
	return &LibraryRepository{db: db}
}

// SetUserIDProvider configures the dynamic active user ID resolver used to
// scope playlists, likes, history, saved albums/artists, and settings.
func (r *LibraryRepository) SetUserIDProvider(fn func() string) {
	if r != nil {
		r.userIDFn = fn
	}
}

func (r *LibraryRepository) activeUserID() string {
	if r != nil && r.userIDFn != nil {
		if id := strings.TrimSpace(r.userIDFn()); id != "" {
			return id
		}
	}
	return "local"
}

func (r *LibraryRepository) UpsertTrack(ctx context.Context, t catalog.Track) error {
	hadStructuredCredits := len(t.Artists) > 0
	catalog.NormalizeTrackArtists(&t)
	now := time.Now().Unix()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tracks (id, title, artist_id, artist_name, album_id, album_title, duration_ms, artwork_url, source_type, accent_color, bpm, musical_key, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			artist_id = excluded.artist_id,
			artist_name = excluded.artist_name,
			album_id = excluded.album_id,
			album_title = excluded.album_title,
			duration_ms = excluded.duration_ms,
			artwork_url = excluded.artwork_url,
			source_type = excluded.source_type,
			accent_color = excluded.accent_color,
			bpm = excluded.bpm,
			musical_key = excluded.musical_key,
			updated_at = excluded.updated_at
	`, t.ID, t.Title, t.ArtistID, t.ArtistName, t.AlbumID, t.AlbumTitle, t.DurationMs, t.ArtworkURL, t.SourceType, t.AccentColor, t.BPM, t.MusicalKey, now); err != nil {
		return err
	}

	if len(t.Artists) > 0 {
		existingCount := 0
		if !hadStructuredCredits {
			_ = tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM track_artists WHERE track_id = ?`, t.ID).Scan(&existingCount)
		}
		if hadStructuredCredits || existingCount == 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM track_artists WHERE track_id = ?`, t.ID); err != nil {
				return err
			}
			for pos, c := range t.Artists {
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO track_artists (track_id, artist_id, artist_name, role, position)
					VALUES (?, ?, ?, ?, ?)
				`, t.ID, c.ID, c.Name, c.Role, pos); err != nil {
					return err
				}
			}
		}
	}

	return tx.Commit()
}

func (r *LibraryRepository) hydrateTracksArtists(ctx context.Context, tracks []catalog.Track) error {
	if len(tracks) == 0 {
		return nil
	}
	ids := make([]string, 0, len(tracks))
	idxMap := make(map[string][]int, len(tracks))
	for i := range tracks {
		ids = append(ids, tracks[i].ID)
		idxMap[tracks[i].ID] = append(idxMap[tracks[i].ID], i)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT track_id, artist_id, artist_name, role
		FROM track_artists
		WHERE track_id IN (`+placeholders+`)
		ORDER BY track_id ASC, position ASC
	`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	grouped := make(map[string][]catalog.ArtistCredit)
	for rows.Next() {
		var trackID, artistID, artistName, role string
		if err := rows.Scan(&trackID, &artistID, &artistName, &role); err != nil {
			return err
		}
		grouped[trackID] = append(grouped[trackID], catalog.ArtistCredit{
			ID:         artistID,
			Name:       artistName,
			Role:       role,
			ProviderID: artistID,
		})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, idxs := range idxMap {
		credits := grouped[id]
		for _, idx := range idxs {
			if len(credits) > 0 {
				tracks[idx].Artists = append([]catalog.ArtistCredit(nil), credits...)
			}
			catalog.NormalizeTrackArtists(&tracks[idx])
		}
	}
	return nil
}

func (r *LibraryRepository) ListTracks(ctx context.Context, sourceFilter string) ([]catalog.Track, error) {
	uid := r.activeUserID()
	query := `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN l.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked
		FROM tracks t
		LEFT JOIN liked_tracks l ON l.track_id = t.id AND l.user_id = ?
	`
	args := []any{uid}
	if sourceFilter != "" {
		query += ` WHERE t.source_type = ?`
		args = append(args, sourceFilter)
	}
	query += ` ORDER BY t.updated_at DESC, t.title ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out = make([]catalog.Track, 0)
	for rows.Next() {
		var t catalog.Track
		var likedInt int
		if err := rows.Scan(
			&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
			&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey, &likedInt,
		); err != nil {
			return nil, err
		}
		t.IsLiked = likedInt == 1
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = r.hydrateTracksArtists(ctx, out)
	return out, nil
}

func (r *LibraryRepository) GetTrackByID(ctx context.Context, id string) (catalog.Track, bool, error) {
	uid := r.activeUserID()
	var t catalog.Track
	var likedInt int
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN l.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked
		FROM tracks t
		LEFT JOIN liked_tracks l ON l.track_id = t.id AND l.user_id = ?
		WHERE t.id = ?
	`, uid, id).Scan(
		&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
		&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey, &likedInt,
	)
	if err == sql.ErrNoRows {
		return catalog.Track{}, false, nil
	}
	if err != nil {
		return catalog.Track{}, false, err
	}
	t.IsLiked = likedInt == 1
	single := []catalog.Track{t}
	_ = r.hydrateTracksArtists(ctx, single)
	return single[0], true, nil
}

func (r *LibraryRepository) SetLiked(ctx context.Context, trackID string, liked bool) error {
	uid := r.activeUserID()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if liked {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM liked_tracks WHERE user_id = ? AND track_id = ?`, uid, trackID).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			return tx.Commit()
		}
		var minPos sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT MIN(position) FROM liked_tracks WHERE user_id = ?`, uid).Scan(&minPos); err != nil {
			return err
		}
		pos := 0
		if minPos.Valid {
			pos = int(minPos.Int64) - 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO liked_tracks (user_id, track_id, liked_at, position) VALUES (?, ?, ?, ?)
		`, uid, trackID, time.Now().Unix(), pos); err != nil {
			return err
		}
		return tx.Commit()
	}

	var oldPos int
	err = tx.QueryRowContext(ctx, `SELECT position FROM liked_tracks WHERE user_id = ? AND track_id = ?`, uid, trackID).Scan(&oldPos)
	if err == sql.ErrNoRows {
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM liked_tracks WHERE user_id = ? AND track_id = ?`, uid, trackID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE liked_tracks SET position = position - 1 WHERE user_id = ? AND position > ?`, uid, oldPos); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LibraryRepository) ReorderLikedTracks(ctx context.Context, fromIndex, toIndex int) error {
	if fromIndex == toIndex {
		return nil
	}
	uid := r.activeUserID()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `SELECT track_id FROM liked_tracks WHERE user_id = ? ORDER BY position ASC, liked_at DESC`, uid)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if fromIndex < 0 || fromIndex >= len(ids) || toIndex < 0 || toIndex >= len(ids) {
		return fmt.Errorf("liked track index out of range")
	}

	item := ids[fromIndex]
	ids = append(ids[:fromIndex], ids[fromIndex+1:]...)
	ids = append(ids[:toIndex], append([]string{item}, ids[toIndex:]...)...)

	for i, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE liked_tracks SET position = ? WHERE user_id = ? AND track_id = ?`, i, uid, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *LibraryRepository) ListLikedTrackIDs(ctx context.Context) (map[string]bool, error) {
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `SELECT track_id FROM liked_tracks WHERE user_id = ?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		res[id] = true
	}
	return res, rows.Err()
}

func (r *LibraryRepository) CreatePlaylist(ctx context.Context, id, title, description string) (catalog.Playlist, error) {
	uid := r.activeUserID()
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO playlists (id, user_id, title, description, artwork_url, accent_color, created_at, updated_at)
		VALUES (?, ?, ?, ?, '', '#38bdf8', ?, ?)
	`, id, uid, title, description, now, now)
	if err != nil {
		return catalog.Playlist{}, err
	}
	return catalog.Playlist{
		ID:          id,
		Title:       title,
		Description: description,
		AccentColor: "#38bdf8",
		Tracks:      []catalog.Track{},
	}, nil
}

func (r *LibraryRepository) AddTrackToPlaylist(ctx context.Context, playlistID, trackID string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var maxPos sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT MAX(position) FROM playlist_tracks WHERE playlist_id = ?`, playlistID).Scan(&maxPos); err != nil {
		return err
	}
	nextPos := 0
	if maxPos.Valid {
		nextPos = int(maxPos.Int64) + 1
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO playlist_tracks (playlist_id, track_id, position, added_at)
		VALUES (?, ?, ?, ?)
	`, playlistID, trackID, nextPos, time.Now().Unix()); err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `
		UPDATE playlists
		SET updated_at = ?,
		    artwork_url = CASE
		        WHEN artwork_url = '' THEN COALESCE((SELECT artwork_url FROM tracks WHERE id = ?), '')
		        ELSE artwork_url
		    END
		WHERE id = ?
	`, time.Now().Unix(), trackID, playlistID)
	return tx.Commit()
}

func (r *LibraryRepository) RemoveTrackFromPlaylist(ctx context.Context, playlistID string, position int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	type item struct {
		trackID string
		addedAt int64
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT track_id, added_at FROM playlist_tracks
		WHERE playlist_id = ?
		ORDER BY position ASC
	`, playlistID)
	if err != nil {
		return err
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.trackID, &it.addedAt); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if position < 0 || position >= len(items) {
		return fmt.Errorf("playlist track position %d out of range", position)
	}
	items = append(items[:position], items[position+1:]...)

	if _, err := tx.ExecContext(ctx, `DELETE FROM playlist_tracks WHERE playlist_id = ?`, playlistID); err != nil {
		return err
	}
	for i, it := range items {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO playlist_tracks (playlist_id, track_id, position, added_at)
			VALUES (?, ?, ?, ?)
		`, playlistID, it.trackID, i, it.addedAt); err != nil {
			return err
		}
	}
	_, _ = tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, time.Now().Unix(), playlistID)
	return tx.Commit()
}

func (r *LibraryRepository) ReorderPlaylistTracks(ctx context.Context, playlistID string, fromIndex, toIndex int) error {
	if fromIndex == toIndex {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	type item struct {
		trackID string
		addedAt int64
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT track_id, added_at FROM playlist_tracks
		WHERE playlist_id = ?
		ORDER BY position ASC
	`, playlistID)
	if err != nil {
		return err
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.trackID, &it.addedAt); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if fromIndex < 0 || fromIndex >= len(items) || toIndex < 0 || toIndex >= len(items) {
		return fmt.Errorf("playlist track index out of range")
	}

	moved := items[fromIndex]
	items = append(items[:fromIndex], items[fromIndex+1:]...)
	items = append(items[:toIndex], append([]item{moved}, items[toIndex:]...)...)

	if _, err := tx.ExecContext(ctx, `DELETE FROM playlist_tracks WHERE playlist_id = ?`, playlistID); err != nil {
		return err
	}
	for i, it := range items {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO playlist_tracks (playlist_id, track_id, position, added_at)
			VALUES (?, ?, ?, ?)
		`, playlistID, it.trackID, i, it.addedAt); err != nil {
			return err
		}
	}
	_, _ = tx.ExecContext(ctx, `UPDATE playlists SET updated_at = ? WHERE id = ?`, time.Now().Unix(), playlistID)
	return tx.Commit()
}

func (r *LibraryRepository) RenamePlaylist(ctx context.Context, playlistID, title, description string) error {
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `
		UPDATE playlists SET title = ?, description = ?, updated_at = ? WHERE id = ? AND user_id = ?
	`, title, description, time.Now().Unix(), playlistID, uid)
	return err
}

func (r *LibraryRepository) DeletePlaylist(ctx context.Context, playlistID string) error {
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `DELETE FROM playlists WHERE id = ? AND user_id = ?`, playlistID, uid)
	return err
}

func (r *LibraryRepository) ListPlaylists(ctx context.Context) ([]catalog.Playlist, error) {
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.title, p.description, p.artwork_url, p.accent_color, COUNT(pt.track_id)
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		WHERE p.user_id = ?
		GROUP BY p.id
		ORDER BY p.updated_at DESC
	`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]catalog.Playlist, 0)
	for rows.Next() {
		var p catalog.Playlist
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &p.ArtworkURL, &p.AccentColor, &p.TrackCount); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *LibraryRepository) RecordHistory(ctx context.Context, trackID string) error {
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO listening_history (user_id, track_id, played_at) VALUES (?, ?, ?)
	`, uid, trackID, time.Now().Unix())
	return err
}

func (r *LibraryRepository) ListRecentHistory(ctx context.Context, limit int) ([]catalog.Track, error) {
	if limit <= 0 {
		limit = 20
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN l.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked
		FROM listening_history h
		JOIN tracks t ON t.id = h.track_id
		LEFT JOIN liked_tracks l ON l.track_id = t.id AND l.user_id = ?
		WHERE h.user_id = ?
		GROUP BY t.id
		ORDER BY MAX(h.played_at) DESC, MAX(h.id) DESC
		LIMIT ?
	`, uid, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]catalog.Track, 0)
	for rows.Next() {
		var t catalog.Track
		var likedInt int
		if err := rows.Scan(
			&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
			&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey, &likedInt,
		); err != nil {
			return nil, err
		}
		t.IsLiked = likedInt == 1
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = r.hydrateTracksArtists(ctx, out)
	return out, nil
}

func (r *LibraryRepository) AddLocalFolder(ctx context.Context, path string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO local_folders (path, added_at) VALUES (?, ?)
		ON CONFLICT(path) DO NOTHING
	`, path, time.Now().Unix())
	return err
}

func (r *LibraryRepository) ListLocalFolders(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT path FROM local_folders ORDER BY added_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *LibraryRepository) GetLocalFileMeta(ctx context.Context, path string) (int64, int64, bool, error) {
	var size, mod int64
	err := r.db.QueryRowContext(ctx, `SELECT file_size, mod_time FROM local_files WHERE path = ? AND missing = 0`, path).Scan(&size, &mod)
	if err == sql.ErrNoRows {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, err
	}
	return size, mod, true, nil
}

func (r *LibraryRepository) UpsertLocalFile(ctx context.Context, path, trackID string, fileSize, modTime int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO local_files (path, track_id, file_size, mod_time, missing)
		VALUES (?, ?, ?, ?, 0)
		ON CONFLICT(path) DO UPDATE SET
			track_id = excluded.track_id,
			file_size = excluded.file_size,
			mod_time = excluded.mod_time,
			missing = 0
	`, path, trackID, fileSize, modTime)
	return err
}

func (r *LibraryRepository) ResolveLocalPath(ctx context.Context, trackID string) (string, error) {
	var p string
	err := r.db.QueryRowContext(ctx, `SELECT path FROM local_files WHERE track_id = ? AND missing = 0 LIMIT 1`, trackID).Scan(&p)
	if err != nil {
		return "", fmt.Errorf("local file for track %s: %w", trackID, err)
	}
	return p, nil
}

func (r *LibraryRepository) SetSetting(ctx context.Context, key, value string) error {
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, key, value, updated_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`, uid, key, value, time.Now().Unix())
	return err
}

func (r *LibraryRepository) GetSetting(ctx context.Context, key string) (string, bool, error) {
	uid := r.activeUserID()
	var val string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM user_settings WHERE user_id = ? AND key = ?`, uid, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

func (r *LibraryRepository) ListLikedTracks(ctx context.Context) ([]catalog.Track, error) {
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key
		FROM liked_tracks l
		JOIN tracks t ON t.id = l.track_id
		WHERE l.user_id = ?
		ORDER BY l.position ASC, l.liked_at DESC
	`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]catalog.Track, 0)
	for rows.Next() {
		var t catalog.Track
		if err := rows.Scan(
			&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
			&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey,
		); err != nil {
			return nil, err
		}
		t.IsLiked = true
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = r.hydrateTracksArtists(ctx, out)
	return out, nil
}

func (r *LibraryRepository) IsLiked(ctx context.Context, trackID string) (bool, error) {
	uid := r.activeUserID()
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM liked_tracks WHERE user_id = ? AND track_id = ?`, uid, trackID).Scan(&count)
	return count > 0, err
}

func (r *LibraryRepository) GetPlaylistWithTracks(ctx context.Context, playlistID string) (catalog.Playlist, error) {
	uid := r.activeUserID()
	var p catalog.Playlist
	err := r.db.QueryRowContext(ctx, `
		SELECT id, title, description, artwork_url, accent_color
		FROM playlists WHERE id = ? AND user_id = ?
	`, playlistID, uid).Scan(&p.ID, &p.Title, &p.Description, &p.ArtworkURL, &p.AccentColor)
	if err != nil {
		return catalog.Playlist{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN l.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked
		FROM playlist_tracks pt
		JOIN tracks t ON t.id = pt.track_id
		LEFT JOIN liked_tracks l ON l.track_id = t.id AND l.user_id = ?
		WHERE pt.playlist_id = ?
		ORDER BY pt.position ASC
	`, uid, playlistID)
	if err != nil {
		return catalog.Playlist{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var t catalog.Track
		var likedInt int
		if err := rows.Scan(
			&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
			&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey, &likedInt,
		); err != nil {
			return catalog.Playlist{}, err
		}
		t.IsLiked = likedInt == 1
		p.Tracks = append(p.Tracks, t)
	}
	if err := rows.Err(); err != nil {
		return catalog.Playlist{}, err
	}
	_ = r.hydrateTracksArtists(ctx, p.Tracks)
	p.TrackCount = len(p.Tracks)
	return p, nil
}

func (r *LibraryRepository) SaveQueue(ctx context.Context, tracks []catalog.Track, queueIndex int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM queue_items`); err != nil {
		return err
	}
	now := time.Now().Unix()
	for idx, t := range tracks {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tracks (id, title, artist_id, artist_name, album_id, album_title, duration_ms, artwork_url, source_type, accent_color, bpm, musical_key, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO NOTHING
		`, t.ID, t.Title, t.ArtistID, t.ArtistName, t.AlbumID, t.AlbumTitle, t.DurationMs, t.ArtworkURL, t.SourceType, t.AccentColor, t.BPM, t.MusicalKey, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO queue_items (position, track_id) VALUES (?, ?)`, idx, t.ID); err != nil {
			return err
		}
	}
	uid := r.activeUserID()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, key, value, updated_at) VALUES (?, 'queue_index', ?, ?)
		ON CONFLICT(user_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at
	`, uid, strconv.Itoa(queueIndex), now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LibraryRepository) LoadQueue(ctx context.Context) ([]catalog.Track, int, error) {
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN l.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked
		FROM queue_items q
		JOIN tracks t ON t.id = q.track_id
		LEFT JOIN liked_tracks l ON l.track_id = t.id AND l.user_id = ?
		ORDER BY q.position ASC
	`, uid)
	if err != nil {
		return nil, -1, err
	}
	defer rows.Close()

	tracks := make([]catalog.Track, 0)
	for rows.Next() {
		var t catalog.Track
		var likedInt int
		if err := rows.Scan(
			&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
			&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey, &likedInt,
		); err != nil {
			return nil, -1, err
		}
		t.IsLiked = likedInt == 1
		tracks = append(tracks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, -1, err
	}
	_ = r.hydrateTracksArtists(ctx, tracks)

	idx := -1
	if val, ok, err := r.GetSetting(ctx, "queue_index"); err == nil && ok {
		if parsed, err := strconv.Atoi(val); err == nil {
			idx = parsed
		}
	}
	if len(tracks) == 0 {
		idx = -1
	} else if idx >= len(tracks) {
		idx = len(tracks) - 1
	}
	return tracks, idx, nil
}

func (r *LibraryRepository) SaveTrackAnalysis(ctx context.Context, a transition.TrackAnalysis) error {
	beatJSON, _ := json.Marshal(a.BeatGrid)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO track_analysis (track_id, bpm, musical_key, loudness_lufs, energy, intro_silence_ms, outro_silence_ms, beat_grid_json, confidence, status, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(track_id) DO UPDATE SET
			bpm = excluded.bpm,
			musical_key = excluded.musical_key,
			loudness_lufs = excluded.loudness_lufs,
			energy = excluded.energy,
			intro_silence_ms = excluded.intro_silence_ms,
			outro_silence_ms = excluded.outro_silence_ms,
			beat_grid_json = excluded.beat_grid_json,
			confidence = excluded.confidence,
			status = excluded.status,
			updated_at = excluded.updated_at
	`, a.TrackID, a.BPM, a.MusicalKey, a.LoudnessLUFS, a.Energy, a.IntroSilenceMs, a.OutroSilenceMs, string(beatJSON), a.Confidence, string(a.Status), time.Now().Unix())
	return err
}

func (r *LibraryRepository) GetTrackAnalysis(ctx context.Context, trackID string) (transition.TrackAnalysis, bool, error) {
	var a transition.TrackAnalysis
	var beatJSON, statusStr string
	err := r.db.QueryRowContext(ctx, `
		SELECT track_id, bpm, musical_key, loudness_lufs, energy, intro_silence_ms, outro_silence_ms, beat_grid_json, confidence, status
		FROM track_analysis WHERE track_id = ?
	`, trackID).Scan(&a.TrackID, &a.BPM, &a.MusicalKey, &a.LoudnessLUFS, &a.Energy, &a.IntroSilenceMs, &a.OutroSilenceMs, &beatJSON, &a.Confidence, &statusStr)
	if err == sql.ErrNoRows {
		return transition.TrackAnalysis{}, false, nil
	}
	if err != nil {
		return transition.TrackAnalysis{}, false, err
	}
	a.Status = transition.AnalysisStatus(statusStr)
	_ = json.Unmarshal([]byte(beatJSON), &a.BeatGrid)
	return a, true, nil
}

func (r *LibraryRepository) MarkMissingLocalFiles(ctx context.Context, folderPrefix string, seenPaths map[string]bool) (int, error) {
	cleanPrefix := filepath.Clean(folderPrefix)
	rows, err := r.db.QueryContext(ctx, `SELECT path FROM local_files WHERE missing = 0`)
	if err != nil {
		return 0, err
	}
	var toMark []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err == nil {
			cleanP := filepath.Clean(p)
			inDir := cleanP == cleanPrefix || strings.HasPrefix(cleanP, cleanPrefix+string(filepath.Separator))
			if inDir && !seenPaths[p] && !seenPaths[cleanP] {
				toMark = append(toMark, p)
			}
		}
	}
	rows.Close()

	for _, p := range toMark {
		if _, err := r.db.ExecContext(ctx, `UPDATE local_files SET missing = 1 WHERE path = ?`, p); err != nil {
			return 0, err
		}
	}
	return len(toMark), nil
}

func (r *LibraryRepository) UpsertAlbum(ctx context.Context, a catalog.Album) error {
	catalog.NormalizeAlbumArtists(&a)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO albums (id, title, artist_id, artist_name, release_year, artwork_url, accent_color, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			artist_id = excluded.artist_id,
			artist_name = excluded.artist_name,
			release_year = excluded.release_year,
			artwork_url = excluded.artwork_url,
			accent_color = excluded.accent_color,
			updated_at = excluded.updated_at
	`, a.ID, a.Title, a.ArtistID, a.ArtistName, a.ReleaseYear, a.ArtworkURL, a.AccentColor, time.Now().Unix())
	return err
}

func (r *LibraryRepository) SetAlbumSaved(ctx context.Context, albumID string, saved bool) error {
	uid := r.activeUserID()
	if saved {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO saved_albums (user_id, album_id, saved_at) VALUES (?, ?, ?)
			ON CONFLICT(user_id, album_id) DO NOTHING
		`, uid, albumID, time.Now().Unix())
		return err
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM saved_albums WHERE user_id = ? AND album_id = ?`, uid, albumID)
	return err
}

func (r *LibraryRepository) IsAlbumSaved(ctx context.Context, albumID string) (bool, error) {
	uid := r.activeUserID()
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM saved_albums WHERE user_id = ? AND album_id = ?`, uid, albumID).Scan(&count)
	return count > 0, err
}

func (r *LibraryRepository) ListSavedAlbums(ctx context.Context) ([]catalog.Album, error) {
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.title, a.artist_id, a.artist_name, a.release_year, a.artwork_url, a.accent_color
		FROM saved_albums s
		JOIN albums a ON a.id = s.album_id
		WHERE s.user_id = ?
		ORDER BY s.saved_at DESC
	`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]catalog.Album, 0)
	for rows.Next() {
		var a catalog.Album
		if err := rows.Scan(&a.ID, &a.Title, &a.ArtistID, &a.ArtistName, &a.ReleaseYear, &a.ArtworkURL, &a.AccentColor); err != nil {
			return nil, err
		}
		a.Tracks = []catalog.Track{}
		catalog.NormalizeAlbumArtists(&a)
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *LibraryRepository) UpsertArtist(ctx context.Context, a catalog.Artist) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO artists (id, name, image_url, subscribers, description, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			image_url = excluded.image_url,
			subscribers = excluded.subscribers,
			description = excluded.description,
			updated_at = excluded.updated_at
	`, a.ID, a.Name, a.ImageURL, a.Subscribers, a.Description, time.Now().Unix())
	return err
}

func (r *LibraryRepository) SetArtistSaved(ctx context.Context, artistID string, saved bool) error {
	uid := r.activeUserID()
	if saved {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO saved_artists (user_id, artist_id, saved_at) VALUES (?, ?, ?)
			ON CONFLICT(user_id, artist_id) DO NOTHING
		`, uid, artistID, time.Now().Unix())
		return err
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM saved_artists WHERE user_id = ? AND artist_id = ?`, uid, artistID)
	return err
}

func (r *LibraryRepository) IsArtistSaved(ctx context.Context, artistID string) (bool, error) {
	uid := r.activeUserID()
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM saved_artists WHERE user_id = ? AND artist_id = ?`, uid, artistID).Scan(&count)
	return count > 0, err
}

func (r *LibraryRepository) ListSavedArtists(ctx context.Context) ([]catalog.Artist, error) {
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.name, a.image_url, a.subscribers, a.description
		FROM saved_artists s
		JOIN artists a ON a.id = s.artist_id
		WHERE s.user_id = ?
		ORDER BY s.saved_at DESC
	`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]catalog.Artist, 0)
	for rows.Next() {
		var a catalog.Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.ImageURL, &a.Subscribers, &a.Description); err != nil {
			return nil, err
		}
		a.TopTracks = []catalog.Track{}
		a.Albums = []catalog.Album{}
		out = append(out, a)
	}
	return out, rows.Err()
}
