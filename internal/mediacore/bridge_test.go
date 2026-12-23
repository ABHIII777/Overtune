package mediacore

import (
	"path/filepath"
	"testing"
)

func TestRustMediaCoreFFILifecycleAndEligibility(t *testing.T) {
	dir := t.TempDir()
	core, err := New(Config{
		CacheDir:   filepath.Join(dir, "cache"),
		DBPath:     filepath.Join(dir, "cache.db"),
		FFmpegPath: "ffmpeg",
	})
	if err != nil {
		t.Fatalf("mediacore.New failed: %v", err)
	}
	defer core.Close()

	// 5 qualifying plays -> not yet eligible; 6th qualifying play -> eligible.
	for i := 0; i < 5; i++ {
		elig, err := core.RecordPlayProgress("trk-ffi", 35_000, 180_000)
		if err != nil {
			t.Fatalf("RecordPlayProgress %d failed: %v", i, err)
		}
		if elig {
			t.Fatalf("expected not eligible on play %d", i+1)
		}
	}
	elig, err := core.RecordPlayProgress("trk-ffi", 35_000, 180_000)
	if err != nil {
		t.Fatalf("RecordPlayProgress 6th failed: %v", err)
	}
	if !elig {
		t.Fatalf("expected eligible on 6th qualifying play")
	}

	if err := core.UpdateQueue("cur", []QueueItem{{TrackID: "trk-ffi", IsLocal: false, CachePermitted: true}}); err != nil {
		t.Fatalf("UpdateQueue failed: %v", err)
	}
	stats, err := core.CacheStats()
	if err != nil {
		t.Fatalf("CacheStats failed: %v", err)
	}
	if stats.MaxBytes == 0 {
		t.Fatalf("expected non-zero maxBytes, got %+v", stats)
	}
	tel, err := core.Telemetry()
	if err != nil {
		t.Fatalf("Telemetry failed: %v", err)
	}
	if tel.PCMBufferCap == 0 {
		t.Fatalf("expected non-zero PCMBufferCap, got %+v", tel)
	}
	if err := core.ClearCache(); err != nil {
		t.Fatalf("ClearCache failed: %v", err)
	}
}
