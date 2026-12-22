package storage_test

import (
	"context"
	"testing"

	"overtune/internal/catalog"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
	"overtune/internal/transition"
)

func TestSQLiteMigrationsAndRepositories(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer db.Close()

	repo := repositories.NewLibraryRepository(db)
	ctx := context.Background()

	track := catalog.Track{
		ID:         "trk-sql-1",
		Title:      "Test Track",
		ArtistName: "Test Artist",
		AlbumTitle: "Test Album",
		DurationMs: 180000,
		SourceType: "local",
	}
	if err := repo.UpsertTrack(ctx, track); err != nil {
		t.Fatalf("UpsertTrack failed: %v", err)
	}
	if err := repo.SetLiked(ctx, track.ID, true); err != nil {
		t.Fatalf("SetLiked failed: %v", err)
	}

	tracks, err := repo.ListTracks(ctx, "local")
	if err != nil || len(tracks) != 1 || !tracks[0].IsLiked {
		t.Fatalf("unexpected tracks: %+v, err=%v", tracks, err)
	}

	pl, err := repo.CreatePlaylist(ctx, "pl-1", "Favorites", "Top cuts")
	if err != nil {
		t.Fatalf("CreatePlaylist failed: %v", err)
	}
	if err := repo.AddTrackToPlaylist(ctx, pl.ID, track.ID); err != nil {
		t.Fatalf("AddTrackToPlaylist failed: %v", err)
	}
	playlists, err := repo.ListPlaylists(ctx)
	if err != nil || len(playlists) != 1 || playlists[0].TrackCount != 1 {
		t.Fatalf("unexpected playlists: %+v, err=%v", playlists, err)
	}

	if err := repo.RecordHistory(ctx, track.ID); err != nil {
		t.Fatalf("RecordHistory failed: %v", err)
	}
	hist, err := repo.ListRecentHistory(ctx, 10)
	if err != nil || len(hist) != 1 {
		t.Fatalf("unexpected history: %+v, err=%v", hist, err)
	}

	if err := repo.SetSetting(ctx, "theme", "dark"); err != nil {
		t.Fatalf("SetSetting failed: %v", err)
	}
	val, ok, err := repo.GetSetting(ctx, "theme")
	if err != nil || !ok || val != "dark" {
		t.Fatalf("unexpected setting: val=%q ok=%v err=%v", val, ok, err)
	}

	// Queue persistence & restoration.
	if err := repo.SaveQueue(ctx, []catalog.Track{track}, 0); err != nil {
		t.Fatalf("SaveQueue failed: %v", err)
	}
	loadedQ, loadedIdx, err := repo.LoadQueue(ctx)
	if err != nil || len(loadedQ) != 1 || loadedIdx != 0 {
		t.Fatalf("unexpected loaded queue: len=%d idx=%d err=%v", len(loadedQ), loadedIdx, err)
	}

	// Playlist with tracks.
	fullPl, err := repo.GetPlaylistWithTracks(ctx, pl.ID)
	if err != nil || len(fullPl.Tracks) != 1 {
		t.Fatalf("GetPlaylistWithTracks failed: %+v, err=%v", fullPl, err)
	}

	// Track analysis caching.
	analysis := transition.TrackAnalysis{
		TrackID:    track.ID,
		BPM:        122.0,
		MusicalKey: "8A",
		Confidence: 0.9,
		Status:     transition.StatusReady,
		BeatGrid:   []float64{0.5, 1.0},
	}
	if err := repo.SaveTrackAnalysis(ctx, analysis); err != nil {
		t.Fatalf("SaveTrackAnalysis failed: %v", err)
	}
	gotAnalysis, found, err := repo.GetTrackAnalysis(ctx, track.ID)
	if err != nil || !found || gotAnalysis.BPM != 122.0 {
		t.Fatalf("GetTrackAnalysis failed: %+v found=%v err=%v", gotAnalysis, found, err)
	}
}
