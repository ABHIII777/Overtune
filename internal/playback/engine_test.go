package playback

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"overtune/internal/audio"
	"overtune/internal/transition"
)

func TestEnginePlayPauseResumeSeekWithNullOutput(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found in PATH")
	}

	tmpDir := t.TempDir()
	wavPath := filepath.Join(tmpDir, "test_tone.wav")
	gen := exec.Command(ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.4",
		wavPath,
	)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("failed to generate test wav: %v (%s)", err, string(out))
	}

	nullOut := audio.NewNullOutput()
	eng := NewEngine(audio.NewFFmpegDecoder(ffmpegPath), nullOut)
	defer eng.Close()

	if err := eng.PlaySource(context.Background(), wavPath, 0); err != nil {
		t.Fatalf("PlaySource failed: %v", err)
	}

	// Wait briefly for ffmpeg to fill ring buffer.
	time.Sleep(150 * time.Millisecond)

	pcm := nullOut.Pump(1024)
	var hasSignal bool
	for _, s := range pcm {
		if s != 0 {
			hasSignal = true
			break
		}
	}
	if !hasSignal {
		t.Fatal("expected non-zero PCM output from Engine")
	}

	if err := eng.Pause(); err != nil {
		t.Fatalf("Pause failed: %v", err)
	}
	pausedPCM := nullOut.Pump(256)
	for _, s := range pausedPCM {
		if s != 0 {
			t.Fatal("expected silence when paused")
		}
	}

	if err := eng.Resume(); err != nil {
		t.Fatalf("Resume failed: %v", err)
	}
	if eng.Position() <= 0 {
		t.Fatalf("expected positive playback position, got %v", eng.Position())
	}

	// Preload standby deck and execute dual-deck transition.
	eng.PreloadStandby(wavPath, nil, 0)
	time.Sleep(150 * time.Millisecond)
	if !eng.StandbyReady() {
		t.Fatal("expected standby deck to be preloaded")
	}
	plan := transition.TransitionPlan{
		Strategy:     transition.StrategyCrossfade,
		DurationMs:   60,
		OutgoingGain: 1.0,
		IncomingGain: 1.0,
	}
	if err := eng.TransitionToStandby(context.Background(), plan); err != nil {
		t.Fatalf("TransitionToStandby failed: %v", err)
	}
}
