package recommendations

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"overtune/internal/catalog"
)

// NormalizeQuery canonicalizes a search query for deduplicated search history matching.
func NormalizeQuery(q string) string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(q)))
	return strings.Join(fields, " ")
}

// BumpProfileVersion increments the persisted profile_state version inside the DB.
func (r *Repository) BumpProfileVersion(ctx context.Context) (int64, error) {
	if r == nil || r.db == nil {
		return 1, nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	var version int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at)
		VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET
			version = profile_state.version + 1,
			updated_at = excluded.updated_at
		RETURNING version`, uid, now).Scan(&version)
	if err != nil {
		return 1, err
	}
	return version, nil
}

// GetProfileVersion returns the current persisted profile version.
func (r *Repository) GetProfileVersion(ctx context.Context) int64 {
	if r == nil || r.db == nil {
		return 1
	}
	uid := r.activeUserID()
	var v int64 = 1
	_ = r.db.QueryRowContext(ctx, `SELECT version FROM profile_state WHERE user_id = ?`, uid).Scan(&v)
	return v
}

// RecordSearchQuery persists a submitted search query without treating it as a strong preference.
func (r *Repository) RecordSearchQuery(ctx context.Context, query string) error {
	if r == nil || r.db == nil {
		return nil
	}
	norm := NormalizeQuery(query)
	if norm == "" {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO search_history (user_id, query, normalized_query, selected_id, selected_type, created_at)
		VALUES (?, ?, ?, '', '', ?)`,
		uid, strings.TrimSpace(query), norm, now,
	)
	return err
}

// RecordSearchSelection persists a user's selection of a search result and applies a moderate affinity boost.
func (r *Repository) RecordSearchSelection(
	ctx context.Context,
	query, selectedID, selectedType, artistID, artistName, albumID, albumTitle string,
) error {
	if r == nil || r.db == nil || strings.TrimSpace(selectedID) == "" {
		return nil
	}
	now := time.Now().Unix()
	norm := NormalizeQuery(query)
	if norm == "" {
		norm = strings.ToLower(strings.TrimSpace(selectedID))
	}

	uid := r.activeUserID()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO search_history (user_id, query, normalized_query, selected_id, selected_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		uid, strings.TrimSpace(query), norm, selectedID, selectedType, now,
	); err != nil {
		return err
	}

	if artistName != "" || artistID != "" {
		key := NormalizeArtistKey(artistID, artistName)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO artist_affinity (user_id, artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at)
			VALUES (?, ?, ?, ?, 0.35, 0, 0, 0, ?)
			ON CONFLICT(user_id, artist_key) DO UPDATE SET
				artist_id = CASE WHEN artist_affinity.artist_id = '' THEN excluded.artist_id ELSE artist_affinity.artist_id END,
				artist_name = CASE WHEN artist_affinity.artist_name = '' THEN excluded.artist_name ELSE artist_affinity.artist_name END,
				score = MAX(-5.0, MIN(10.0, artist_affinity.score + 0.35)),
				updated_at = excluded.updated_at`,
			uid, key, artistID, artistName, now,
		); err != nil {
			return err
		}
	}

	if albumID != "" {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO album_affinity (user_id, album_id, album_title, artist_id, artist_name, score, play_count, saved, last_played_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 0.35, 0, 0, 0, ?)
			ON CONFLICT(user_id, album_id) DO UPDATE SET
				score = MAX(-5.0, MIN(10.0, album_affinity.score + 0.35)),
				updated_at = excluded.updated_at`,
			uid, albumID, albumTitle, artistID, artistName, now,
		); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at) VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET version = profile_state.version + 1, updated_at = excluded.updated_at`, uid, now); err != nil {
		return err
	}

	return tx.Commit()
}

// ListRecentSearches returns recent search history entries ordered newest-first.
func (r *Repository) ListRecentSearches(ctx context.Context, limit int) ([]SearchHistoryEntry, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 20
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, query, normalized_query, selected_id, selected_type, created_at
		FROM search_history
		WHERE user_id = ?
		ORDER BY created_at DESC
		LIMIT ?`, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SearchHistoryEntry
	for rows.Next() {
		var e SearchHistoryEntry
		if err := rows.Scan(&e.ID, &e.Query, &e.NormalizedQuery, &e.SelectedID, &e.SelectedType, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// UpsertTrackMetadataTags persists normalized genres and languages for a track when known.
func (r *Repository) UpsertTrackMetadataTags(ctx context.Context, trackID string, genres, languages []string) error {
	if r == nil || r.db == nil || strings.TrimSpace(trackID) == "" {
		return nil
	}
	if len(genres) == 0 && len(languages) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, g := range genres {
		ng := strings.ToLower(strings.TrimSpace(g))
		if ng == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO track_genres (track_id, genre) VALUES (?, ?)`, trackID, ng); err != nil {
			return err
		}
	}
	for _, l := range languages {
		nl := strings.ToLower(strings.TrimSpace(l))
		if nl == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO track_languages (track_id, language) VALUES (?, ?)`, trackID, nl); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RecordLanguageSignal updates language_affinity when a track with known language metadata is played/liked.
func (r *Repository) RecordLanguageSignal(ctx context.Context, language string, delta float64, isPlay bool) error {
	if r == nil || r.db == nil {
		return nil
	}
	nl := strings.ToLower(strings.TrimSpace(language))
	if nl == "" {
		return nil
	}
	now := time.Now().Unix()
	playInc := 0
	lastPlayed := int64(0)
	if isPlay {
		playInc = 1
		lastPlayed = now
	}
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO language_affinity (user_id, language, score, play_count, last_played_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, language) DO UPDATE SET
			score = MAX(-5.0, MIN(10.0, language_affinity.score + excluded.score)),
			play_count = language_affinity.play_count + excluded.play_count,
			last_played_at = CASE WHEN excluded.last_played_at > 0 THEN excluded.last_played_at ELSE language_affinity.last_played_at END,
			updated_at = excluded.updated_at`,
		uid, nl, delta, playInc, lastPlayed, now,
	)
	return err
}

// RecordAlbumSaved updates album_affinity and artist_affinity when an album is saved or removed.
func (r *Repository) RecordAlbumSaved(ctx context.Context, album catalog.Album, saved bool) error {
	if r == nil || r.db == nil || strings.TrimSpace(album.ID) == "" {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	delta := 0.80
	savedInt := 1
	if !saved {
		delta = -0.60
		savedInt = 0
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO album_affinity (user_id, album_id, album_title, artist_id, artist_name, score, play_count, saved, last_played_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, 0, ?)
		ON CONFLICT(user_id, album_id) DO UPDATE SET
			album_title = CASE WHEN excluded.album_title != '' THEN excluded.album_title ELSE album_affinity.album_title END,
			score = MAX(-5.0, MIN(10.0, album_affinity.score + ?)),
			saved = ?,
			updated_at = excluded.updated_at`,
		uid, album.ID, album.Title, album.ArtistID, album.ArtistName, delta, savedInt, now, delta, savedInt,
	); err != nil {
		return err
	}

	if album.ArtistID != "" || album.ArtistName != "" {
		key := NormalizeArtistKey(album.ArtistID, album.ArtistName)
		aDelta := delta * 0.5
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO artist_affinity (user_id, artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 0, 0, 0, ?)
			ON CONFLICT(user_id, artist_key) DO UPDATE SET
				score = MAX(-5.0, MIN(10.0, artist_affinity.score + ?)),
				updated_at = excluded.updated_at`,
			uid, key, album.ArtistID, album.ArtistName, aDelta, now, aDelta,
		); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at) VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET version = profile_state.version + 1, updated_at = excluded.updated_at`, uid, now); err != nil {
		return err
	}
	return tx.Commit()
}

// RecordArtistFollowed updates artist_affinity when an artist is followed or unfollowed.
func (r *Repository) RecordArtistFollowed(ctx context.Context, artist catalog.Artist, followed bool) error {
	if r == nil || r.db == nil || (strings.TrimSpace(artist.ID) == "" && strings.TrimSpace(artist.Name) == "") {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	delta := 1.0
	if !followed {
		delta = -0.8
	}
	key := NormalizeArtistKey(artist.ID, artist.Name)
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO artist_affinity (user_id, artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 0, 0, 0, ?)
		ON CONFLICT(user_id, artist_key) DO UPDATE SET
			artist_id = CASE WHEN artist_affinity.artist_id = '' THEN excluded.artist_id ELSE artist_affinity.artist_id END,
			artist_name = CASE WHEN artist_affinity.artist_name = '' THEN excluded.artist_name ELSE artist_affinity.artist_name END,
			score = MAX(-5.0, MIN(10.0, artist_affinity.score + ?)),
			updated_at = excluded.updated_at`,
		uid, key, artist.ID, artist.Name, delta, now, delta,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at) VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET version = profile_state.version + 1, updated_at = excluded.updated_at`, uid, now); err != nil {
		return err
	}
	return tx.Commit()
}

// RecordExplicitFeedback persists recommendation feedback (more_like_this, not_interested, hide)
// and updates corresponding affinity tables atomically.
func (r *Repository) RecordExplicitFeedback(
	ctx context.Context,
	req RecommendationFeedbackRequest,
) error {
	if r == nil || r.db == nil || strings.TrimSpace(req.EntityID) == "" {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	entityType := string(req.EntityType)
	if entityType == "" {
		entityType = string(FeedEntityTrack)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO recommendation_feedback (user_id, entity_id, entity_type, feedback_type, section_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		uid, req.EntityID, entityType, string(req.FeedbackType), req.SectionID, now,
	); err != nil {
		return err
	}

	if entityType == string(FeedEntityTrack) {
		switch req.FeedbackType {
		case FeedbackMoreLikeThis:
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO track_affinity (user_id, track_id, score, play_count, skip_count, disliked, hidden, last_played_at, updated_at)
				VALUES (?, ?, 1.0, 0, 0, 0, 0, 0, ?)
				ON CONFLICT(user_id, track_id) DO UPDATE SET
					score = MAX(-5.0, MIN(10.0, track_affinity.score + 1.0)),
					disliked = 0,
					hidden = 0,
					updated_at = excluded.updated_at`,
				uid, req.EntityID, now,
			); err != nil {
				return err
			}
			if req.Track != nil && (req.Track.ArtistID != "" || req.Track.ArtistName != "") {
				key := NormalizeArtistKey(req.Track.ArtistID, req.Track.ArtistName)
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO artist_affinity (user_id, artist_key, artist_id, artist_name, score, play_count, skip_count, last_played_at, updated_at)
					VALUES (?, ?, ?, ?, 0.60, 0, 0, 0, ?)
					ON CONFLICT(user_id, artist_key) DO UPDATE SET
						score = MAX(-5.0, MIN(10.0, artist_affinity.score + 0.60)),
						updated_at = excluded.updated_at`,
					uid, key, req.Track.ArtistID, req.Track.ArtistName, now,
				); err != nil {
					return err
				}
			}
		case FeedbackNotInterested, FeedbackHide, FeedbackDislike:
			disliked := 0
			hidden := 1
			if req.FeedbackType == FeedbackDislike || req.FeedbackType == FeedbackNotInterested {
				disliked = 1
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO track_affinity (user_id, track_id, score, play_count, skip_count, disliked, hidden, last_played_at, updated_at)
				VALUES (?, ?, -2.0, 0, 0, ?, ?, 0, ?)
				ON CONFLICT(user_id, track_id) DO UPDATE SET
					score = MAX(-5.0, MIN(10.0, track_affinity.score - 2.0)),
					disliked = MAX(track_affinity.disliked, excluded.disliked),
					hidden = MAX(track_affinity.hidden, excluded.hidden),
					updated_at = excluded.updated_at`,
				uid, req.EntityID, disliked, hidden, now,
			); err != nil {
				return err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM recommendation_cache WHERE user_id = ? AND entity_id = ?`, uid, req.EntityID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at) VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET version = profile_state.version + 1, updated_at = excluded.updated_at`, uid, now); err != nil {
		return err
	}
	return tx.Commit()
}

// LoadLanguageAffinities returns persisted language_affinity rows.
func (r *Repository) LoadLanguageAffinities(ctx context.Context) (map[string]LanguageAffinity, error) {
	out := make(map[string]LanguageAffinity)
	if r == nil || r.db == nil {
		return out, nil
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT language, score, play_count, last_played_at, updated_at
		FROM language_affinity
		WHERE user_id = ?`, uid)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var la LanguageAffinity
		if err := rows.Scan(&la.Language, &la.Score, &la.PlayCount, &la.LastPlayedAt, &la.UpdatedAt); err != nil {
			return out, err
		}
		out[la.Language] = la
	}
	return out, rows.Err()
}

// LoadAlbumAffinities returns persisted album_affinity rows.
func (r *Repository) LoadAlbumAffinities(ctx context.Context) (map[string]AlbumAffinity, error) {
	out := make(map[string]AlbumAffinity)
	if r == nil || r.db == nil {
		return out, nil
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT album_id, album_title, artist_id, artist_name, score, play_count, saved, last_played_at, updated_at
		FROM album_affinity
		WHERE user_id = ?`, uid)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var aa AlbumAffinity
		var saved int
		if err := rows.Scan(&aa.AlbumID, &aa.AlbumTitle, &aa.ArtistID, &aa.ArtistName, &aa.Score, &aa.PlayCount, &saved, &aa.LastPlayedAt, &aa.UpdatedAt); err != nil {
			return out, err
		}
		aa.Saved = saved == 1
		out[aa.AlbumID] = aa
	}
	return out, rows.Err()
}

// LoadNegativeFeedbackIDs returns entity IDs explicitly marked not_interested/dismissed/disliked.
func (r *Repository) LoadNegativeFeedbackIDs(ctx context.Context) (map[string]bool, error) {
	out := make(map[string]bool)
	if r == nil || r.db == nil {
		return out, nil
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT entity_id
		FROM recommendation_feedback
		WHERE user_id = ? AND feedback_type IN ('not_interested', 'hide', 'dislike')`, uid)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return out, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// LoadLocalCandidateTracks returns bounded, recently updated / liked / played tracks
// enriched with any locally stored genres and languages.
func (r *Repository) LoadLocalCandidateTracks(ctx context.Context, limit int) ([]TrackCandidate, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 200
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.title, t.artist_id, t.artist_name, t.album_id, t.album_title,
		       t.duration_ms, t.artwork_url, t.source_type, t.accent_color, t.bpm, t.musical_key,
		       CASE WHEN lt.track_id IS NOT NULL THEN 1 ELSE 0 END AS is_liked,
		       COALESCE((SELECT tg.genre FROM track_genres tg WHERE tg.track_id = t.id LIMIT 1), '') AS genre
		FROM tracks t
		LEFT JOIN liked_tracks lt ON lt.track_id = t.id AND lt.user_id = ?
		LEFT JOIN track_affinity ta ON ta.track_id = t.id AND ta.user_id = ?
		WHERE COALESCE(ta.disliked, 0) = 0 AND COALESCE(ta.hidden, 0) = 0
		ORDER BY is_liked DESC, COALESCE(ta.score, 0) DESC, t.updated_at DESC
		LIMIT ?`, uid, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TrackCandidate
	for rows.Next() {
		var t catalog.Track
		var isLiked int
		var genre string
		if err := rows.Scan(
			&t.ID, &t.Title, &t.ArtistID, &t.ArtistName, &t.AlbumID, &t.AlbumTitle,
			&t.DurationMs, &t.ArtworkURL, &t.SourceType, &t.AccentColor, &t.BPM, &t.MusicalKey,
			&isLiked, &genre,
		); err != nil {
			return nil, err
		}
		t.IsLiked = isLiked == 1
		src := SourceLibrary
		if t.IsLiked {
			src = SourceLikedSimilar
		}
		out = append(out, TrackCandidate{
			Track:  t,
			Source: src,
			Genre:  genre,
		})
	}
	return out, rows.Err()
}

// LoadLocalCandidateAlbums returns bounded locally cached / saved albums.
func (r *Repository) LoadLocalCandidateAlbums(ctx context.Context, limit int) ([]catalog.Album, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 30
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.title, a.artist_id, a.artist_name, a.release_year, a.artwork_url, a.accent_color
		FROM albums a
		LEFT JOIN album_affinity aa ON aa.album_id = a.id AND aa.user_id = ?
		ORDER BY COALESCE(aa.score, 0) DESC, a.updated_at DESC
		LIMIT ?`, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []catalog.Album
	for rows.Next() {
		var a catalog.Album
		if err := rows.Scan(&a.ID, &a.Title, &a.ArtistID, &a.ArtistName, &a.ReleaseYear, &a.ArtworkURL, &a.AccentColor); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// LoadLocalCandidateArtists returns bounded locally cached / followed artists.
func (r *Repository) LoadLocalCandidateArtists(ctx context.Context, limit int) ([]catalog.Artist, error) {
	if r == nil || r.db == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = 24
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT ar.id, ar.name, ar.image_url, ar.subscribers, ar.description
		FROM artists ar
		LEFT JOIN artist_affinity aa ON aa.artist_id = ar.id AND aa.user_id = ?
		ORDER BY COALESCE(aa.score, 0) DESC, ar.updated_at DESC
		LIMIT ?`, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []catalog.Artist
	for rows.Next() {
		var a catalog.Artist
		if err := rows.Scan(&a.ID, &a.Name, &a.ImageURL, &a.Subscribers, &a.Description); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type cachedSectionMeta struct {
	ID       string         `json:"id"`
	Title    string         `json:"title"`
	Subtitle string         `json:"subtitle"`
	Type     FeedEntityType `json:"type"`
	Items    []FeedItem     `json:"items"`
}

// SaveCachedHomeFeed persists the composed Home feed into recommendation_cache inside a transaction.
func (r *Repository) SaveCachedHomeFeed(ctx context.Context, feed PersonalizedHomeFeed) error {
	if r == nil || r.db == nil {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	uid := r.activeUserID()
	if _, err := tx.ExecContext(ctx, `DELETE FROM recommendation_cache WHERE user_id = ?`, uid); err != nil {
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO recommendation_cache (
			user_id, section_id, entity_id, entity_type, score, reason, payload_json, profile_version, generated_at, expires_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, sec := range feed.Sections {
		meta := cachedSectionMeta{
			ID:       sec.ID,
			Title:    sec.Title,
			Subtitle: sec.Subtitle,
			Type:     sec.Type,
			Items:    sec.Items,
		}
		payload, err := json.Marshal(meta)
		if err != nil {
			continue
		}
		if _, err := stmt.ExecContext(ctx,
			uid, sec.ID, "__section__", string(sec.Type), 1.0, "", string(payload),
			feed.ProfileVersion, sec.GeneratedAt, sec.ExpiresAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// LoadCachedHomeFeed reads cached sections from recommendation_cache and reports whether they are stale.
func (r *Repository) LoadCachedHomeFeed(ctx context.Context, currentProfileVersion int64, now time.Time) (PersonalizedHomeFeed, bool, error) {
	if r == nil || r.db == nil {
		return PersonalizedHomeFeed{}, false, nil
	}
	uid := r.activeUserID()
	rows, err := r.db.QueryContext(ctx, `
		SELECT section_id, payload_json, profile_version, generated_at, expires_at
		FROM recommendation_cache
		WHERE user_id = ? AND entity_id = '__section__'
		ORDER BY rowid ASC`, uid)
	if err != nil {
		return PersonalizedHomeFeed{}, false, err
	}
	defer rows.Close()

	nowUnix := now.Unix()
	var sections []FeedSection
	var genAt, profVer int64
	stale := false

	for rows.Next() {
		var secID, payload string
		var pv, ga, exp int64
		if err := rows.Scan(&secID, &payload, &pv, &ga, &exp); err != nil {
			return PersonalizedHomeFeed{}, false, err
		}
		var meta cachedSectionMeta
		if err := json.Unmarshal([]byte(payload), &meta); err != nil {
			continue
		}
		if len(meta.Items) == 0 {
			continue
		}
		if pv != currentProfileVersion || exp <= nowUnix {
			stale = true
		}
		if ga > genAt {
			genAt = ga
		}
		profVer = pv
		sections = append(sections, FeedSection{
			ID:          meta.ID,
			Title:       meta.Title,
			Subtitle:    meta.Subtitle,
			Type:        meta.Type,
			Items:       meta.Items,
			GeneratedAt: ga,
			ExpiresAt:   exp,
		})
	}
	if err := rows.Err(); err != nil {
		return PersonalizedHomeFeed{}, false, err
	}
	if len(sections) == 0 {
		return PersonalizedHomeFeed{}, false, nil
	}
	return PersonalizedHomeFeed{
		GeneratedAt:    genAt,
		ProfileVersion: profVer,
		FromCache:      true,
		Stale:          stale,
		Sections:       sections,
	}, true, nil
}

// ClearListeningHistory removes listening history and listening_events while preserving
// user library collections (liked_tracks, playlists, saved_albums, saved_artists) and audio cache.
func (r *Repository) ClearListeningHistory(ctx context.Context) error {
	if r == nil || r.db == nil {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range []string{
		`DELETE FROM listening_history WHERE user_id = ?`,
		`DELETE FROM listening_events WHERE user_id = ?`,
		`DELETE FROM search_history WHERE user_id = ?`,
		`DELETE FROM recommendation_cache WHERE user_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, uid); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at) VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET version = profile_state.version + 1, updated_at = excluded.updated_at`, uid, now); err != nil {
		return err
	}
	return tx.Commit()
}

// ResetTasteProfile clears calculated affinity tables, recommendation feedback, and recommendation cache
// while preserving liked_tracks, playlists, saved_albums, saved_artists, and audio cache.
func (r *Repository) ResetTasteProfile(ctx context.Context) error {
	if r == nil || r.db == nil {
		return nil
	}
	uid := r.activeUserID()
	now := time.Now().Unix()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, stmt := range []string{
		`DELETE FROM track_affinity WHERE user_id = ?`,
		`DELETE FROM artist_affinity WHERE user_id = ?`,
		`DELETE FROM genre_affinity WHERE user_id = ?`,
		`DELETE FROM language_affinity WHERE user_id = ?`,
		`DELETE FROM album_affinity WHERE user_id = ?`,
		`DELETE FROM recommendation_feedback WHERE user_id = ?`,
		`DELETE FROM recommendation_history WHERE user_id = ?`,
		`DELETE FROM recommendation_cache WHERE user_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, uid); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO profile_state (user_id, version, updated_at) VALUES (?, 2, ?)
		ON CONFLICT(user_id) DO UPDATE SET version = profile_state.version + 1, updated_at = excluded.updated_at`, uid, now); err != nil {
		return err
	}
	return tx.Commit()
}

// ClearRecommendationCache invalidates cached feed sections so the next refresh recomposes them.
func (r *Repository) ClearRecommendationCache(ctx context.Context) error {
	if r == nil || r.db == nil {
		return nil
	}
	uid := r.activeUserID()
	_, err := r.db.ExecContext(ctx, `DELETE FROM recommendation_cache WHERE user_id = ?`, uid)
	return err
}

// CountListeningEvents returns the count of recorded listening_events.
func (r *Repository) CountListeningEvents(ctx context.Context) int {
	if r == nil || r.db == nil {
		return 0
	}
	uid := r.activeUserID()
	var c int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM listening_events WHERE user_id = ?`, uid).Scan(&c)
	return c
}
