package discovery

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"overtune/internal/catalog"
)

type stubPlaylistSource struct {
	calls atomic.Int32
	fn    func(query string) ([]catalog.Playlist, error)
}

func (s *stubPlaylistSource) SearchPlaylists(_ context.Context, query string) ([]catalog.Playlist, error) {
	s.calls.Add(1)
	return s.fn(query)
}

func (s *stubPlaylistSource) GetHome(_ context.Context) (catalog.HomeFeed, error) {
	return catalog.HomeFeed{}, nil
}

func TestDiscoverGlobalCombinesDeduplicatesCachesAndSurvivesPartialFailure(t *testing.T) {
	src := &stubPlaylistSource{
		fn: func(query string) ([]catalog.Playlist, error) {
			if strings.Contains(query, "Korean") {
				return nil, errors.New("timeout")
			}
			return []catalog.Playlist{
				{ID: "VL-shared", Title: "Shared Mix", ArtworkURL: "https://example.com/1.jpg"},
				{ID: "VL-" + query, Title: query + " Collection"},
			}, nil
		},
	}

	svc := NewService(src)
	resp, err := svc.Discover(context.Background(), "all", "all", "all")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Partial {
		t.Fatalf("expected Partial=true when one language query failed")
	}
	if len(resp.Collections) < 4 {
		t.Fatalf("expected multiple global collections, got %d", len(resp.Collections))
	}

	// Verify deduplication of VL-shared
	sharedCount := 0
	for _, c := range resp.Collections {
		if c.ID == "VL-shared" {
			sharedCount++
		}
	}
	if sharedCount != 1 {
		t.Fatalf("expected VL-shared once, got %d", sharedCount)
	}

	// Verify combined language + mood caching
	callsBefore := src.calls.Load()
	r1, err := svc.Discover(context.Background(), "hindi", "romantic", "all")
	if err != nil || len(r1.Collections) == 0 {
		t.Fatalf("hindi romantic failed: %v", err)
	}
	callsAfterFirst := src.calls.Load()
	r2, err := svc.Discover(context.Background(), "hindi", "romantic", "all")
	if err != nil || len(r2.Collections) != len(r1.Collections) {
		t.Fatalf("cached hindi romantic mismatch: %v", err)
	}
	if src.calls.Load() != callsAfterFirst || callsAfterFirst == callsBefore {
		t.Fatalf("expected cached second call to make 0 provider calls (before=%d after1=%d after2=%d)", callsBefore, callsAfterFirst, src.calls.Load())
	}
}
