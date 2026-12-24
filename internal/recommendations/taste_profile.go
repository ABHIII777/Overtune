package recommendations

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"
)

const defaultTasteHalfLifeDays = 14.0

// ComputeTasteProfile aggregates local listening, search, and explicit feedback
// into a normalized, time-decayed TasteProfile.
func ComputeTasteProfile(ctx context.Context, repo *Repository, now time.Time) (TasteProfile, error) {
	if now.IsZero() {
		now = time.Now()
	}
	profile := TasteProfile{
		Version:    1,
		ComputedAt: now.Unix(),
	}
	if repo == nil {
		profile.IsColdStart = true
		return profile, nil
	}

	profile.Version = repo.GetProfileVersion(ctx)
	profile.TotalEvents = repo.CountListeningEvents(ctx)

	tAff, aAff, gAff, _, _, liked, _, err := repo.LoadProfile(ctx, 50)
	if err != nil {
		return profile, err
	}
	lAff, _ := repo.LoadLanguageAffinities(ctx)
	alAff, _ := repo.LoadAlbumAffinities(ctx)
	searches, _ := repo.ListRecentSearches(ctx, 30)

	profile.LikedCount = len(liked)
	profile.SearchCount = len(searches)
	profile.IsColdStart = profile.TotalEvents < 2 && profile.LikedCount == 0 && profile.SearchCount == 0 && len(aAff) == 0 && len(alAff) == 0

	// Normalize genres with exponential decay + log damping to avoid echo chambers.
	var genres []TasteDimensionScore
	var discoveryGenres []TasteDimensionScore
	for g, ga := range gAff {
		decayed := DecayScore(ga.Score, ga.UpdatedAt, now, defaultTasteHalfLifeDays)
		if decayed <= 0 {
			continue
		}
		norm := clamp01(math.Log1p(decayed) / math.Log1p(6.0))
		item := TasteDimensionScore{
			Key:        g,
			Label:      titleCaseWord(g),
			Score:      norm,
			PlayCount:  ga.PlayCount,
			LastSeenAt: ga.LastPlayedAt,
		}
		genres = append(genres, item)
		if ga.PlayCount <= 3 {
			discoveryGenres = append(discoveryGenres, item)
		}
	}
	sortDimensionScores(genres)
	sortDimensionScores(discoveryGenres)
	profile.TopGenres = capDimensions(genres, 10)
	profile.DiscoveryGenres = capDimensions(discoveryGenres, 6)

	// Normalize artists with log damping.
	var artists []TasteDimensionScore
	for key, aa := range aAff {
		decayed := DecayScore(aa.Score, aa.UpdatedAt, now, defaultTasteHalfLifeDays)
		if decayed <= 0 {
			continue
		}
		label := aa.ArtistName
		if label == "" {
			label = aa.ArtistID
		}
		if label == "" {
			label = strings.TrimPrefix(strings.TrimPrefix(key, "id:"), "name:")
		}
		artists = append(artists, TasteDimensionScore{
			Key:        key,
			Label:      label,
			Score:      clamp01(math.Log1p(decayed) / math.Log1p(8.0)),
			PlayCount:  aa.PlayCount,
			LastSeenAt: aa.LastPlayedAt,
		})
	}
	sortDimensionScores(artists)
	profile.TopArtists = capDimensions(artists, 12)

	// Normalize languages.
	var langs []TasteDimensionScore
	for lang, la := range lAff {
		decayed := DecayScore(la.Score, la.UpdatedAt, now, defaultTasteHalfLifeDays)
		if decayed <= 0 {
			continue
		}
		langs = append(langs, TasteDimensionScore{
			Key:        lang,
			Label:      titleCaseWord(lang),
			Score:      clamp01(math.Log1p(decayed) / math.Log1p(6.0)),
			PlayCount:  la.PlayCount,
			LastSeenAt: la.LastPlayedAt,
		})
	}
	sortDimensionScores(langs)
	profile.TopLanguages = capDimensions(langs, 8)

	// Normalize albums.
	var albums []TasteDimensionScore
	for id, aa := range alAff {
		decayed := DecayScore(aa.Score, aa.UpdatedAt, now, defaultTasteHalfLifeDays)
		if decayed <= 0 && !aa.Saved {
			continue
		}
		score := decayed
		if aa.Saved {
			score += 0.6
		}
		label := aa.AlbumTitle
		if label == "" {
			label = id
		}
		albums = append(albums, TasteDimensionScore{
			Key:        id,
			Label:      label,
			Score:      clamp01(math.Log1p(math.Max(0, score)) / math.Log1p(6.0)),
			PlayCount:  aa.PlayCount,
			LastSeenAt: aa.LastPlayedAt,
		})
	}
	sortDimensionScores(albums)
	profile.TopAlbums = capDimensions(albums, 10)

	// If no artist affinities exist yet but tracks are liked/played in tAff, preserve non-cold-start flag cleanly.
	_ = tAff
	return profile, nil
}

func sortDimensionScores(items []TasteDimensionScore) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		return items[i].Key < items[j].Key
	})
}

func capDimensions(items []TasteDimensionScore, limit int) []TasteDimensionScore {
	if len(items) <= limit {
		return items
	}
	return items[:limit]
}

func titleCaseWord(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	parts := strings.Fields(s)
	for i, p := range parts {
		if len(p) == 1 {
			parts[i] = strings.ToUpper(p)
		} else {
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		}
	}
	return strings.Join(parts, " ")
}
