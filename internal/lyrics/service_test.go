package lyrics

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"overtune/internal/storage"
)

func TestParseLRCAndSidecarCache(t *testing.T) {
	raw := "[00:12.50]First line\n[00:05.00]Intro line\n[invalid]ignored"
	lines := ParseLRC(raw)
	if len(lines) != 2 {
		t.Fatalf("expected 2 parsed lines, got %d", len(lines))
	}
	if lines[0].TimeMs != 5000 || lines[0].Text != "Intro line" {
		t.Fatalf("unexpected first line: %+v", lines[0])
	}
	if lines[1].TimeMs != 12500 {
		t.Fatalf("unexpected second timestamp: %d", lines[1].TimeMs)
	}

	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer db.Close()

	dir := t.TempDir()
	audioPath := filepath.Join(dir, "song.mp3")
	lrcPath := filepath.Join(dir, "song.lrc")
	if err := os.WriteFile(lrcPath, []byte(raw), 0o644); err != nil {
		t.Fatalf("write lrc failed: %v", err)
	}

	svc := NewService(db)
	res := svc.GetLyrics(context.Background(), "trk-lrc", audioPath)
	if !res.Available || !res.IsSynced || len(res.Lines) != 2 {
		t.Fatalf("expected synced lyrics from sidecar, got %+v", res)
	}

	// Second call hits SQLite cache even without localAudioPath.
	cached := svc.GetLyrics(context.Background(), "trk-lrc", "")
	if !cached.Available || len(cached.Lines) != 2 {
		t.Fatalf("expected cached lyrics, got %+v", cached)
	}

	missing := svc.GetLyrics(context.Background(), "missing-id", "")
	if missing.Available {
		t.Fatal("expected Available=false for missing track")
	}
}

func TestParseEnhancedLRCWordTimestamps(t *testing.T) {
	raw := "[00:10.00]<00:10.00>Hello <00:10.50>world <00:11.20>tonight\n[00:14.00]Plain line without words"
	lines := ParseLRC(raw)
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	if lines[0].Text != "Hello world tonight" || len(lines[0].Words) != 3 {
		t.Fatalf("expected 3 word timestamps on line 0, got %+v", lines[0])
	}
	if lines[0].Words[0].TimeMs != 10000 || lines[0].Words[0].EndTimeMs != 10500 {
		t.Fatalf("unexpected word 0 timing: %+v", lines[0].Words[0])
	}
	if lines[0].Words[2].EndTimeMs != 14000 {
		t.Fatalf("expected last word end time to match next line (14000), got %+v", lines[0].Words[2])
	}
	if len(lines[1].Words) != 0 {
		t.Fatalf("expected no fabricated word timestamps on plain synced line, got %+v", lines[1].Words)
	}
}
