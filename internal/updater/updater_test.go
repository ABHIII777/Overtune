package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestParseAndCompareSemVer(t *testing.T) {
	v1, err := ParseStableSemVer("0.1.0")
	if err != nil {
		t.Fatalf("ParseStableSemVer failed: %v", err)
	}
	v2, err := ParseStableSemVer("v0.2.0")
	if err != nil {
		t.Fatalf("ParseStableSemVer failed: %v", err)
	}
	if v2.Compare(v1) <= 0 {
		t.Fatalf("expected %s > %s", v2, v1)
	}
	if _, err := ParseStableSemVer("v0.2.0-beta.1"); err == nil {
		t.Fatal("expected prerelease semver to be rejected")
	}
}

func TestCheckForUpdatesIgnoresPrereleasesAndThrottles(t *testing.T) {
	arch := runtime.GOARCH
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		rels := []githubRelease{
			{
				TagName:    "v0.9.0-beta.1",
				Prerelease: true,
				Assets: []githubAsset{
					{Name: "Overtune-0.9.0-beta.1-" + arch + ".app.zip", BrowserDownloadURL: "https://example.com/beta.zip"},
					{Name: "checksums.txt", BrowserDownloadURL: "https://example.com/sum.txt"},
				},
			},
			{
				TagName: "v0.2.0",
				Name:    "Overtune 0.2.0",
				Body:    "Stable release notes",
				HTMLURL: "https://github.com/ABHIII777/Overtune/releases/tag/v0.2.0",
				Assets: []githubAsset{
					{Name: "Overtune-0.2.0-" + arch + ".app.zip", Size: 1234, BrowserDownloadURL: "https://example.com/stable.zip"},
					{Name: "checksums.txt", Size: 100, BrowserDownloadURL: "https://example.com/sum.txt"},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(rels)
	}))
	defer srv.Close()

	now := time.Unix(1700000000, 0)
	svc := NewService(Config{
		CurrentVersion: "0.1.0",
		ReleasesAPIURL: srv.URL,
		CacheDir:       t.TempDir(),
	})
	svc.nowFn = func() time.Time { return now }

	st := svc.CheckForUpdates(context.Background(), false)
	if st.Phase != PhaseAvailable || st.LatestVersion != "0.2.0" {
		t.Fatalf("expected stable v0.2.0 available (ignoring beta), got %+v", st)
	}
	if calls != 1 {
		t.Fatalf("expected 1 API call, got %d", calls)
	}

	// Within 12h, non-forced check should be throttled.
	st2 := svc.CheckForUpdates(context.Background(), false)
	if calls != 1 || st2.LatestVersion != "0.2.0" {
		t.Fatalf("expected throttled check without extra HTTP call, calls=%d", calls)
	}

	// Forced check bypasses throttle.
	_ = svc.CheckForUpdates(context.Background(), true)
	if calls != 2 {
		t.Fatalf("expected forced check to hit API, calls=%d", calls)
	}
}

func TestDownloadUpdateRejectsChecksumMismatch(t *testing.T) {
	arch := runtime.GOARCH
	assetName := "Overtune-0.2.0-" + arch + ".app.zip"
	payload := []byte("corrupted-zip-bytes")

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases":
			_ = json.NewEncoder(w).Encode([]githubRelease{{
				TagName: "v0.2.0",
				Assets: []githubAsset{
					{Name: assetName, Size: int64(len(payload)), BrowserDownloadURL: srv.URL + "/asset.zip"},
					{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/checksums.txt"},
				},
			}})
		case "/asset.zip":
			_, _ = w.Write(payload)
		case "/checksums.txt":
			wrongHash := sha256.Sum256([]byte("expected-different-bytes"))
			_, _ = w.Write([]byte(hex.EncodeToString(wrongHash[:]) + "  " + assetName + "\n"))
		}
	}))
	defer srv.Close()

	svc := NewService(Config{
		CurrentVersion: "0.1.0",
		ReleasesAPIURL: srv.URL + "/releases",
		CacheDir:       t.TempDir(),
	})

	st := svc.CheckForUpdates(context.Background(), true)
	if st.Phase != PhaseAvailable {
		t.Fatalf("expected PhaseAvailable, got %+v", st)
	}
	st, err := svc.DownloadUpdate(context.Background())
	if err == nil || st.Phase != PhaseError {
		t.Fatalf("expected checksum mismatch error, got st=%+v err=%v", st, err)
	}
}

func TestDetectAppBundleAndSwapScript(t *testing.T) {
	tmp := t.TempDir()
	targetApp := filepath.Join(tmp, "Overtune.app")
	exePath := filepath.Join(targetApp, "Contents", "MacOS", "overtune")
	if err := os.MkdirAll(filepath.Dir(exePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exePath, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	svc := NewService(Config{CurrentVersion: "0.1.0", CacheDir: tmp})
	svc.exePathFn = func() (string, error) { return exePath, nil }

	gotBundle, ok := svc.detectAppBundlePath()
	if !ok || gotBundle != targetApp {
		t.Fatalf("expected bundle %q, got %q (ok=%v)", targetApp, gotBundle, ok)
	}

	scriptPath := filepath.Join(tmp, "swap.sh")
	stagedApp := filepath.Join(tmp, "staged", "Overtune.app")
	if err := writeSwapScript(scriptPath, 12345, stagedApp, targetApp); err != nil {
		t.Fatalf("writeSwapScript failed: %v", err)
	}
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("expected non-empty swap script")
	}
}
