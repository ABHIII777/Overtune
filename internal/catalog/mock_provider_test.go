package catalog

import (
	"context"
	"errors"
	"testing"
)

func TestMockProviderGetHome(t *testing.T) {
	p := NewMockProvider()
	home, err := p.GetHome(context.Background())
	if err != nil {
		t.Fatalf("GetHome failed: %v", err)
	}
	if len(home.QuickPicks) == 0 {
		t.Fatal("expected non-empty QuickPicks")
	}
	if len(home.FeaturedAlbums) == 0 {
		t.Fatal("expected non-empty FeaturedAlbums")
	}
	if len(home.MoodPlaylists) == 0 {
		t.Fatal("expected non-empty MoodPlaylists")
	}

	explore, err := p.GetExplore(context.Background())
	if err != nil {
		t.Fatalf("GetExplore failed: %v", err)
	}
	if len(explore.Moods) == 0 || len(explore.TopTracks) == 0 {
		t.Fatal("expected non-empty Explore moods and top tracks")
	}
}

func TestMockProviderSearch(t *testing.T) {
	p := NewMockProvider()

	res, err := p.Search(context.Background(), "kiasmos")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(res.Tracks) == 0 || len(res.Artists) == 0 {
		t.Fatalf("expected matching tracks and artists for kiasmos, got tracks=%d artists=%d", len(res.Tracks), len(res.Artists))
	}

	empty, err := p.Search(context.Background(), "nonexistent-xyz-999")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(empty.Tracks) != 0 || len(empty.Albums) != 0 {
		t.Fatalf("expected empty search results, got %+v", empty)
	}
}

func TestMockProviderGetByIDAndToggleLike(t *testing.T) {
	p := NewMockProvider()

	album, err := p.GetAlbum(context.Background(), "alb-1")
	if err != nil || album.Title != "Blurred EP" {
		t.Fatalf("unexpected album result: %+v, err=%v", album, err)
	}

	_, err = p.GetAlbum(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	before, err := p.GetTrack(context.Background(), "trk-2")
	if err != nil {
		t.Fatalf("GetTrack failed: %v", err)
	}
	updated, err := p.ToggleLike("trk-2")
	if err != nil {
		t.Fatalf("ToggleLike failed: %v", err)
	}
	if updated.IsLiked == before.IsLiked {
		t.Fatalf("expected IsLiked to toggle from %v", before.IsLiked)
	}
}
