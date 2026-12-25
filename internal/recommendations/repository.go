package recommendations

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"overtune/internal/catalog"
)

// Repository persists and queries behavioral signals, affinities, and recommendation history.
type Repository struct {
	db       *sql.DB
	userIDFn func() string
}

// NewRepository creates a SQLite-backed recommendation Repository.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// SetUserIDProvider configures the active user ID resolver so all behavioral
// signals, affinities, search history, and caches are isolated per account.
func (r *Repository) SetUserIDProvider(fn func() string) {
	if r != nil {
		r.userIDFn = fn
	}
}

func (r *Repository) activeUserID() string {
	if r != nil && r.userIDFn != nil {
		if id := strings.TrimSpace(r.userIDFn()); id != "" {
			return id
		}
	}
	return "local"
}

// NormalizeArtistKey produces a canonical key for artist affinity lookups.
func NormalizeArtistKey(artistID, artistName string) string {
	if id := strings.TrimSpace(artistID); id != "" {
		return "id:" + id
	}
	return "name:" + strings.ToLower(strings.TrimSpace(artistName))
}

// RecordEventAndUpdateAffinity atomically logs a listening/feedback event and updates
// track, artist, and genre affinity scores inside a single SQLite transaction.
func (r *Repository) RecordEventAndUpdateAffinity(
	ctx context.Context,
	ev ListeningEvent,
	trackDelta, artistDelta, genreDelta float64,
	isPlay, isSkip, isDislike, isHide bool,
) error {
	if r == nil || r.db == nil || strings.TrimSpace(ev.TrackID) == "" {
		return nil
	}
	now := ev.CreatedAt
	if now == 0 {
		now = time.Now().Unix()
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	uid := r.activeUserID()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO listening_events (
			user_id, track_id, artist_id, artist_name, genre, event_type,
			position_ms, duration_ms, session_id, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uid, ev.TrackID, ev.ArtistID, ev.ArtistName, ev.Genre, string(ev.EventType),
		ev.PositionMs, ev.DurationMs, ev.SessionID, now,
	); err != nil {
		return err
	}

	playInc := 0
	if isPlay {
		playInc = 1
	}
	skipInc := 0
	if isSkip {
		skipInc = 1
	}
	dislikeInt := 0
	if isDislike {
		dislikeInt = 1
	}
	hideInt := 0
	if isHide {
		hideInt = 1
	}
	lastPlayed := int64(0)
	if isPlay {
		lastPlayed = now
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO track_affinity (
			user_id, track_id, score, play_count, skip_count, disliked, hidden, last_played_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, track_id) DO UPDATE SET
			score = MAX(-5.0, MIN(10.0, track_affinity.score + excluded.score)),
			play_count = track_affinity.play_count + excluded.play_count,
			skip_count = track_affinity.skip_count + excluded.skip_count,
			disliked = CASE WHEN excluded.disliked = 1 THEN 1 ELSE track_affinity.disliked END,
			hidden = CASE WHEN excluded.hidden = 1 THEN 1 ELSE track_affinity.hidden END,
			last_played_at = CASE WHEN excluded.last_played_at > 0 THEN excluded.last_played_at ELSE track_affinity.last_played_at END,
			updated_at = excluded.updated_at`,
		uid, ev.TrackID, trackDelta, playInc, skipInc, dislikeInt, hideInt, lastPlayed, now,
	); err != nil {
		return err
	}

	if artistKey := NormalizeArtistKey(ev.ArtistID, ev.ArtistName); artistKey != "name:" {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO artist_affinity (
				user_id, artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id, artist_key) DO UPDATE SET
				artist_id = CASE WHEN excluded.artist_id <> '' THEN excluded.artist_id ELSE artist_affinity.artist_id END,
				artist_name = CASE WHEN excluded.artist_name <> '' THEN excluded.artist_name ELSE artist_affinity.artist_name END,
				score = MAX(-5.0, MIN(10.0, artist_affinity.score + excluded.score)),
				play_count = artist_affinity.play_count + excluded.play_count,
				skip_count = artist_affinity.skip_count + excluded.skip_count,
				last_played_at = CASE WHEN excluded.last_played_at > 0 THEN excluded.last_played_at ELSE artist_affinity.last_played_at END,
				updated_at = excluded.updated_at`,
			uid, artistKey, ev.ArtistID, ev.ArtistName, artistDelta, playInc, skipInc, lastPlayed, now,
		); err != nil {
			return err
		}
	}

	if g := strings.ToLower(strings.TrimSpace(ev.Genre)); g != "" && genreDelta != 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO genre_affinity (
				user_id, genre, score, play_count, last_played_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id, genre) DO UPDATE SET
				score = MAX(-5.0, MIN(10.0, genre_affinity.score + excluded.score)),
				play_count = genre_affinity.play_count + excluded.play_count,
				last_played_at = CASE WHEN excluded.last_played_at > 0 THEN excluded.last_played_at ELSE genre_affinity.last_played_at END,
				updated_at = excluded.updated_at`,
			uid, g, genreDelta, playInc, lastPlayed, now,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ClearDislike removes an explicit dislike flag when a user subsequently likes a track.
func (r *Repository) ClearDislike(ctx context.Context, trackID string) error {
	if r == nil || r.db == nil || strings.TrimSpace(trackID) == "" {
		return nil
	}
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `UPDATE track_affinity SET disliked = 0, hidden = 0 WHERE user_id = ? AND track_id = ?`, uid, trackID)
	return err
}

// RecordRecommendations persists generated recommendations for repetition avoidance and auditability.
func (r *Repository) RecordRecommendations(ctx context.Context, sessionID string, recs []ScoredRecommendation) error {
	if r == nil || r.db == nil || len(recs) == 0 {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO recommendation_history (user_id, track_id, source, reason, score, session_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, rec := range recs {
		if _, err := stmt.ExecContext(ctx,
			uid, rec.Track.ID, string(rec.Source), rec.Reason, rec.Score.TotalScore, sessionID, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LoadProfile populates affinity maps, recent plays, liked tracks, and prior recommendations.
func (r *Repository) LoadProfile(ctx context.Context, recentLimit int) (
	trackAff map[string]TrackAffinity,
	artistAff map[string]ArtistAffinity,
	genreAff map[string]GenreAffinity,
	recentTracks map[string]int64,
	prevRecs map[string]int64,
	liked map[string]bool,
	library []catalog.Track,
	err error,
) {
	trackAff = make(map[string]TrackAffinity)
	artistAff = make(map[string]ArtistAffinity)
	genreAff = make(map[string]GenreAffinity)
	recentTracks = make(map[string]int64)
	prevRecs = make(map[string]int64)
	liked = make(map[string]bool)

	if r == nil || r.db == nil {
		return
	}
	uid := r.activeUserID()

	if rows, qErr := r.db.QueryContext(ctx, `
		SELECT track_id, score, play_count, skip_count, disliked, hidden, last_played_at, updated_at
		FROM track_affinity
		WHERE user_id = ?
		ORDER BY updated_at DESC LIMIT 500`, uid); qErr == nil {
		for rows.Next() {
			var ta TrackAffinity
			var disliked, hidden int
			if sErr := rows.Scan(&ta.TrackID, &ta.Score, &ta.PlayCount, &ta.SkipCount, &disliked, &hidden, &ta.LastPlayedAt, &ta.UpdatedAt); sErr == nil {
				ta.Disliked = disliked == 1
				ta.Hidden = hidden == 1
				trackAff[ta.TrackID] = ta
			}
		}
		_ = rows.Close()
	}

	if rows, qErr := r.db.QueryContext(ctx, `
		SELECT artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at
		FROM artist_affinity
		WHERE user_id = ?
		ORDER BY updated_at DESC LIMIT 300`, uid); qErr == nil {
		for rows.Next() {
			var aa ArtistAffinity
			if sErr := rows.Scan(&aa.ArtistKey, &aa.ArtistID, &aa.ArtistName, &aa.Score, &aa.PlayCount, &aa.SkipCount, &aa.LastPlayedAt, &aa.UpdatedAt); sErr == nil {
				artistAff[aa.ArtistKey] = aa
			}
		}
		_ = rows.Close()
	}

	if rows, qErr := r.db.QueryContext(ctx, `
		SELECT genre, score, play_count, last_played_at, updated_at
		FROM genre_affinity
		WHERE user_id = ?
		ORDER BY score DESC LIMIT 100`, uid); qErr == nil {
		for rows.Next() {
			var ga GenreAffinity
			if sErr := rows.Scan(&ga.Genre, &ga.Score, &ga.PlayCount, &ga.LastPlayedAt, &ga.UpdatedAt); sErr == nil {
				genreAff[ga.Genre] = ga
			}
		}
		_ = rows.Close()
	}

	if recentLimit <= 0 {
		recentLimit = 30
	}
	if rows, qErr := r.db.QueryContext(ctx, `
		SELECT track_id, MAX(played_at)
		FROM listening_history
		WHERE user_id = ?
		GROUP BY track_id
		ORDER BY MAX(played_at) DESC
		LIMIT ?`, uid, recentLimit); qErr == nil {
		for rows.Next() {
			var id string
			var ts int64
			if sErr := rows.Scan(&id, &ts); sErr == nil {
				recentTracks[id] = ts
			}
		}
		_ = rows.Close()
	}

	if rows, qErr := r.db.QueryContext(ctx, `
		SELECT track_id, MAX(created_at)
		FROM recommendation_history
		WHERE user_id = ?
		GROUP BY track_id
		ORDER BY MAX(created_at) DESC
		LIMIT 100`, uid); qErr == nil {
		for rows.Next() {
			var id string
			var ts int64
			if sErr := rows.Scan(&id, &ts); sErr == nil {
				prevRecs[id] = ts
			}
		}
		_ = rows.Close()
	}

	if rows, qErr := r.db.QueryContext(ctx, `SELECT track_id FROM liked_tracks WHERE user_id = ?`, uid); qErr == nil {
		for rows.Next() {
			var id string
			if sErr := rows.Scan(&id); sErr == nil {
				liked[id] = true
			}
		}
		_ = rows.Close()
	}

	if rows, qErr := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN lt.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked
		FROM tracks t
		LEFT JOIN liked_tracks lt ON lt.track_id = t.id AND lt.user_id = ?
		ORDER BY is_liked DESC, t.updated_at DESC
		LIMIT 80`, uid); qErr == nil {
		for rows.Next() {
			var t catalog.Track
			var isLiked int
			if sErr := rows.Scan(
				&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
				&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey,
				&isLiked,
			); sErr == nil {
				t.IsLiked = isLiked == 1
				library = append(library, t)
			}
		}
		_ = rows.Close()
	}

	return
}
