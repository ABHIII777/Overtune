package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"overtune/internal/audio"
	"overtune/internal/catalog"
	darwinaudio "overtune/internal/platform/darwin/audio"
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

func TestLiveYouTubeStreamDecodeAndCoreAudio(t *testing.T) {
	if os.Getenv("OVERTUNE_LIVE_TEST") != "1" {
		t.Skip("set OVERTUNE_LIVE_TEST=1")
	}

	// 1. Verify CoreAudioOutput starts and stops cleanly on this macOS host.
	ca := darwinaudio.NewCoreAudioOutput()
	if err := ca.Start(func(out []float32) int {
		clear(out)
		return len(out)
	}); err != nil {
		t.Fatalf("CoreAudioOutput.Start failed: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	_ = ca.Stop()

	// 2. Verify full YouTube search -> resolve -> FFmpeg decode produces PCM!
	svc := NewService(nil)
	defer svc.Shutdown()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	res, err := svc.Search(ctx, "Kiasmos Blurred")
	if err != nil || len(res.Tracks) == 0 {
		t.Fatalf("Search failed: err=%v len=%d", err, len(res.Tracks))
	}

	stream, err := svc.resolveStream(ctx, res.Tracks[0], true)
	if err != nil {
		t.Fatalf("resolveStream failed: %v", err)
	}
	t.Logf("Resolved URL prefix=%.60s headers=%v", stream.URL, stream.Headers)

	buf := audio.NewRingBuffer(audio.DefaultFormat().SamplesForDuration(5 * time.Second))
	dec := audio.NewFFmpegDecoder("/opt/homebrew/bin/ffmpeg")
	decCtx, decCancel := context.WithTimeout(ctx, 5*time.Second)
	defer decCancel()
	decErr := dec.DecodeWithHeaders(decCtx, stream.URL, 0, stream.Headers, buf)
	t.Logf("DecodeWithHeaders err=%v, Decoded PCM samples buffered: %d", decErr, buf.Available())
	if buf.Available() == 0 {
		t.Fatalf("FFmpeg produced 0 PCM samples from YouTube URL!")
	}
}
