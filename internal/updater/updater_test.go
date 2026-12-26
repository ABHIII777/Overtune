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

	"overtune/internal/storage"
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

type fakeNativeNotifier struct {
	authorized    bool
	requestResult bool
	reqCount      int
	sent          []string
	sendErr       error
}

func (f *fakeNativeNotifier) CheckAuthorization() (bool, error) {
	return f.authorized, nil
}

func (f *fakeNativeNotifier) RequestAuthorization() (bool, error) {
	f.reqCount++
	f.authorized = f.requestResult
	return f.requestResult, nil
}

func (f *fakeNativeNotifier) Send(title, subtitle, body, version string) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, version+":"+title)
	return nil
}

func TestNotificationLifecycleDismissDeferAndPersist(t *testing.T) {
	arch := runtime.GOARCH
	var latestTag = "v0.2.0"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]githubRelease{{
			TagName: latestTag,
			Name:    "Overtune " + latestTag,
			Body:    "<b>What's new</b>\nFaster playback",
			HTMLURL: "https://github.com/ABHIII777/Overtune/releases/tag/" + latestTag,
			Assets: []githubAsset{
				{Name: "Overtune-" + latestTag[1:] + "-" + arch + ".app.zip", Size: 512, BrowserDownloadURL: "https://example.com/a.zip"},
				{Name: "checksums.txt", Size: 64, BrowserDownloadURL: "https://example.com/sum.txt"},
			},
		}})
	}))
	defer srv.Close()

	dbPath := filepath.Join(t.TempDir(), "updater.db")
	db, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	now := time.Unix(1700000000, 0)
	native := &fakeNativeNotifier{requestResult: true}
	svc := NewService(Config{
		CurrentVersion: "0.1.0",
		ReleasesAPIURL: srv.URL,
		CacheDir:       t.TempDir(),
		DB:             db,
		NativeNotifier: native,
	})
	svc.nowFn = func() time.Time { return now }

	// 1. First detection -> shows in-app notification, requests native permission once, sends native once.
	svc.CheckForUpdates(context.Background(), true)
	ns := svc.NotificationState()
	if !ns.ShowInApp || ns.ReleaseVersion != "0.2.0" {
		t.Fatalf("expected ShowInApp=true for 0.2.0, got %+v", ns)
	}
	if ns.ReleaseNotes != "What's new\nFaster playback" {
		t.Fatalf("expected sanitized HTML-free release notes, got %q", ns.ReleaseNotes)
	}
	if native.reqCount != 1 || len(native.sent) != 1 {
		t.Fatalf("expected 1 permission request and 1 native send, got req=%d sent=%v", native.reqCount, native.sent)
	}

	// 2. Repeated check for same release -> does NOT re-send native notification.
	svc.CheckForUpdates(context.Background(), true)
	if len(native.sent) != 1 {
		t.Fatalf("expected duplicate native notification to be suppressed, got %v", native.sent)
	}

	// 3. Remind Me Later -> hides for 24h, then reappears after 24h.
	ns = svc.RemindMeLater(context.Background())
	if ns.ShowInApp {
		t.Fatal("expected ShowInApp=false after RemindMeLater")
	}
	now = now.Add(23 * time.Hour)
	if svc.NotificationState().ShowInApp {
		t.Fatal("expected ShowInApp=false before 24h reminder expires")
	}
	now = now.Add(2 * time.Hour)
	if !svc.NotificationState().ShowInApp {
		t.Fatal("expected ShowInApp=true after 24h reminder expires")
	}

	// 4. Dismiss -> persists across DB restart for 0.2.0, then notifies again for 0.3.0.
	ns = svc.DismissNotification(context.Background())
	if ns.ShowInApp || ns.DismissedVersion != "0.2.0" {
		t.Fatalf("expected dismissed 0.2.0, got %+v", ns)
	}

	svc2 := NewService(Config{
		CurrentVersion: "0.1.0",
		ReleasesAPIURL: srv.URL,
		CacheDir:       t.TempDir(),
		DB:             db,
		NativeNotifier: native,
	})
	svc2.nowFn = func() time.Time { return now }
	svc2.CheckForUpdates(context.Background(), true)
	if svc2.NotificationState().ShowInApp {
		t.Fatal("expected dismissed 0.2.0 to stay hidden after restart")
	}

	latestTag = "v0.3.0"
	svc2.CheckForUpdates(context.Background(), true)
	ns2 := svc2.NotificationState()
	if !ns2.ShowInApp || ns2.ReleaseVersion != "0.3.0" {
		t.Fatalf("expected newer 0.3.0 to trigger notification, got %+v", ns2)
	}
	if len(native.sent) != 2 {
		t.Fatalf("expected native notification for new 0.3.0, got %v", native.sent)
	}
}

func TestDeniedNativePermissionDoesNotBlockInAppAndNeverReprompts(t *testing.T) {
	arch := runtime.GOARCH
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]githubRelease{{
			TagName: "v0.2.0",
			Assets: []githubAsset{
				{Name: "Overtune-0.2.0-" + arch + ".app.zip", Size: 512, BrowserDownloadURL: "https://example.com/a.zip"},
				{Name: "checksums.txt", Size: 64, BrowserDownloadURL: "https://example.com/sum.txt"},
			},
		}})
	}))
	defer srv.Close()

	native := &fakeNativeNotifier{requestResult: false}
	svc := NewService(Config{
		CurrentVersion: "0.1.0",
		ReleasesAPIURL: srv.URL,
		CacheDir:       t.TempDir(),
		NativeNotifier: native,
	})

	svc.CheckForUpdates(context.Background(), true)
	svc.CheckForUpdates(context.Background(), true)
	ns := svc.NotificationState()
	if !ns.ShowInApp {
		t.Fatal("in-app notification must still show when native permission is denied")
	}
	if ns.Preferences.NativePermission != PermissionDenied {
		t.Fatalf("expected PermissionDenied, got %s", ns.Preferences.NativePermission)
	}
	if native.reqCount != 1 {
		t.Fatalf("expected permission to be requested at most once, got %d", native.reqCount)
	}

	// Disabling in-app does not disable native preference.
	ns, err := svc.SetNotificationPrefs(context.Background(), false, true)
	if err != nil {
		t.Fatal(err)
	}
	if ns.ShowInApp || !ns.Preferences.NativeEnabled || ns.Preferences.InAppEnabled {
		t.Fatalf("unexpected prefs state: %+v", ns)
	}
}
