package discovery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"overtune/internal/catalog"
)

// DiscoveryOption represents a single selectable filter option (language, mood, or genre).
type DiscoveryOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// DiscoveryTaxonomy describes all available global discovery dimensions.
type DiscoveryTaxonomy struct {
	Languages []DiscoveryOption `json:"languages"`
	Moods     []DiscoveryOption `json:"moods"`
	Genres    []DiscoveryOption `json:"genres"`
}

// DiscoveryCollection represents a normalized playlist collection enriched with
// discovery dimensions.
type DiscoveryCollection struct {
	ID         string           `json:"id"`
	Title      string           `json:"title"`
	Subtitle   string           `json:"subtitle"`
	ArtworkURL string           `json:"artworkUrl"`
	Languages  []string         `json:"languages,omitempty"`
	Moods      []string         `json:"moods,omitempty"`
	Genres     []string         `json:"genres,omitempty"`
	IsFallback bool             `json:"isFallback,omitempty"`
	Playlist   catalog.Playlist `json:"playlist"`
}

// DiscoveryResponse is returned to the UI for a language/mood/genre query.
type DiscoveryResponse struct {
	Language    string                `json:"language"`
	Mood        string                `json:"mood"`
	Genre       string                `json:"genre"`
	Collections []DiscoveryCollection `json:"collections"`
	Partial     bool                  `json:"partial"`
	UsedFallback bool                 `json:"usedFallback"`
}

// PlaylistSource abstracts provider discovery calls so Go orchestration stays
// decoupled from InnerTube details.
type PlaylistSource interface {
	SearchPlaylists(ctx context.Context, query string) ([]catalog.Playlist, error)
	GetHome(ctx context.Context) (catalog.HomeFeed, error)
}

type cacheEntry struct {
	resp      DiscoveryResponse
	expiresAt time.Time
}

// Service orchestrates global mood, language, and cultural music discovery.
type Service struct {
	source PlaylistSource
	ttl    time.Duration

	mu    sync.RWMutex
	cache map[string]cacheEntry
}

// NewService creates a discovery Service with a 15-minute response cache.
func NewService(source PlaylistSource) *Service {
	return &Service{
		source: source,
		ttl:    15 * time.Minute,
		cache:  make(map[string]cacheEntry),
	}
}

// Taxonomy returns the extensible discovery dimensions.
func (s *Service) Taxonomy() DiscoveryTaxonomy {
	return DiscoveryTaxonomy{
		Languages: []DiscoveryOption{
			{ID: "all", Label: "All Languages"},
			{ID: "english", Label: "English"},
			{ID: "hindi", Label: "Hindi"},
			{ID: "spanish", Label: "Spanish"},
			{ID: "korean", Label: "Korean"},
			{ID: "japanese", Label: "Japanese"},
			{ID: "punjabi", Label: "Punjabi"},
			{ID: "tamil", Label: "Tamil"},
			{ID: "telugu", Label: "Telugu"},
			{ID: "french", Label: "French"},
			{ID: "portuguese", Label: "Portuguese"},
			{ID: "arabic", Label: "Arabic"},
		},
		Moods: []DiscoveryOption{
			{ID: "all", Label: "All Moods"},
			{ID: "romantic", Label: "Romantic"},
			{ID: "melancholic", Label: "Melancholic"},
			{ID: "heartbreak", Label: "Heartbreak"},
			{ID: "happy", Label: "Happy"},
			{ID: "euphoric", Label: "Euphoric"},
			{ID: "energetic", Label: "Energetic"},
			{ID: "chill", Label: "Chill"},
			{ID: "relaxed", Label: "Relaxed"},
			{ID: "dreamy", Label: "Dreamy"},
			{ID: "nostalgic", Label: "Nostalgic"},
			{ID: "focus", Label: "Focus"},
			{ID: "motivation", Label: "Motivation"},
			{ID: "late-night", Label: "Late Night"},
			{ID: "party", Label: "Party"},
			{ID: "workout", Label: "Workout"},
			{ID: "cinematic", Label: "Cinematic"},
			{ID: "peaceful", Label: "Peaceful"},
			{ID: "dark", Label: "Dark"},
			{ID: "acoustic", Label: "Acoustic"},
			{ID: "feel-good", Label: "Feel Good"},
		},
		Genres: []DiscoveryOption{
			{ID: "all", Label: "All Genres"},
			{ID: "pop", Label: "Pop"},
			{ID: "k-pop", Label: "K-Pop"},
			{ID: "j-pop", Label: "J-Pop"},
			{ID: "latin-pop", Label: "Latin Pop"},
			{ID: "reggaeton", Label: "Reggaeton"},
			{ID: "rnb", Label: "R&B"},
			{ID: "hip-hop", Label: "Hip-Hop"},
			{ID: "indie", Label: "Indie"},
			{ID: "rock", Label: "Rock"},
			{ID: "electronic", Label: "Electronic"},
			{ID: "afrobeat", Label: "Afrobeat"},
			{ID: "bollywood", Label: "Bollywood"},
			{ID: "punjabi-pop", Label: "Punjabi Pop"},
			{ID: "indian-classical", Label: "Indian Classical"},
			{ID: "regional-indian", Label: "Regional Indian"},
			{ID: "soundtracks", Label: "Soundtracks"},
			{ID: "jazz", Label: "Jazz"},
			{ID: "alternative", Label: "Alternative"},
			{ID: "acoustic", Label: "Acoustic"},
		},
	}
}

// Discover fetches, merges, deduplicates, and caches playlists matching the
// requested language, mood, and genre filters.
func (s *Service) Discover(ctx context.Context, language, mood, genre string) (DiscoveryResponse, error) {
	if s.source == nil {
		return DiscoveryResponse{}, errors.New("streaming adapter unavailable")
	}
	lang := normalizeFilter(language)
	m := normalizeFilter(mood)
	g := normalizeFilter(genre)

	cacheKey := fmt.Sprintf("%s|%s|%s", lang, m, g)
	s.mu.RLock()
	if ent, ok := s.cache[cacheKey]; ok && time.Now().Before(ent.expiresAt) {
		s.mu.RUnlock()
		return ent.resp, nil
	}
	s.mu.RUnlock()

	tax := s.Taxonomy()
	langLabel := labelFor(tax.Languages, lang)
	moodLabel := labelFor(tax.Moods, m)
	genreLabel := labelFor(tax.Genres, g)

	type querySpec struct {
		query      string
		languages  []string
		moods      []string
		genres     []string
		isFallback bool
	}

	var specs []querySpec
	if lang == "all" && m == "all" && g == "all" {
		// Global mix across diverse languages and moods concurrently.
		specs = []querySpec{
			{query: "English Chill Hits", languages: []string{"English"}, moods: []string{"Chill"}},
			{query: "Hindi Romantic Hits", languages: []string{"Hindi"}, moods: []string{"Romantic"}},
			{query: "Spanish Latin Pop Hits", languages: []string{"Spanish"}, genres: []string{"Latin Pop"}},
			{query: "Korean K-Pop Chill", languages: []string{"Korean"}, moods: []string{"Chill"}, genres: []string{"K-Pop"}},
			{query: "Japanese City Pop Focus", languages: []string{"Japanese"}, moods: []string{"Focus"}, genres: []string{"J-Pop"}},
			{query: "Punjabi Party Hits", languages: []string{"Punjabi"}, moods: []string{"Party"}, genres: []string{"Punjabi Pop"}},
		}
	} else {
		var parts []string
		var langs, moods, genres []string
		if langLabel != "" {
			parts = append(parts, langLabel)
			langs = []string{langLabel}
		}
		if moodLabel != "" {
			parts = append(parts, moodLabel)
			moods = []string{moodLabel}
		}
		if genreLabel != "" {
			parts = append(parts, genreLabel)
			genres = []string{genreLabel}
		}
		specs = append(specs, querySpec{
			query:     strings.Join(parts, " ") + " playlist",
			languages: langs,
			moods:     moods,
			genres:    genres,
		})
	}

	type fetchOut struct {
		playlists  []catalog.Playlist
		spec       querySpec
		err        error
	}

	results := make([]fetchOut, len(specs))
	var wg sync.WaitGroup
	for i, sp := range specs {
		wg.Add(1)
		go func(idx int, spec querySpec) {
			defer wg.Done()
			qCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			pls, err := s.source.SearchPlaylists(qCtx, spec.query)
			results[idx] = fetchOut{playlists: pls, spec: spec, err: err}
		}(i, sp)
	}
	wg.Wait()

	seen := make(map[string]bool)
	collections := make([]DiscoveryCollection, 0, 16)
	var errCount int
	for _, r := range results {
		if r.err != nil {
			errCount++
			continue
		}
		for _, pl := range r.playlists {
			if pl.ID == "" || seen[pl.ID] {
				continue
			}
			seen[pl.ID] = true
			collections = append(collections, DiscoveryCollection{
				ID:         pl.ID,
				Title:      pl.Title,
				Subtitle:   pl.Description,
				ArtworkURL: pl.ArtworkURL,
				Languages:  r.spec.languages,
				Moods:      r.spec.moods,
				Genres:     r.spec.genres,
				IsFallback: r.spec.isFallback,
				Playlist:   pl,
			})
		}
	}

	// Also merge Home curated mood playlists when viewing global all/all/all.
	if lang == "all" && m == "all" && g == "all" {
		if home, err := s.source.GetHome(ctx); err == nil {
			for _, pl := range home.MoodPlaylists {
				if pl.ID == "" || seen[pl.ID] {
					continue
				}
				seen[pl.ID] = true
				collections = append(collections, DiscoveryCollection{
					ID:         pl.ID,
					Title:      pl.Title,
					Subtitle:   pl.Description,
					ArtworkURL: pl.ArtworkURL,
					Playlist:   pl,
				})
			}
		}
	}

	usedFallback := false
	// If a multi-filter combination returned very few playlists, broaden safely.
	activeCount := boolInt(lang != "all") + boolInt(m != "all") + boolInt(g != "all")
	if len(collections) < 3 && activeCount >= 2 {
		fallbackQuery := ""
		if langLabel != "" && moodLabel != "" {
			fallbackQuery = langLabel + " music playlist"
		} else if moodLabel != "" {
			fallbackQuery = moodLabel + " music playlist"
		} else if genreLabel != "" {
			fallbackQuery = genreLabel + " music playlist"
		}
		if fallbackQuery != "" {
			if pls, err := s.source.SearchPlaylists(ctx, fallbackQuery); err == nil && len(pls) > 0 {
				usedFallback = true
				for _, pl := range pls {
					if pl.ID == "" || seen[pl.ID] {
						continue
					}
					seen[pl.ID] = true
					collections = append(collections, DiscoveryCollection{
						ID:         pl.ID,
						Title:      pl.Title,
						Subtitle:   pl.Description,
						ArtworkURL: pl.ArtworkURL,
						IsFallback: true,
						Playlist:   pl,
					})
				}
			}
		}
	}

	if errCount == len(specs) && len(collections) == 0 {
		return DiscoveryResponse{}, results[0].err
	}

	if len(collections) > 16 {
		collections = collections[:16]
	}

	resp := DiscoveryResponse{
		Language:     lang,
		Mood:         m,
		Genre:        g,
		Collections:  collections,
		Partial:      errCount > 0 && len(collections) > 0,
		UsedFallback: usedFallback,
	}

	if len(collections) > 0 && !resp.Partial {
		s.mu.Lock()
		s.cache[cacheKey] = cacheEntry{
			resp:      resp,
			expiresAt: time.Now().Add(s.ttl),
		}
		s.mu.Unlock()
	}

	return resp, nil
}

func normalizeFilter(v string) string {
	s := strings.TrimSpace(strings.ToLower(v))
	if s == "" {
		return "all"
	}
	return s
}

func labelFor(options []DiscoveryOption, id string) string {
	if id == "" || id == "all" {
		return ""
	}
	for _, opt := range options {
		if opt.ID == id {
			return opt.Label
		}
	}
	return id
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
