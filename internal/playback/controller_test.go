package playback

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"overtune/internal/audio"
	"overtune/internal/catalog"
	"overtune/internal/transition"
)

func sampleTracks() []catalog.Track {
	return []catalog.Track{
		{ID: "t1", Title: "One", ArtistName: "A", DurationMs: 180000},
		{ID: "t2", Title: "Two", ArtistName: "B", DurationMs: 200000},
		{ID: "t3", Title: "Three", ArtistName: "C", DurationMs: 220000},
	}
}

func TestControllerPlayNextPreviousSeek(t *testing.T) {
	var emitted []State
	ctrl := NewController(func(s State) {
		emitted = append(emitted, s)
	})

	tracks := sampleTracks()
	state := ctrl.PlayTrack(tracks[0], tracks)
	if state.Status != StatusPlaying || state.CurrentTrack == nil || state.CurrentTrack.ID != "t1" {
		t.Fatalf("unexpected initial play state: %+v", state)
	}
	if state.AudioEngineReady {
		t.Fatal("AudioEngineReady must remain false in Phase 1")
	}

	state = ctrl.TogglePlayPause()
	if state.Status != StatusPaused {
		t.Fatalf("expected paused, got %s", state.Status)
	}

	state = ctrl.Next()
	if state.CurrentTrack.ID != "t2" || state.QueueIndex != 1 {
		t.Fatalf("expected t2 at index 1, got %+v", state)
	}

	state = ctrl.SeekTo(5000)
	if state.PositionMs != 5000 {
		t.Fatalf("expected position 5000, got %d", state.PositionMs)
	}

	// Previous when past 3s restarts current track.
	state = ctrl.Previous()
	if state.CurrentTrack.ID != "t2" || state.PositionMs != 0 {
		t.Fatalf("expected restart of t2 at 0ms, got %+v", state)
	}

	// Previous at 0ms moves to previous track.
	state = ctrl.Previous()
	if state.CurrentTrack.ID != "t1" || state.QueueIndex != 0 {
		t.Fatalf("expected t1 at index 0, got %+v", state)
	}

	if len(emitted) == 0 {
		t.Fatal("expected state change listener to be called")
	}
}

func TestControllerQueueAndModes(t *testing.T) {
	ctrl := NewController(nil)
	tracks := sampleTracks()

	ctrl.PlayTrack(tracks[0], tracks[:2])
	state := ctrl.AddToQueue(tracks[2])
	if len(state.Queue) != 3 {
		t.Fatalf("expected 3 tracks in queue, got %d", len(state.Queue))
	}

	state = ctrl.SetVolume(1.5)
	if state.Volume != 1.0 {
		t.Fatalf("expected clamped volume 1.0, got %f", state.Volume)
	}

	state = ctrl.CycleRepeat()
	if state.Repeat != RepeatAll {
		t.Fatalf("expected RepeatAll, got %s", state.Repeat)
	}
	state = ctrl.CycleRepeat()
	if state.Repeat != RepeatOne {
		t.Fatalf("expected RepeatOne, got %s", state.Repeat)
	}

	state = ctrl.SetTransitionMode(TransitionGapless)
	if state.Transition != TransitionGapless {
		t.Fatalf("expected gapless transition, got %s", state.Transition)
	}

	state = ctrl.RemoveFromQueue(1)
	if len(state.Queue) != 2 {
		t.Fatalf("expected 2 tracks after removal, got %d", len(state.Queue))
	}

	state = ctrl.ClearQueue()
	if len(state.Queue) != 0 || state.Status != StatusStopped || state.CurrentTrack != nil {
		t.Fatalf("expected cleared stopped state, got %+v", state)
	}
}

func TestControllerPlayNextReorderRestore(t *testing.T) {
	ctrl := NewController(nil)
	tracks := sampleTracks()

	ctrl.PlayTrack(tracks[0], []catalog.Track{tracks[0], tracks[1]})
	state := ctrl.PlayNext(tracks[2])
	if len(state.Queue) != 3 || state.Queue[1].ID != "t3" {
		t.Fatalf("expected t3 inserted at index 1, got %+v", state.Queue)
	}

	// Move t3 (index 1) to index 2; QueueIndex (0) remains 0.
	state = ctrl.ReorderQueue(1, 2)
	if state.Queue[2].ID != "t3" || state.QueueIndex != 0 {
		t.Fatalf("unexpected reorder result: %+v idx=%d", state.Queue, state.QueueIndex)
	}

	state = ctrl.PlayAt(2)
	if state.CurrentTrack.ID != "t3" || state.QueueIndex != 2 {
		t.Fatalf("expected t3 at index 2, got %+v", state)
	}

	restored := ctrl.RestoreQueue(tracks, 1)
	if restored.CurrentTrack.ID != "t2" || restored.Status != StatusPaused {
		t.Fatalf("unexpected restored state: %+v", restored)
	}
}

func TestControllerConcurrentStress(t *testing.T) {
	ctrl := NewController(nil)
	defer ctrl.Close()
	tracks := sampleTracks()

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				ctrl.PlayTrack(tracks[i%len(tracks)], tracks)
				ctrl.TogglePlayPause()
				ctrl.SeekTo(int64(i * 1000))
				ctrl.Next()
				ctrl.Previous()
				ctrl.ReorderQueue(0, 2)
				ctrl.SetVolume(0.5)
				ctrl.State()
			}
		}(g)
	}
	wg.Wait()
}

func TestRestoreQueueTogglePlayPauseAndSeekWhilePaused(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found in PATH")
	}

	wavPath := filepath.Join(t.TempDir(), "tone.wav")
	gen := exec.Command(ffmpegPath, "-y", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.3", wavPath)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate wav failed: %v (%s)", err, string(out))
	}

	nullOut := audio.NewNullOutput()
	eng := NewEngine(audio.NewFFmpegDecoder(ffmpegPath), nullOut)
	defer eng.Close()

	ctrl := NewController(nil)
	defer ctrl.Close()
	ctrl.AttachAudioEngine(eng, func(_ context.Context, _ catalog.Track, _ bool) (ResolvedStream, error) {
		return ResolvedStream{URL: wavPath}, nil
	})

	// Empty queue must serialize as non-nil slice.
	if ctrl.State().Queue == nil {
		t.Fatal("expected non-nil empty Queue slice")
	}

	// Standby not ready must return ErrStandbyNotReady.
	if err := eng.TransitionToStandby(context.Background(), transition.TransitionPlan{}); !errors.Is(err, ErrStandbyNotReady) {
		t.Fatalf("expected ErrStandbyNotReady, got %v", err)
	}

	// RestoreQueue -> TogglePlayPause must start the engine.
	tracks := sampleTracks()
	ctrl.RestoreQueue(tracks, 0)
	if eng.IsStarted() {
		t.Fatal("engine should not be started after RestoreQueue")
	}
	ctrl.TogglePlayPause()
	time.Sleep(150 * time.Millisecond)
	if !eng.IsStarted() {
		t.Fatal("expected TogglePlayPause after RestoreQueue to start engine")
	}

	// Pause, then Seek -> must remain paused and produce silence on Pump.
	ctrl.TogglePlayPause()
	if ctrl.State().Status != StatusPaused {
		t.Fatalf("expected paused, got %s", ctrl.State().Status)
	}
	ctrl.SeekTo(50)
	time.Sleep(100 * time.Millisecond)
	if ctrl.State().Status != StatusPaused {
		t.Fatalf("expected status to remain paused after Seek, got %s", ctrl.State().Status)
	}
	for _, s := range nullOut.Pump(256) {
		if s != 0 {
			t.Fatal("expected silence when seeking while paused")
		}
	}
}

func TestShuffleRepeatOffTerminatesQueue(t *testing.T) {
	ctrl := NewController(nil)
	defer ctrl.Close()
	tracks := sampleTracks()
	ctrl.PlayTrack(tracks[0], tracks)
	ctrl.ToggleShuffle()

	seen := map[string]bool{ctrl.State().CurrentTrack.ID: true}
	for i := 0; i < len(tracks)-1; i++ {
		st := ctrl.Next()
		if st.Status != StatusPlaying {
			t.Fatalf("expected playing on step %d, got %s", i, st.Status)
		}
		seen[st.CurrentTrack.ID] = true
	}
	if len(seen) != len(tracks) {
		t.Fatalf("expected all %d tracks visited in shuffle, got %d", len(tracks), len(seen))
	}

	// Next at end of shuffled queue with RepeatOff must stop.
	end := ctrl.Next()
	if end.Status != StatusStopped {
		t.Fatalf("expected StatusStopped at end of shuffled queue, got %s", end.Status)
	}
}
