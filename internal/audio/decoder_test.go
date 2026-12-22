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

func TestValidateSourceAndHeaderSanitization(t *testing.T) {
	badSources := []string{
		"",
		"   ",
		"concat:/etc/passwd|/etc/shadow",
		"lavfi:sine=frequency=440",
		"file:///etc/passwd",
		"ftp://example.com/audio.mp3",
		"https://example.com/a\r\nb",
		"https://example.com/a\x00b",
		"-malicious-flag",
		t.TempDir(), // directory, not a file
		"/nonexistent/path/to/song.mp3",
	}
	for _, s := range badSources {
		if _, _, err := ValidateSource(s); err == nil {
			t.Fatalf("expected ValidateSource to reject %q", s)
		}
	}

	got, isRemote, err := ValidateSource("https://music.example.com/stream.webm?id=1")
	if err != nil || !isRemote || got == "" {
		t.Fatalf("expected valid remote URL, got %q remote=%v err=%v", got, isRemote, err)
	}

	sanitized := formatSanitizedHeaders(map[string]string{
		"User-Agent":   "Overtune/1.0",
		"Evil\r\nKey":  "val",
		"Injected-Val": "ok\r\nX-Evil: 1",
		"Bad:Key":      "val",
	})
	if sanitized != "User-Agent: Overtune/1.0\r\n" {
		t.Fatalf("unexpected sanitized headers: %q", sanitized)
	}
}
