package recommendations

import (
	"context"
	"strings"
	"sync"

	"overtune/internal/catalog"
)

// DiscoveryProvider abstracts catalog/provider operations used for candidate discovery.
// Implementations may support a subset of capabilities; missing capabilities degrade gracefully.
type DiscoveryProvider interface {
	Search(ctx context.Context, query string) (catalog.SearchResults, error)
	GetExplore(ctx context.Context) (catalog.ExploreFeed, error)
	GetArtist(ctx context.Context, id string) (catalog.Artist, error)
}

// RadioCapableProvider is an optional capability for providers that can return
// track-seeded radio / up-next recommendations (e.g. YouTube Music InnerTube).
type RadioCapableProvider interface {
	GetRadio(ctx context.Context, trackID string) ([]catalog.Track, error)
}

// CandidateGenerator orchestrates bounded-concurrency multi-source candidate discovery.
type CandidateGenerator struct {
	provider DiscoveryProvider
	cfg      Config
}

// NewCandidateGenerator creates a CandidateGenerator using the given provider and config.
func NewCandidateGenerator(provider DiscoveryProvider, cfg Config) *CandidateGenerator {
	return &CandidateGenerator{
		provider: provider,
		cfg:      cfg,
	}
}

// Generate discovers and deduplicates candidate tracks from all available strategies.
func (g *CandidateGenerator) Generate(ctx context.Context, recCtx Context) []TrackCandidate {
	type task struct {
		source CandidateSource
		fn     func(context.Context) []TrackCandidate
	}

	var tasks []task
	seed := recCtx.CurrentTrack

	// 1. Seeded library & liked-song candidates (instant, offline-capable).
	tasks = append(tasks, task{
		source: SourceLibrary,
		fn: func(_ context.Context) []TrackCandidate {
			return g.fromLibrary(recCtx)
		},
	})

	if g.provider != nil && seed != nil {
		// 2. Provider track radio (primary similar-track discovery).
		if radioProv, ok := g.provider.(RadioCapableProvider); ok && seed.ID != "" && seed.SourceType == "youtube" {
			tasks = append(tasks, task{
				source: SourceRelatedTrack,
				fn: func(c context.Context) []TrackCandidate {
					tracks, err := radioProv.GetRadio(c, seed.ID)
					if err != nil {
						return nil
					}
					return wrapCandidates(tracks, SourceRelatedTrack, "Similar to "+seed.Title, g.cfg.MaxCandidatesPerSource)
				},
			})
		}

		// 3. Same-artist top tracks.
		if seed.ArtistID != "" {
			tasks = append(tasks, task{
				source: SourceSameArtist,
				fn: func(c context.Context) []TrackCandidate {
					artist, err := g.provider.GetArtist(c, seed.ArtistID)
					if err != nil {
						return nil
					}
					return wrapCandidates(artist.TopTracks, SourceSameArtist, "More from "+artist.Name, g.cfg.MaxCandidatesPerSource)
				},
			})
		}
	}

	maxConc := g.cfg.MaxConcurrentSources
	if maxConc <= 0 {
		maxConc = 4
	}
	sem := make(chan struct{}, maxConc)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var raw []TrackCandidate

	for _, t := range tasks {
		t := t
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()

			items := t.fn(ctx)
			if len(items) == 0 {
				return
			}
			mu.Lock()
			raw = append(raw, items...)
			mu.Unlock()
		}()
	}
	wg.Wait()

	deduped := deduplicateCandidates(raw)
	minTarget := g.cfg.BatchSize * 2
	if minTarget < 6 {
		minTarget = 6
	}

	// Only fall back to Search / Explore charts if primary sources (Radio, Artist, Library)
	// did not yield enough candidates.
	if g.provider != nil && len(deduped) < minTarget && ctx.Err() == nil {
		if seed != nil && seed.ArtistName != "" {
			q := seed.ArtistName
			if recCtx.CurrentGenre != "" {
				q = seed.ArtistName + " " + recCtx.CurrentGenre
			}
			if res, err := g.provider.Search(ctx, q); err == nil {
				deduped = append(deduped, wrapCandidates(res.Tracks, SourceRelatedArtist, "Inspired by "+seed.ArtistName, g.cfg.MaxCandidatesPerSource)...)
			}
		}
		if len(deduped) < minTarget {
			if feed, err := g.provider.GetExplore(ctx); err == nil {
				deduped = append(deduped, wrapCandidates(feed.TopTracks, SourceExploreCharts, "Popular & trending", g.cfg.MaxCandidatesPerSource)...)
			}
		}
		deduped = deduplicateCandidates(deduped)
	}

	return deduped
}

func (g *CandidateGenerator) fromLibrary(recCtx Context) []TrackCandidate {
	if len(recCtx.LibraryTracks) == 0 {
		return nil
	}
	out := make([]TrackCandidate, 0, minInt(len(recCtx.LibraryTracks), g.cfg.MaxCandidatesPerSource))
	for _, t := range recCtx.LibraryTracks {
		src := SourceLibrary
		hint := "From your library"
		if t.IsLiked || recCtx.LikedTrackIDs[t.ID] {
			src = SourceLikedSimilar
			hint = "From your liked songs"
		}
		out = append(out, TrackCandidate{
			Track:      t,
			Source:     src,
			ReasonHint: hint,
		})
		if len(out) >= g.cfg.MaxCandidatesPerSource*2 {
			break
		}
	}
	return out
}

func wrapCandidates(tracks []catalog.Track, source CandidateSource, hint string, limit int) []TrackCandidate {
	if limit <= 0 {
		limit = len(tracks)
	}
	out := make([]TrackCandidate, 0, minInt(len(tracks), limit))
	for _, t := range tracks {
		if t.ID == "" || strings.TrimSpace(t.Title) == "" {
			continue
		}
		out = append(out, TrackCandidate{
			Track:      t,
			Source:     source,
			ReasonHint: hint,
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func deduplicateCandidates(candidates []TrackCandidate) []TrackCandidate {
	seenID := make(map[string]bool, len(candidates))
	seenNorm := make(map[string]bool, len(candidates))
	out := make([]TrackCandidate, 0, len(candidates))
	for _, c := range candidates {
		if c.Track.ID == "" || strings.TrimSpace(c.Track.Title) == "" {
			continue
		}
		if seenID[c.Track.ID] {
			continue
		}
		normKey := strings.ToLower(strings.TrimSpace(c.Track.Title)) + "|" + strings.ToLower(strings.TrimSpace(c.Track.ArtistName))
		if normKey != "|" && seenNorm[normKey] {
			continue
		}
		seenID[c.Track.ID] = true
		seenNorm[normKey] = true
		out = append(out, c)
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
