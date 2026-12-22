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
	t2 := catalog.Track{ID: "t2", Title: "Second", ArtistName: "Artist", SourceType: "local", DurationMs: 120000}
	if err := repo.UpsertTrack(ctx, t2); err != nil {
		t.Fatalf("UpsertTrack t2 failed: %v", err)
	}
	if err := repo.AddTrackToPlaylist(ctx, pl.ID, t2.ID); err != nil {
		t.Fatalf("AddTrackToPlaylist t2 failed: %v", err)
	}
	if err := repo.ReorderPlaylistTracks(ctx, pl.ID, 0, 1); err != nil {
		t.Fatalf("ReorderPlaylistTracks failed: %v", err)
	}
	gotPl, err := repo.GetPlaylistWithTracks(ctx, pl.ID)
	if err != nil || len(gotPl.Tracks) != 2 || gotPl.Tracks[0].ID != "t2" {
		t.Fatalf("expected t2 first after reorder, got %+v, err=%v", gotPl.Tracks, err)
	}
	if err := repo.RemoveTrackFromPlaylist(ctx, pl.ID, 0); err != nil {
		t.Fatalf("RemoveTrackFromPlaylist failed: %v", err)
	}
	if err := repo.RenamePlaylist(ctx, pl.ID, "Renamed", "Updated desc"); err != nil {
		t.Fatalf("RenamePlaylist failed: %v", err)
	}
	playlists, err := repo.ListPlaylists(ctx)
	if err != nil || len(playlists) != 1 || playlists[0].TrackCount != 1 || playlists[0].Title != "Renamed" {
		t.Fatalf("unexpected playlists: %+v, err=%v", playlists, err)
	}

	// Liked songs ordering.
	if err := repo.SetLiked(ctx, track.ID, true); err != nil {
		t.Fatalf("SetLiked t1 failed: %v", err)
	}
	if err := repo.SetLiked(ctx, t2.ID, true); err != nil {
		t.Fatalf("SetLiked t2 failed: %v", err)
	}
	if err := repo.ReorderLikedTracks(ctx, 0, 1); err != nil {
		t.Fatalf("ReorderLikedTracks failed: %v", err)
	}
	liked, err := repo.ListLikedTracks(ctx)
	if err != nil || len(liked) != 2 || liked[0].ID != track.ID {
		t.Fatalf("expected t1 first in liked after reorder, got %+v, err=%v", liked, err)
	}

	// Saved albums & followed artists.
	alb := catalog.Album{ID: "alb-1", Title: "Blue", ArtistID: "art-1", ArtistName: "Kiasmos", ReleaseYear: 2017}
	if err := repo.UpsertAlbum(ctx, alb); err != nil {
		t.Fatalf("UpsertAlbum failed: %v", err)
	}
	if err := repo.SetAlbumSaved(ctx, alb.ID, true); err != nil {
		t.Fatalf("SetAlbumSaved failed: %v", err)
	}
	savedAlbs, err := repo.ListSavedAlbums(ctx)
	if err != nil || len(savedAlbs) != 1 || savedAlbs[0].ID != alb.ID {
		t.Fatalf("unexpected saved albums: %+v, err=%v", savedAlbs, err)
	}

	art := catalog.Artist{ID: "art-1", Name: "Kiasmos", Subscribers: "100K"}
	if err := repo.UpsertArtist(ctx, art); err != nil {
		t.Fatalf("UpsertArtist failed: %v", err)
	}
	if err := repo.SetArtistSaved(ctx, art.ID, true); err != nil {
		t.Fatalf("SetArtistSaved failed: %v", err)
	}
	savedArts, err := repo.ListSavedArtists(ctx)
	if err != nil || len(savedArts) != 1 || savedArts[0].ID != art.ID {
		t.Fatalf("unexpected saved artists: %+v, err=%v", savedArts, err)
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
