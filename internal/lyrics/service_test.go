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

func TestParseEnhancedLRCEdgeCases(t *testing.T) {
	raw := "[00:10.00]Lead <00:10.50>in <00:11.00><00:11.50>end\n[00:12.00][00:22.00]Chorus"
	lines := ParseLRC(raw)
	if len(lines) != 3 {
		t.Fatalf("expected 3 parsed lines (repeated timestamp expanded), got %d: %+v", len(lines), lines)
	}
	if lines[0].Text != "Lead in end" {
		t.Fatalf("unexpected enhanced text: %q", lines[0].Text)
	}
	if len(lines[0].Words) != 3 {
		t.Fatalf("expected 3 words, got %+v", lines[0].Words)
	}
	if lines[0].Words[0].TimeMs != 10000 || lines[0].Words[0].EndTimeMs != 10500 {
		t.Fatalf("leading word timing wrong: %+v", lines[0].Words[0])
	}
	if lines[0].Words[1].EndTimeMs != 11000 {
		t.Fatalf("empty trailing timestamp should close previous word: %+v", lines[0].Words[1])
	}
	if lines[1].TimeMs != 12000 || lines[2].TimeMs != 22000 || lines[2].Text != "Chorus" {
		t.Fatalf("repeated line timestamps not preserved: %+v %+v", lines[1], lines[2])
	}
	if len(lines[1].Words) != 0 {
		t.Fatalf("plain repeated line should not fabricate word timing: %+v", lines[1].Words)
	}
}

func TestAllZeroTimestampsRejectedAsSynced(t *testing.T) {
	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer db.Close()

	svc := NewService(db)
	allZero := "[00:00.00]Line one\n[00:00.00]Line two"
	if HasUsableSync(ParseLRC(allZero)) {
		t.Fatal("expected all-zero timestamps to be rejected as synced")
	}
	_ = svc.SaveCache(context.Background(), LyricsResult{
		TrackID:     "trk-zero",
		PlainLyrics: "Line one\nLine two",
		Source:      "youtube-music-synced",
		Available:   true,
	}, allZero)

	got := svc.GetLyrics(context.Background(), "trk-zero", "")
	if !got.Available || got.IsSynced || len(got.Lines) != 0 {
		t.Fatalf("expected all-zero cached LRC to fall back to plain lyrics, got %+v", got)
	}
}
