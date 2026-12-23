package recommendations

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"overtune/internal/catalog"
	"overtune/internal/storage"
)

type stubProvider struct {
	radioTracks   []catalog.Track
	artistTracks  []catalog.Track
	searchTracks  []catalog.Track
	exploreTracks []catalog.Track
	failAll       bool
}

func (s *stubProvider) Search(_ context.Context, _ string) (catalog.SearchResults, error) {
	if s.failAll {
		return catalog.SearchResults{}, errors.New("search offline")
	}
	return catalog.SearchResults{Tracks: s.searchTracks}, nil
}

func (s *stubProvider) GetExplore(_ context.Context) (catalog.ExploreFeed, error) {
	if s.failAll {
		return catalog.ExploreFeed{}, errors.New("explore offline")
	}
	return catalog.ExploreFeed{TopTracks: s.exploreTracks}, nil
}

func (s *stubProvider) GetArtist(_ context.Context, id string) (catalog.Artist, error) {
	if s.failAll {
		return catalog.Artist{}, errors.New("artist offline")
	}
	return catalog.Artist{ID: id, Name: "Seed Artist", TopTracks: s.artistTracks}, nil
}

func (s *stubProvider) GetRadio(_ context.Context, _ string) ([]catalog.Track, error) {
	if s.failAll {
		return nil, errors.New("radio offline")
	}
	return s.radioTracks, nil
}

func TestFilteringExcludesCurrentQueueDislikedAndDuplicates(t *testing.T) {
	cur := catalog.Track{ID: "t-cur", Title: "Current Song", ArtistID: "a-1", ArtistName: "Artist One"}
	inQueue := catalog.Track{ID: "t-q", Title: "Queued Song", ArtistID: "a-2", ArtistName: "Artist Two"}
	disliked := catalog.Track{ID: "t-dis", Title: "Disliked Song", ArtistID: "a-3", ArtistName: "Artist Three"}
	good := catalog.Track{ID: "t-good", Title: "Good Match", ArtistID: "a-4", ArtistName: "Artist Four"}
	dupNorm := catalog.Track{ID: "t-good-dup", Title: "good match", ArtistID: "a-4", ArtistName: "artist four"}

	raw := deduplicateCandidates([]TrackCandidate{
		{Track: cur, Source: SourceRelatedTrack},
		{Track: inQueue, Source: SourceRelatedTrack},
		{Track: disliked, Source: SourceRelatedTrack},
		{Track: good, Source: SourceRelatedTrack},
		{Track: dupNorm, Source: SourceExploreCharts},
	})

	recCtx := Context{
		CurrentTrack:     &cur,
		Queue:            []catalog.Track{cur, inQueue},
		DislikedTrackIDs: map[string]bool{"t-dis": true},
		HiddenTrackIDs:   map[string]bool{},
		TrackAffinities:  map[string]TrackAffinity{},
	}

	filtered := FilterCandidates(raw, recCtx)
	if len(filtered) != 1 || filtered[0].Track.ID != "t-good" {
		t.Fatalf("expected only t-good after dedup & filtering, got %+v", filtered)
	}
}

func TestRankingDiversityAndMissingMetadata(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BatchSize = 4

	seed := catalog.Track{ID: "seed", Title: "Seed", ArtistID: "a-seed", ArtistName: "Seed Artist", BPM: 120}
	now := time.Now()

	// Multiple tracks from same artist + diverse artists + missing metadata
	candidates := []TrackCandidate{
		{Track: catalog.Track{ID: "s1", Title: "Seed Track 1", ArtistID: "a-seed", ArtistName: "Seed Artist", BPM: 121}, Source: SourceSameArtist},
		{Track: catalog.Track{ID: "s2", Title: "Seed Track 2", ArtistID: "a-seed", ArtistName: "Seed Artist", BPM: 118}, Source: SourceSameArtist},
		{Track: catalog.Track{ID: "s3", Title: "Seed Track 3", ArtistID: "a-seed", ArtistName: "Seed Artist"}, Source: SourceSameArtist},
		{Track: catalog.Track{ID: "d1", Title: "Ambient Drift", ArtistID: "a-2", ArtistName: "Artist Two", BPM: 122}, Source: SourceRelatedTrack, Genre: "ambient"},
		{Track: catalog.Track{ID: "d2", Title: "Night Pulse", ArtistID: "a-3", ArtistName: "Artist Three"}, Source: SourceRelatedArtist, Genre: "electronic"},
		{Track: catalog.Track{ID: "d3", Title: "Recent Repeat", ArtistID: "a-4", ArtistName: "Artist Four"}, Source: SourceExploreCharts},
	}

	recCtx := Context{
		CurrentTrack:     &seed,
		CurrentGenre:     "ambient",
		Queue:            []catalog.Track{seed},
		RecentTrackIDs:   map[string]int64{"d3": now.Add(-30 * time.Minute).Unix()},
		PreviouslyRecIDs: map[string]int64{},
		LikedTrackIDs:    map[string]bool{"d1": true},
		DislikedTrackIDs: map[string]bool{},
		HiddenTrackIDs:   map[string]bool{},
		TrackAffinities:  map[string]TrackAffinity{},
		ArtistAffinities: map[string]ArtistAffinity{},
		GenreAffinities:  map[string]GenreAffinity{"ambient": {Genre: "ambient", Score: 2.0, UpdatedAt: now.Unix()}},
		Now:              now,
	}

	ranked := RankCandidates(candidates, recCtx, cfg)
	selected := SelectDiverseMMR(ranked, recCtx, cfg)
	if len(selected) != 4 {
		t.Fatalf("expected 4 selected tracks, got %d", len(selected))
	}
	if selected[0].Track.ID != "d1" {
		t.Fatalf("expected liked+genre-matched d1 first, got %s", selected[0].Track.ID)
	}
	// Verify no two consecutive tracks share the same artist
	for i := 1; i < len(selected); i++ {
		prev := NormalizeArtistKey(selected[i-1].Track.ArtistID, selected[i-1].Track.ArtistName)
		cur := NormalizeArtistKey(selected[i].Track.ArtistID, selected[i].Track.ArtistName)
		if prev == cur {
			t.Fatalf("expected artist diversity between positions %d and %d, both were %s", i-1, i, cur)
		}
	}
	// Verify recent repeat is penalized below fresh d2
	posD2, posD3 := -1, -1
	for i, s := range ranked {
		if s.Track.ID == "d2" {
			posD2 = i
		}
		if s.Track.ID == "d3" {
			posD3 = i
		}
	}
	if posD2 == -1 || posD3 == -1 || posD2 > posD3 {
		t.Fatalf("expected recent repeat d3 to rank below d2 (d2=%d, d3=%d)", posD2, posD3)
	}
}

func TestPersonalizationSQLiteFeedbackAndDecay(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewRepository(db)
	fb := NewFeedbackProcessor(repo, 14.0)
	ctx := context.Background()

	tr := catalog.Track{ID: "trk-1", Title: "Aurora", ArtistID: "art-1", ArtistName: "Kiasmos", DurationMs: 240000}

	// Early skip penalizes track
	if err := fb.RecordFeedback(ctx, tr, FeedbackSkip, 4000, 240000, "s1"); err != nil {
		t.Fatalf("record early skip: %v", err)
	}
	// Repeated completions + like strengthen affinity
	if err := fb.RecordFeedback(ctx, tr, FeedbackComplete, 240000, 240000, "s1"); err != nil {
		t.Fatalf("record complete: %v", err)
	}
	if err := fb.RecordFeedback(ctx, tr, FeedbackLike, 0, 240000, "s1"); err != nil {
		t.Fatalf("record like: %v", err)
	}
	// Near-end skip should not add skip_count
	if err := fb.RecordFeedback(ctx, tr, FeedbackSkip, 210000, 240000, "s1"); err != nil {
		t.Fatalf("record near-end skip: %v", err)
	}

	tAff, aAff, _, _, _, _, _, err := repo.LoadProfile(ctx, 20)
	if err != nil {
		t.Fatalf("load profile: %v", err)
	}
	ta := tAff["trk-1"]
	if ta.SkipCount != 1 {
		t.Fatalf("expected skip_count=1 (only early skip), got %d", ta.SkipCount)
	}
	if ta.Score <= 0 {
		t.Fatalf("expected positive affinity after completion + like, got %f", ta.Score)
	}
	aa := aAff[NormalizeArtistKey("art-1", "Kiasmos")]
	if aa.Score <= 0 {
		t.Fatalf("expected positive artist affinity, got %f", aa.Score)
	}

	// Explicit dislike marks track disliked
	trBad := catalog.Track{ID: "trk-bad", Title: "Bad", ArtistID: "art-2", ArtistName: "Other", DurationMs: 180000}
	if err := fb.RecordFeedback(ctx, trBad, FeedbackDislike, 0, 180000, "s1"); err != nil {
		t.Fatalf("record dislike: %v", err)
	}
	tAff, _, _, _, _, _, _, _ = repo.LoadProfile(ctx, 20)
	if !tAff["trk-bad"].Disliked {
		t.Fatalf("expected trk-bad to be marked disliked")
	}

	// Exponential half-life decay check
	decayed := DecayScore(4.0, time.Now().Add(-14*24*time.Hour).Unix(), time.Now(), 14.0)
	if decayed < 1.9 || decayed > 2.1 {
		t.Fatalf("expected ~2.0 after 1 half-life, got %f", decayed)
	}
}

func TestProviderFailuresAndEmptyResultsAreGraceful(t *testing.T) {
	cfg := DefaultConfig()
	engFail := NewEngine(cfg, nil, &stubProvider{failAll: true})
	seed := catalog.Track{ID: "yt-1", Title: "Song", ArtistID: "a-1", ArtistName: "Artist", SourceType: "youtube"}
	recCtx := engFail.BuildContext(context.Background(), &seed, []catalog.Track{seed}, 0, 0, "s1")

	recs := engFail.Recommend(context.Background(), recCtx)
	if len(recs) != 0 {
		t.Fatalf("expected empty recs when provider fails and library empty, got %d", len(recs))
	}
}

func TestSmartQueueConcurrencyAndCancellation(t *testing.T) {
	prov := &stubProvider{
		radioTracks: []catalog.Track{
			{ID: "r1", Title: "R1", ArtistID: "a-2", ArtistName: "A2"},
			{ID: "r2", Title: "R2", ArtistID: "a-3", ArtistName: "A3"},
		},
	}
	cfg := DefaultConfig()
	eng := NewEngine(cfg, nil, prov)

	var mu sync.Mutex
	filled := 0
	sq := NewSmartQueue(eng, cfg, "s1", SmartQueueCallbacks{
		OnFillQueue: func(recs []ScoredRecommendation, expectedGen uint64) bool {
			mu.Lock()
			defer mu.Unlock()
			filled += len(recs)
			return true
		},
	})

	seed := catalog.Track{ID: "yt-seed", Title: "Seed", ArtistID: "a-1", ArtistName: "A1", SourceType: "youtube"}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(gen uint64) {
			defer wg.Done()
			sq.TriggerAsync(seed, []catalog.Track{seed}, 0, 1000, gen)
		}(uint64(i + 1))
	}
	wg.Wait()
	sq.SetEnabled(false)
	if sq.State() != StateDisabled {
		t.Fatalf("expected disabled state, got %s", sq.State())
	}
}
