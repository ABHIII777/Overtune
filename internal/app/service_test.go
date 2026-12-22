package app

import (
	"context"
	"path/filepath"
	"testing"

	"overtune/internal/audio"
	"overtune/internal/catalog"
	"overtune/internal/transition"
)

func TestAppServiceEndToEndPersistenceAndPlayback(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	mock := catalog.NewMockProvider()
	svc := newServiceWithDeps(
		nil,
		mock,
		nil,
		dbPath,
		audio.NewFFmpegDecoder("ffmpeg"),
		audio.NewNullOutput(),
	)

	ctx := context.Background()
	track := catalog.Track{
		ID:         "yt-1",
		Title:      "Test Song",
		ArtistName: "Test Artist",
		DurationMs: 180000,
		SourceType: "youtube",
	}

	// Like track & verify persistence.
	liked, err := svc.ToggleLikeTrack(ctx, track)
	if err != nil || !liked.IsLiked {
		t.Fatalf("ToggleLikeTrack failed: %+v, err=%v", liked, err)
	}
	likedList, err := svc.ListLikedTracks(ctx)
	if err != nil || len(likedList) != 1 || likedList[0].ID != "yt-1" {
		t.Fatalf("ListLikedTracks unexpected: %+v, err=%v", likedList, err)
	}

	// Create playlist and add track.
	pl, err := svc.CreatePlaylist(ctx, "Roadtrip", "Late night")
	if err != nil {
		t.Fatalf("CreatePlaylist failed: %v", err)
	}
	if err := svc.AddTrackToPlaylist(ctx, pl.ID, track); err != nil {
		t.Fatalf("AddTrackToPlaylist failed: %v", err)
	}
	gotPl, err := svc.GetPlaylist(ctx, pl.ID)
	if err != nil || len(gotPl.Tracks) != 1 {
		t.Fatalf("GetPlaylist failed: %+v, err=%v", gotPl, err)
	}

	// PlayTrackData saves queue and records history.
	state := svc.PlayTrackData(ctx, track, []catalog.Track{track})
	if state.CurrentTrack == nil || state.CurrentTrack.ID != "yt-1" {
		t.Fatalf("unexpected playback state: %+v", state)
	}

	// Persist Flow settings.
	fs := transition.DefaultFlowSettings()
	fs.TransitionDurationMs = 8000
	svc.UpdateFlowSettings(ctx, fs)
	svc.Shutdown()

	// Re-open service against the same SQLite DB and verify queue & settings restored.
	svc2 := newServiceWithDeps(nil, mock, nil, dbPath, nil, nil)
	defer svc2.Shutdown()

	restored := svc2.GetPlaybackState()
	if restored.CurrentTrack == nil || restored.CurrentTrack.ID != "yt-1" {
		t.Fatalf("expected restored queue track yt-1, got %+v", restored)
	}
	if gotFS := svc2.GetFlowSettings(ctx); gotFS.TransitionDurationMs != 8000 {
		t.Fatalf("expected restored TransitionDurationMs 8000, got %d", gotFS.TransitionDurationMs)
	}

	// Security & input validation checks.
	if _, err := svc2.CreatePlaylist(ctx, "   ", ""); err == nil {
		t.Fatal("expected blank playlist title to be rejected")
	}
	if _, err := svc2.ScanLocalFolder(ctx, "/nonexistent-overtune-dir-999"); err == nil {
		t.Fatal("expected nonexistent folder scan to fail")
	}
	if _, err := svc2.SetStreamingAuth(ctx, "SAPISID=1\r\nEvil: header"); err == nil {
		t.Fatal("expected CRLF cookie injection to be rejected")
	}
}
