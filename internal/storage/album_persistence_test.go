package storage_test

import (
	"context"
	"path/filepath"
	"testing"

	"overtune/internal/catalog"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
)

func TestAlbumSavePersistenceAcrossRestart(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "overtune.db")

	db1, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open sqlite 1: %v", err)
	}
	repo1 := repositories.NewLibraryRepository(db1)
	ctx := context.Background()

	album := catalog.Album{
		ID:          "MPREb_after_hours",
		Title:       "After Hours",
		ArtistID:    "UC-weeknd",
		ArtistName:  "The Weeknd",
		ReleaseYear: 2020,
		ArtworkURL:  "https://lh3.googleusercontent.com/after=w1440-h1440-l90-rj",
		AccentColor: "#E9B995",
	}

	if err := repo1.UpsertAlbum(ctx, album); err != nil {
		t.Fatalf("upsert album: %v", err)
	}
	if err := repo1.SetAlbumSaved(ctx, album.ID, true); err != nil {
		t.Fatalf("save album: %v", err)
	}
	// Duplicate save should be idempotent
	if err := repo1.SetAlbumSaved(ctx, album.ID, true); err != nil {
		t.Fatalf("duplicate save album: %v", err)
	}

	saved, err := repo1.IsAlbumSaved(ctx, album.ID)
	if err != nil || !saved {
		t.Fatalf("expected album saved, got saved=%v err=%v", saved, err)
	}
	if err := db1.Close(); err != nil {
		t.Fatalf("close db1: %v", err)
	}

	// Simulate app restart by reopening the same SQLite database file
	db2, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open sqlite 2: %v", err)
	}
	defer func() { _ = db2.Close() }()
	repo2 := repositories.NewLibraryRepository(db2)

	albums, err := repo2.ListSavedAlbums(ctx)
	if err != nil {
		t.Fatalf("list saved albums after restart: %v", err)
	}
	if len(albums) != 1 || albums[0].ID != album.ID || albums[0].Title != "After Hours" {
		t.Fatalf("unexpected saved albums after restart: %+v", albums)
	}
	if len(albums[0].Artists) != 1 || albums[0].Artists[0].Name != "The Weeknd" {
		t.Fatalf("expected normalized album artists, got %+v", albums[0].Artists)
	}

	liked, err := repo2.ListLikedTracks(ctx)
	if err != nil || len(liked) != 0 {
		t.Fatalf("saving album must not like tracks, got liked=%+v err=%v", liked, err)
	}

	if err := repo2.SetAlbumSaved(ctx, album.ID, false); err != nil {
		t.Fatalf("remove saved album: %v", err)
	}
	albumsAfterRemove, err := repo2.ListSavedAlbums(ctx)
	if err != nil || len(albumsAfterRemove) != 0 {
		t.Fatalf("expected 0 saved albums after removal, got %+v err=%v", albumsAfterRemove, err)
	}
}
