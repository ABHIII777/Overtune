package transition

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAnalyzeAudioFileWithFFmpeg(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found in PATH")
	}

	wavPath := filepath.Join(t.TempDir(), "sample.wav")
	gen := exec.Command(ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=2.5",
		wavPath,
	)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate wav failed: %v (%s)", err, string(out))
	}

	a, err := AnalyzeAudioFile(context.Background(), "trk-file-1", wavPath, ffmpegPath)
	if err != nil {
		t.Fatalf("AnalyzeAudioFile failed: %v", err)
	}
	if a.Status != StatusReady || a.Energy <= 0 {
		t.Fatalf("unexpected analysis result: %+v", a)
	}
}
