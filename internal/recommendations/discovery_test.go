package recommendations

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"overtune/internal/catalog"
	"overtune/internal/storage"
)

type stubDiscoveryProvider struct {
	artist    catalog.Artist
	artistErr error
	search    catalog.SearchResults
	searchErr error
	explore   catalog.ExploreFeed
	exploreErr error
	calls      atomic.Int64
}

func (s *stubDiscoveryProvider) Search(_ context.Context, _ string) (catalog.SearchResults, error) {
	s.calls.Add(1)
	if s.searchErr != nil {
		return catalog.SearchResults{}, s.searchErr
	}
	return s.search, nil
}

func (s *stubDiscoveryProvider) GetExplore(_ context.Context) (catalog.ExploreFeed, error) {
	s.calls.Add(1)
	if s.exploreErr != nil {
		return catalog.ExploreFeed{}, s.exploreErr
	}
	return s.explore, nil
}

func (s *stubDiscoveryProvider) GetArtist(_ context.Context, _ string) (catalog.Artist, error) {
	s.calls.Add(1)
	if s.artistErr != nil {
		return catalog.Artist{}, s.artistErr
	}
	return s.artist, nil
}

func TestTasteProfileColdStartAndSignals(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	// Empty DB -> cold start.
	prof, err := ComputeTasteProfile(ctx, repo, time.Now())
	if err != nil {
		t.Fatalf("ComputeTasteProfile: %v", err)
	}
	if !prof.IsColdStart {
		t.Fatalf("expected cold start on empty DB")
	}

	// Search query alone vs selecting a search result.
	if err := repo.RecordSearchQuery(ctx, "synthwave"); err != nil {
		t.Fatalf("RecordSearchQuery: %v", err)
	}
	if err := repo.RecordSearchSelection(ctx, "midnight city", "trk-m83", "track", "art-m83", "M83", "alb-m83", "Hurry Up"); err != nil {
		t.Fatalf("RecordSearchSelection: %v", err)
	}
	if err := repo.RecordLanguageSignal(ctx, "english", 0.5, true); err != nil {
		t.Fatalf("RecordLanguageSignal: %v", err)
	}

	prof2, err := ComputeTasteProfile(ctx, repo, time.Now())
	if err != nil {
		t.Fatalf("ComputeTasteProfile 2: %v", err)
	}
	if prof2.IsColdStart {
		t.Fatalf("expected non-cold-start after search selection")
	}
	if len(prof2.TopArtists) == 0 || prof2.TopArtists[0].Label != "M83" {
		t.Fatalf("expected M83 in TopArtists, got %+v", prof2.TopArtists)
	}
	if len(prof2.TopLanguages) == 0 || prof2.TopLanguages[0].Key != "english" {
		t.Fatalf("expected english in TopLanguages, got %+v", prof2.TopLanguages)
	}
}

func TestFeedComposerStaleWhileRevalidateAndNegativeFeedback(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	// Seed a liked track directly in SQLite so we also verify privacy resets preserve library.
	_, err = db.Exec(`
		INSERT INTO tracks (id, title, artist_id, artist_name, album_id, album_title, duration_ms, source_type, updated_at)
		VALUES ('trk-liked', 'Starlight', 'art-muse', 'Muse', 'alb-bh', 'Black Holes', 240000, 'youtube', unixepoch());
		INSERT INTO liked_tracks (track_id, liked_at) VALUES ('trk-liked', unixepoch());
	`)
	if err != nil {
		t.Fatalf("seed track: %v", err)
	}

	repo := NewRepository(db)
	ctx := context.Background()
	fb := NewFeedbackProcessor(repo, 14.0)
	_ = fb.RecordFeedback(ctx, catalog.Track{ID: "trk-liked", Title: "Starlight", ArtistID: "art-muse", ArtistName: "Muse"}, FeedbackComplete, 240000, 240000, "s1")

	prov := &stubDiscoveryProvider{
		artist: catalog.Artist{
			ID:        "art-muse",
			Name:      "Muse",
			TopTracks: []catalog.Track{{ID: "trk-hysteria", Title: "Hysteria", ArtistID: "art-muse", ArtistName: "Muse", SourceType: "youtube"}},
		},
		explore: catalog.ExploreFeed{
			TopTracks: []catalog.Track{
				{ID: "trk-exp-1", Title: "Explore One", ArtistID: "art-e1", ArtistName: "Artist E1", SourceType: "youtube"},
				{ID: "trk-exp-2", Title: "Explore Two", ArtistID: "art-e2", ArtistName: "Artist E2", SourceType: "youtube"},
			},
		},
	}

	composer := NewFeedComposer(repo, prov)
	feed1, err := composer.GetHomeFeed(ctx, false)
	if err != nil {
		t.Fatalf("GetHomeFeed: %v", err)
	}
	if len(feed1.Sections) == 0 {
		t.Fatalf("expected non-empty sections")
	}
	callsAfterFirst := prov.calls.Load()

	// Second call must hit SQLite recommendation_cache without calling provider again.
	feed2, err := composer.GetHomeFeed(ctx, false)
	if err != nil {
		t.Fatalf("GetHomeFeed cached: %v", err)
	}
	if !feed2.FromCache {
		t.Fatalf("expected FromCache=true on second GetHomeFeed")
	}
	if prov.calls.Load() != callsAfterFirst {
		t.Fatalf("expected 0 provider calls on cached read, got %d -> %d", callsAfterFirst, prov.calls.Load())
	}

	// Submit NotInterested for trk-exp-1 -> must remove it from composed feed.
	if err := repo.RecordExplicitFeedback(ctx, RecommendationFeedbackRequest{
		EntityID:     "trk-exp-1",
		EntityType:   FeedEntityTrack,
		FeedbackType: FeedbackNotInterested,
	}); err != nil {
		t.Fatalf("RecordExplicitFeedback: %v", err)
	}

	feed3, err := composer.GetHomeFeed(ctx, true)
	if err != nil {
		t.Fatalf("GetHomeFeed after feedback: %v", err)
	}
	for _, sec := range feed3.Sections {
		for _, item := range sec.Items {
			if item.StableID == "trk-exp-1" {
				t.Fatalf("expected trk-exp-1 to be excluded after NotInterested")
			}
		}
	}

	// Privacy reset must clear taste tables but preserve liked_tracks.
	if err := repo.ResetTasteProfile(ctx); err != nil {
		t.Fatalf("ResetTasteProfile: %v", err)
	}
	var likedCount int
	if err := db.QueryRow(`SELECT COUNT(1) FROM liked_tracks`).Scan(&likedCount); err != nil {
		t.Fatalf("count liked_tracks: %v", err)
	}
	if likedCount != 1 {
		t.Fatalf("expected liked_tracks to be preserved after ResetTasteProfile, got %d", likedCount)
	}
}

func TestFeedComposerProviderFailureResilience(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		INSERT INTO tracks (id, title, artist_id, artist_name, duration_ms, source_type, updated_at)
		VALUES ('trk-local', 'Local Song', 'art-1', 'Local Artist', 180000, 'local', unixepoch());
	`)
	if err != nil {
		t.Fatalf("insert local track: %v", err)
	}

	prov := &stubDiscoveryProvider{
		artistErr:  errors.New("timeout"),
		searchErr:  errors.New("unavailable"),
		exploreErr: errors.New("network error"),
	}
	composer := NewFeedComposer(NewRepository(db), prov)
	feed, err := composer.GetHomeFeed(context.Background(), true)
	if err != nil {
		t.Fatalf("expected graceful fallback on provider failure, got err: %v", err)
	}
	if len(feed.Sections) == 0 {
		t.Fatalf("expected local track sections despite provider failures")
	}
}

func benchmarkComposeDataset(b *testing.B, n int) {
	now := time.Now()
	candidates := make([]TrackCandidate, n)
	tAff := make(map[string]TrackAffinity, n/4)
	aAff := make(map[string]ArtistAffinity, 50)
	gAff := make(map[string]GenreAffinity, 10)
	recent := make(map[string]int64, 50)
	liked := make(map[string]bool, 100)
	neg := make(map[string]bool)

	for i := 0; i < 10; i++ {
		g := fmt.Sprintf("genre-%d", i)
		gAff[g] = GenreAffinity{Genre: g, Score: float64(10 - i), PlayCount: i + 1, UpdatedAt: now.Unix()}
	}
	for i := 0; i < 50; i++ {
		k := fmt.Sprintf("id:art-%d", i)
		aAff[k] = ArtistAffinity{ArtistKey: k, ArtistID: fmt.Sprintf("art-%d", i), ArtistName: fmt.Sprintf("Artist %d", i), Score: float64(50-i) * 0.2, UpdatedAt: now.Unix()}
	}
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("trk-%d", i)
		artIdx := i % 200
		candidates[i] = TrackCandidate{
			Track: catalog.Track{
				ID:         id,
				Title:      fmt.Sprintf("Track %d", i),
				ArtistID:   fmt.Sprintf("art-%d", artIdx),
				ArtistName: fmt.Sprintf("Artist %d", artIdx),
				SourceType: "youtube",
			},
			Source: SourceLibrary,
			Genre:  fmt.Sprintf("genre-%d", i%10),
		}
		if i < n/4 {
			tAff[id] = TrackAffinity{TrackID: id, Score: 1.5, PlayCount: 2, UpdatedAt: now.Unix()}
		}
		if i < 50 {
			recent[id] = now.Unix()
		}
		if i < 100 {
			liked[id] = true
		}
	}
	profile := TasteProfile{Version: 1, TopArtists: []TasteDimensionScore{{Key: "id:art-0", Label: "Artist 0", Score: 0.9}}}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scored := scoreHomeTracks(candidates, profile, tAff, aAff, gAff, nil, recent, liked, neg, nil, now, 14.0)
		used := make(map[string]bool, 32)
		_ = pickDiverseTrackItems(scored, used, 12, 2, 0.25)
	}
}

func BenchmarkScoreAndCompose_1k(b *testing.B)  { benchmarkComposeDataset(b, 1000) }
func BenchmarkScoreAndCompose_10k(b *testing.B) { benchmarkComposeDataset(b, 10000) }
func BenchmarkScoreAndCompose_50k(b *testing.B) { benchmarkComposeDataset(b, 50000) }
