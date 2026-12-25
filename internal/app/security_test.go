package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"overtune/internal/audio"
	"overtune/internal/storage"
)

func TestSecurityInputValidationAndPermissions(t *testing.T) {
	// 1. Audio source validation blocks dangerous protocols & argument injection.
	badSources := []string{
		"",
		"   ",
		"file:///etc/passwd",
		"concat:/tmp/a|/tmp/b",
		"lavfi:sine",
		"subfile,,start,0,,:/etc/passwd",
		"-protocol_whitelist",
		"https://example.com/audio\r\nInjected: 1",
	}
	for _, src := range badSources {
		if _, _, err := audio.ValidateSource(src); err == nil {
			t.Errorf("ValidateSource(%q) unexpectedly succeeded", src)
		}
	}

	if _, isRemote, err := audio.ValidateSource("https://music.example.com/stream.m4a"); err != nil || !isRemote {
		t.Errorf("expected valid https URL to pass, got isRemote=%v err=%v", isRemote, err)
	}

	// 2. Local folder scanner rejects system directories.
	svc := newServiceWithDeps(nil, nil, nil, ":memory:", nil, nil)
	defer svc.Shutdown()
	for _, sysDir := range []string{"/", "/System", "/etc"} {
		if _, err := svc.ScanLocalFolder(context.Background(), sysDir); err == nil {
			t.Errorf("ScanLocalFolder(%q) should have been rejected", sysDir)
		}
	}

	// 3. Streaming cookie validation rejects control chars, quotes, and oversized payloads.
	if _, err := svc.SetStreamingAuth(context.Background(), "bad\ncookie"); err == nil {
		t.Errorf("expected newline cookie to be rejected")
	}
	if _, err := svc.SetStreamingAuth(context.Background(), `bad"cookie`); err == nil {
		t.Errorf("expected quote cookie to be rejected")
	}
	if _, err := svc.SetStreamingAuth(context.Background(), strings.Repeat("a", 20000)); err == nil {
		t.Errorf("expected oversized cookie to be rejected")
	}

	// 4. SQLite file permissions are restricted to owner-only (0600).
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "secure", "overtune.db")
	db, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	_ = db.Close()

	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("stat db: %v", err)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		t.Errorf("expected DB permissions to have no group/other access, got %o", perm)
	}
}
