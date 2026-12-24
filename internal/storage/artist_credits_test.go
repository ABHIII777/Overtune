package storage_test

import (
	"context"
	"testing"

	"overtune/internal/catalog"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
)

func TestMultiArtistPersistenceAndHydration(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := repositories.NewLibraryRepository(db)
	ctx := context.Background()

	track := catalog.Track{
		ID:         "yt-all-the-stars",
		Title:      "All The Stars",
		ArtistID:   "UC-kendrick",
		ArtistName: "Kendrick Lamar & SZA",
		Artists: []catalog.ArtistCredit{
			{ID: "UC-kendrick", Name: "Kendrick Lamar", Role: "primary", ProviderID: "UC-kendrick"},
			{ID: "UC-sza", Name: "SZA", Role: "primary", ProviderID: "UC-sza"},
		},
		DurationMs: 232000,
		SourceType: "youtube",
	}

	if err := repo.UpsertTrack(ctx, track); err != nil {
		t.Fatalf("upsert track: %v", err)
	}

	got, ok, err := repo.GetTrackByID(ctx, "yt-all-the-stars")
	if err != nil || !ok {
		t.Fatalf("get track by id: ok=%v err=%v", ok, err)
	}
	if len(got.Artists) != 2 {
		t.Fatalf("expected 2 hydrated artists, got %+v", got.Artists)
	}
	if got.Artists[0].ID != "UC-kendrick" || got.Artists[0].Name != "Kendrick Lamar" {
		t.Fatalf("unexpected first artist: %+v", got.Artists[0])
	}
	if got.Artists[1].ID != "UC-sza" || got.Artists[1].Name != "SZA" {
		t.Fatalf("unexpected second artist: %+v", got.Artists[1])
	}

	// Verify ListTracks and Queue round-trip also hydrate both artists
	if err := repo.SaveQueue(ctx, []catalog.Track{track}, 0); err != nil {
		t.Fatalf("save queue: %v", err)
	}
	q, _, err := repo.LoadQueue(ctx)
	if err != nil || len(q) != 1 || len(q[0].Artists) != 2 {
		t.Fatalf("expected queue track with 2 artists, got %+v (err=%v)", q, err)
	}
}
