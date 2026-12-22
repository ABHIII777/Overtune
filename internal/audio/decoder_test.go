package audio

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestFFmpegDecoderDecodesGeneratedTone(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found in PATH")
	}

	tmpDir := t.TempDir()
	wavPath := filepath.Join(tmpDir, "tone.wav")

	// Generate a 0.25s 440Hz test WAV using ffmpeg.
	gen := exec.Command(ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.25",
		wavPath,
	)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("failed to generate test wav: %v (%s)", err, string(out))
	}

	dec := NewFFmpegDecoder(ffmpegPath)
	buf := NewRingBuffer(DefaultFormat().SamplesForDuration(2 * time.Second))

	if err := dec.DecodeToBuffer(context.Background(), wavPath, 0, buf); err != nil {
		t.Fatalf("DecodeToBuffer failed: %v", err)
	}

	if buf.Available() == 0 {
		t.Fatal("expected decoded PCM samples in ring buffer")
	}

	sampleOut := make([]float32, 512)
	n := buf.ReadInto(sampleOut)
	if n != 512 {
		t.Fatalf("expected 512 samples read, got %d", n)
	}

	var nonZero bool
	for _, s := range sampleOut {
		if s != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatal("expected non-zero sine wave PCM samples")
	}
}
