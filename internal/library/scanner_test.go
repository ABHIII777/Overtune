package library_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"overtune/internal/library"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
)

func TestScannerAndArtworkCache(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not found in PATH")
	}

	db, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer db.Close()

	musicDir := t.TempDir()
	wavPath := filepath.Join(musicDir, "Midnight_Test.wav")
	gen := exec.Command(ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=220:duration=0.1",
		wavPath,
	)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate wav failed: %v (%s)", err, string(out))
	}

	repo := repositories.NewLibraryRepository(db)
	scanner := library.NewScanner(repo, "ffprobe")

	summary, err := scanner.ScanFolder(context.Background(), musicDir)
	if err != nil {
		t.Fatalf("ScanFolder failed: %v", err)
	}
	if summary.ScannedFiles != 1 || summary.AddedTracks != 1 {
		t.Fatalf("unexpected scan summary: %+v", summary)
	}

	tracks, err := repo.ListTracks(context.Background(), "local")
	if err != nil || len(tracks) != 1 {
		t.Fatalf("expected 1 local track, got %+v, err=%v", tracks, err)
	}

	resolved, err := repo.ResolveLocalPath(context.Background(), tracks[0].ID)
	if err != nil || resolved != wavPath {
		t.Fatalf("unexpected resolved path: %q, err=%v", resolved, err)
	}

	cache, err := library.NewArtworkCache(filepath.Join(t.TempDir(), "art"))
	if err != nil {
		t.Fatalf("NewArtworkCache failed: %v", err)
	}
	if _, err := cache.Put("alb-1", []byte("img-bytes")); err != nil {
		t.Fatalf("ArtworkCache.Put failed: %v", err)
	}
	data, ok := cache.Get("alb-1")
	if !ok || string(data) != "img-bytes" {
		t.Fatalf("unexpected artwork cache read: ok=%v data=%q", ok, string(data))
	}

	// Missing-file detection when file is removed.
	_ = os.Remove(wavPath)
	rescan, err := scanner.ScanFolder(context.Background(), musicDir)
	if err != nil {
		t.Fatalf("rescan failed: %v", err)
	}
	if rescan.MissingFiles != 1 {
		t.Fatalf("expected 1 missing file on rescan, got %d", rescan.MissingFiles)
	}
}
