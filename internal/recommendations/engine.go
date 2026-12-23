package recommendations

import (
	"context"
	"time"

	"overtune/internal/catalog"
)

// Engine coordinates context loading, candidate discovery, filtering, ranking,
// and diversity-aware selection.
type Engine struct {
	cfg       Config
	repo      *Repository
	generator *CandidateGenerator
	feedback  *FeedbackProcessor
	cache     *Cache
}

// NewEngine creates a recommendation Engine.
func NewEngine(cfg Config, repo *Repository, provider DiscoveryProvider) *Engine {
	return &Engine{
		cfg:       cfg,
		repo:      repo,
		generator: NewCandidateGenerator(provider, cfg),
		feedback:  NewFeedbackProcessor(repo, cfg.AffinityHalfLifeDays),
		cache:     NewCache(cfg.CacheTTL, 32),
	}
}

// Feedback returns the behavioral feedback processor.
func (e *Engine) Feedback() *FeedbackProcessor {
	return e.feedback
}

// BuildContext constructs a Context from authoritative playback inputs and SQLite profile.
func (e *Engine) BuildContext(
	ctx context.Context,
	current *catalog.Track,
	queue []catalog.Track,
	queueIndex int,
	positionMs int64,
	sessionID string,
) Context {
	recCtx := Context{
		CurrentTrack:       current,
		PlaybackPositionMs: positionMs,
		SessionID:          sessionID,
		Queue:              queue,
		QueueIndex:         queueIndex,
		RecentTrackIDs:     make(map[string]int64),
		RecentArtistKeys:   make(map[string]int),
		PreviouslyRecIDs:   make(map[string]int64),
		LikedTrackIDs:      make(map[string]bool),
		DislikedTrackIDs:   make(map[string]bool),
		HiddenTrackIDs:     make(map[string]bool),
		TrackAffinities:    make(map[string]TrackAffinity),
		ArtistAffinities:   make(map[string]ArtistAffinity),
		GenreAffinities:    make(map[string]GenreAffinity),
		Now:                time.Now(),
	}

	if e.repo != nil {
		tAff, aAff, gAff, recent, prevRecs, liked, lib, err := e.repo.LoadProfile(ctx, e.cfg.RecentHistoryWindow)
		if err == nil {
			recCtx.TrackAffinities = tAff
			recCtx.ArtistAffinities = aAff
			recCtx.GenreAffinities = gAff
			recCtx.RecentTrackIDs = recent
			recCtx.PreviouslyRecIDs = prevRecs
			recCtx.LikedTrackIDs = liked
			recCtx.LibraryTracks = lib
		}
	}
	return recCtx
}

// Recommend discovers, filters, ranks, and selects a diverse batch of next tracks.
func (e *Engine) Recommend(ctx context.Context, recCtx Context) []ScoredRecommendation {
	seedID := ""
	if recCtx.CurrentTrack != nil {
		seedID = recCtx.CurrentTrack.ID
	}

	var candidates []TrackCandidate
	if cached, ok := e.cache.Get(seedID); ok && len(cached) > 0 {
		for _, item := range cached {
			candidates = append(candidates, TrackCandidate{
				Track:      item.Track,
				Source:     item.Source,
				ReasonHint: item.Reason,
			})
		}
	} else {
		discCtx, cancel := context.WithTimeout(ctx, e.cfg.DiscoveryTimeout)
		defer cancel()
		candidates = e.generator.Generate(discCtx, recCtx)
	}

	filtered := FilterCandidates(candidates, recCtx)
	if len(filtered) == 0 {
		return nil
	}

	ranked := RankCandidates(filtered, recCtx, e.cfg)
	if seedID != "" && len(ranked) > 0 {
		e.cache.Set(seedID, ranked)
	}

	selected := SelectDiverseMMR(ranked, recCtx, e.cfg)
	if e.repo != nil && len(selected) > 0 {
		_ = e.repo.RecordRecommendations(ctx, recCtx.SessionID, selected)
	}
	return selected
}

// InvalidateCache clears cached recommendation batches (e.g. after explicit dislike).
func (e *Engine) InvalidateCache() {
	if e.cache != nil {
		e.cache.InvalidateAll()
	}
}
