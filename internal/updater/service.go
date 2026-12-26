package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	DefaultReleasesAPIURL = "https://api.github.com/repos/ABHIII777/Overtune/releases"
	CheckThrottle         = 12 * time.Hour
	expectedBundleID      = "com.overtune.player"
)

// UpdatePhase describes the current updater lifecycle state.
type UpdatePhase string

const (
	PhaseIdle       UpdatePhase = "idle"
	PhaseChecking   UpdatePhase = "checking"
	PhaseUpToDate   UpdatePhase = "up_to_date"
	PhaseAvailable  UpdatePhase = "available"
	PhaseDownloading UpdatePhase = "downloading"
	PhaseVerifying  UpdatePhase = "verifying"
	PhaseReady      UpdatePhase = "ready"
	PhaseInstalling UpdatePhase = "installing"
	PhaseError      UpdatePhase = "error"
)

// UpdateStatus is exposed to the frontend and emitted via "updater:status".
type UpdateStatus struct {
	Phase           UpdatePhase `json:"phase"`
	CurrentVersion  string      `json:"currentVersion"`
	LatestVersion   string      `json:"latestVersion"`
	ReleaseTitle    string      `json:"releaseTitle"`
	ReleaseNotes    string      `json:"releaseNotes"`
	ReleaseURL      string      `json:"releaseUrl"`
	AssetName       string      `json:"assetName"`
	AssetSize       int64       `json:"assetSize"`
	DownloadedBytes int64       `json:"downloadedBytes"`
	TotalBytes      int64       `json:"totalBytes"`
	ProgressPct     int         `json:"progressPct"`
	LastCheckedAt   int64       `json:"lastCheckedAt"`
	CanAutoInstall  bool        `json:"canAutoInstall"`
	Error           string      `json:"error,omitempty"`
}

type githubRelease struct {
	TagName    string        `json:"tag_name"`
	Name       string        `json:"name"`
	Body       string        `json:"body"`
	HTMLURL    string        `json:"html_url"`
	Draft      bool          `json:"draft"`
	Prerelease bool          `json:"prerelease"`
	Assets     []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// NativeNotifier abstracts macOS Notification Center delivery and permissions.
type NativeNotifier interface {
	CheckAuthorization() (bool, error)
	RequestAuthorization() (bool, error)
	Send(title, subtitle, body, version string) error
}

// Service manages stable release discovery, integrity verification, and atomic macOS bundle swaps.
type Service struct {
	mu             sync.Mutex
	currentVersion string
	apiURL         string
	cacheDir       string
	httpClient     *http.Client
	onStatus       func(UpdateStatus)
	onNotify       func(NotificationState)
	onQuit         func()
	exePathFn      func() (string, error)
	nowFn          func() time.Time
	store          *notificationStore
	notifier       NativeNotifier

	status         UpdateStatus
	notifRow       persistedNotificationRow
	lastChecked    time.Time
	archiveURL     string
	checksumsURL   string
	stagedAppPath  string
}

// Config configures an updater Service.
type Config struct {
	CurrentVersion string
	ReleasesAPIURL string
	CacheDir       string
	DB             *sql.DB
	HTTPClient     *http.Client
	NativeNotifier NativeNotifier
	OnStatus       func(UpdateStatus)
	OnNotification func(NotificationState)
	OnQuit         func()
}

// NewService constructs a new updater Service.
func NewService(cfg Config) *Service {
	apiURL := strings.TrimSpace(cfg.ReleasesAPIURL)
	if apiURL == "" {
		apiURL = DefaultReleasesAPIURL
	}
	cacheDir := strings.TrimSpace(cfg.CacheDir)
	if cacheDir == "" {
		if base, err := os.UserCacheDir(); err == nil {
			cacheDir = filepath.Join(base, "Overtune", "updates")
		} else {
			cacheDir = filepath.Join(os.TempDir(), "overtune-updates")
		}
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	ver := strings.TrimPrefix(strings.TrimSpace(cfg.CurrentVersion), "v")
	if ver == "" {
		ver = "0.1.0"
	}

	s := &Service{
		currentVersion: ver,
		apiURL:         apiURL,
		cacheDir:       cacheDir,
		httpClient:     hc,
		onStatus:       cfg.OnStatus,
		onNotify:       cfg.OnNotification,
		onQuit:         cfg.OnQuit,
		exePathFn:      os.Executable,
		nowFn:          time.Now,
		store:          newNotificationStore(cfg.DB),
		notifier:       cfg.NativeNotifier,
	}
	s.notifRow = s.store.load(context.Background())
	_, canInstall := s.detectAppBundlePath()
	s.status = UpdateStatus{
		Phase:          PhaseIdle,
		CurrentVersion: ver,
		CanAutoInstall: canInstall,
	}
	return s
}

// SetNotificationCallbacks wires frontend status, notification, and quit handlers.
func (s *Service) SetNotificationCallbacks(onStatus func(UpdateStatus), onNotify func(NotificationState), onQuit func()) {
	s.mu.Lock()
	if onStatus != nil {
		s.onStatus = onStatus
	}
	if onNotify != nil {
		s.onNotify = onNotify
	}
	if onQuit != nil {
		s.onQuit = onQuit
	}
	s.mu.Unlock()
}

// SetNativeNotifier attaches the native macOS notification adapter.
func (s *Service) SetNativeNotifier(n NativeNotifier) {
	s.mu.Lock()
	s.notifier = n
	s.mu.Unlock()
}

// SetQuitHandler registers the callback used to quit the running app before swapping the bundle.
func (s *Service) SetQuitHandler(fn func()) {
	s.mu.Lock()
	s.onQuit = fn
	s.mu.Unlock()
}

// Status returns a snapshot of the current update status.
func (s *Service) Status() UpdateStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Service) setStatusLocked(st UpdateStatus) UpdateStatus {
	prevPhase := s.status.Phase
	_, canInstall := s.detectAppBundlePath()
	st.CurrentVersion = s.currentVersion
	st.CanAutoInstall = canInstall
	s.status = st
	cb := s.onStatus
	if cb != nil {
		go cb(st)
	}
	if prevPhase != st.Phase && st.Phase != PhaseAvailable {
		s.emitNotificationLocked()
	}
	return st
}

// CheckForUpdates checks GitHub Releases for a newer stable release.
// When force is false, checks are throttled to once per CheckThrottle (12 hours).
func (s *Service) CheckForUpdates(ctx context.Context, force bool) UpdateStatus {
	s.mu.Lock()
	if !force && !s.lastChecked.IsZero() && s.nowFn().Sub(s.lastChecked) < CheckThrottle {
		snap := s.status
		s.mu.Unlock()
		return snap
	}
	if s.status.Phase == PhaseDownloading || s.status.Phase == PhaseVerifying || s.status.Phase == PhaseInstalling {
		snap := s.status
		s.mu.Unlock()
		return snap
	}
	st := s.status
	st.Phase = PhaseChecking
	st.Error = ""
	s.setStatusLocked(st)
	s.mu.Unlock()

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, s.apiURL, nil)
	if err != nil {
		return s.failCheck(err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Overtune-Updater/"+s.currentVersion)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return s.failCheck(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return s.failCheck(fmt.Errorf("GitHub releases returned HTTP %d", resp.StatusCode))
	}

	var releases []githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&releases); err != nil {
		return s.failCheck(err)
	}

	currSV, err := ParseStableSemVer(s.currentVersion)
	if err != nil {
		return s.failCheck(err)
	}

	bestVer := currSV
	var bestRel *githubRelease
	var bestArchive *githubAsset
	var bestChecksums *githubAsset

	for i := range releases {
		rel := &releases[i]
		if rel.Draft || rel.Prerelease {
			continue
		}
		sv, err := ParseStableSemVer(rel.TagName)
		if err != nil || sv.Compare(bestVer) <= 0 {
			continue
		}
		archAsset, sumAsset := selectReleaseAssets(rel.Assets, runtime.GOARCH)
		if archAsset == nil || sumAsset == nil {
			continue
		}
		bestVer = sv
		bestRel = rel
		bestArchive = archAsset
		bestChecksums = sumAsset
	}

	now := s.nowFn()
	s.mu.Lock()
	s.lastChecked = now

	if bestRel == nil {
		s.archiveURL = ""
		s.checksumsURL = ""
		s.stagedAppPath = ""
		st := s.setStatusLocked(UpdateStatus{
			Phase:         PhaseUpToDate,
			LastCheckedAt: now.Unix(),
		})
		s.mu.Unlock()
		return st
	}

	s.archiveURL = bestArchive.BrowserDownloadURL
	s.checksumsURL = bestChecksums.BrowserDownloadURL
	s.stagedAppPath = ""

	title := strings.TrimSpace(bestRel.Name)
	if title == "" {
		title = "Overtune v" + bestVer.String()
	}
	notes := sanitizeReleaseNotes(bestRel.Body)

	st = s.setStatusLocked(UpdateStatus{
		Phase:         PhaseAvailable,
		LatestVersion: bestVer.String(),
		ReleaseTitle:  title,
		ReleaseNotes:  notes,
		ReleaseURL:    bestRel.HTMLURL,
		AssetName:     bestArchive.Name,
		AssetSize:     bestArchive.Size,
		TotalBytes:    bestArchive.Size,
		LastCheckedAt: now.Unix(),
	})
	s.mu.Unlock()

	s.handleDetectedRelease(ctx, bestVer.String(), title, notes, now)
	return st
}

func (s *Service) failCheck(err error) UpdateStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.status
	st.Phase = PhaseError
	st.Error = err.Error()
	return s.setStatusLocked(st)
}

func selectReleaseAssets(assets []githubAsset, arch string) (*githubAsset, *githubAsset) {
	var archive, checksums *githubAsset
	archLower := strings.ToLower(arch)
	for i := range assets {
		a := &assets[i]
		name := strings.ToLower(a.Name)
		if name == "checksums.txt" || strings.HasSuffix(name, "checksums.txt") {
			checksums = a
			continue
		}
		if strings.HasSuffix(name, ".app.zip") && strings.Contains(name, archLower) {
			archive = a
		}
	}
	if archive == nil {
		for i := range assets {
			a := &assets[i]
			name := strings.ToLower(a.Name)
			if strings.HasSuffix(name, ".app.zip") && strings.Contains(name, "universal") {
				archive = a
				break
			}
		}
	}
	return archive, checksums
}

// DownloadUpdate downloads the available release archive, verifies its SHA-256
// checksum and bundle signature, and stages the extracted Overtune.app.
func (s *Service) DownloadUpdate(ctx context.Context) (UpdateStatus, error) {
	s.mu.Lock()
	if s.status.Phase != PhaseAvailable && s.status.Phase != PhaseError {
		snap := s.status
		s.mu.Unlock()
		return snap, nil
	}
	archiveURL := s.archiveURL
	checksumsURL := s.checksumsURL
	assetName := s.status.AssetName
	latestVer := s.status.LatestVersion
	totalBytes := s.status.AssetSize
	if archiveURL == "" || checksumsURL == "" || assetName == "" || latestVer == "" {
		s.mu.Unlock()
		return s.Status(), errors.New("no downloadable update available")
	}
	st := s.status
	st.Phase = PhaseDownloading
	st.DownloadedBytes = 0
	st.TotalBytes = totalBytes
	st.ProgressPct = 0
	st.Error = ""
	s.setStatusLocked(st)
	s.mu.Unlock()

	workDir := filepath.Join(s.cacheDir, latestVer)
	_ = os.RemoveAll(workDir)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return s.failDownload(err), err
	}

	checksumsBytes, err := s.fetchBytes(ctx, checksumsURL, 1<<20)
	if err != nil {
		return s.failDownload(fmt.Errorf("download checksums: %w", err)), err
	}
	expectedHash, err := parseChecksumForAsset(string(checksumsBytes), assetName)
	if err != nil {
		return s.failDownload(err), err
	}

	archivePath := filepath.Join(workDir, filepath.Base(assetName))
	if err := s.downloadFileWithProgress(ctx, archiveURL, archivePath, totalBytes); err != nil {
		return s.failDownload(fmt.Errorf("download update: %w", err)), err
	}

	s.mu.Lock()
	st = s.status
	st.Phase = PhaseVerifying
	st.ProgressPct = 100
	s.setStatusLocked(st)
	s.mu.Unlock()

	actualHash, err := sha256File(archivePath)
	if err != nil {
		return s.failDownload(err), err
	}
	if !strings.EqualFold(actualHash, expectedHash) {
		err = fmt.Errorf("checksum mismatch: expected %s, got %s", expectedHash, actualHash)
		return s.failDownload(err), err
	}

	stageDir := filepath.Join(workDir, "staged")
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return s.failDownload(err), err
	}
	if out, err := exec.CommandContext(ctx, "ditto", "-xk", archivePath, stageDir).CombinedOutput(); err != nil {
		return s.failDownload(fmt.Errorf("extract update: %w (%s)", err, strings.TrimSpace(string(out)))), err
	}

	stagedApp, err := findAppBundle(stageDir)
	if err != nil {
		return s.failDownload(err), err
	}
	if err := verifyStagedBundle(ctx, stagedApp); err != nil {
		return s.failDownload(err), err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.stagedAppPath = stagedApp
	st = s.status
	st.Phase = PhaseReady
	st.ProgressPct = 100
	st.Error = ""
	return s.setStatusLocked(st), nil
}

func (s *Service) failDownload(err error) UpdateStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.status
	st.Phase = PhaseError
	st.Error = err.Error()
	return s.setStatusLocked(st)
}

func (s *Service) fetchBytes(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Overtune-Updater/"+s.currentVersion)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d fetching %s", resp.StatusCode, rawURL)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

func (s *Service) downloadFileWithProgress(ctx context.Context, rawURL, destPath string, expectedTotal int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Overtune-Updater/"+s.currentVersion)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d downloading %s", resp.StatusCode, rawURL)
	}

	total := resp.ContentLength
	if total <= 0 {
		total = expectedTotal
	}

	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 64*1024)
	var downloaded int64
	lastEmit := time.Now()
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				return wErr
			}
			downloaded += int64(n)
			if time.Since(lastEmit) >= 120*time.Millisecond {
				lastEmit = time.Now()
				s.updateProgress(downloaded, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	s.updateProgress(downloaded, total)
	return nil
}

func (s *Service) updateProgress(downloaded, total int64) {
	pct := 0
	if total > 0 {
		pct = int((downloaded * 100) / total)
		if pct > 99 {
			pct = 99
		}
	}
	s.mu.Lock()
	st := s.status
	st.DownloadedBytes = downloaded
	st.TotalBytes = total
	st.ProgressPct = pct
	s.setStatusLocked(st)
	s.mu.Unlock()
}

func parseChecksumForAsset(content, assetName string) (string, error) {
	target := filepath.Base(assetName)
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		hash := strings.TrimSpace(fields[0])
		file := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		if filepath.Base(file) == target && len(hash) == 64 {
			return hash, nil
		}
	}
	return "", fmt.Errorf("checksums.txt missing SHA-256 entry for %s", target)
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func findAppBundle(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return "", errors.New("extracted update archive does not contain an .app bundle")
}

func verifyStagedBundle(ctx context.Context, appPath string) error {
	plistPath := filepath.Join(appPath, "Contents", "Info.plist")
	raw, err := os.ReadFile(plistPath)
	if err != nil {
		return fmt.Errorf("staged bundle missing Info.plist: %w", err)
	}
	if !strings.Contains(string(raw), expectedBundleID) {
		return fmt.Errorf("staged bundle identifier mismatch (expected %s)", expectedBundleID)
	}
	if out, err := exec.CommandContext(ctx, "codesign", "--verify", "--deep", "--strict", appPath).CombinedOutput(); err != nil {
		return fmt.Errorf("staged bundle signature verification failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// InstallStagedUpdate atomically swaps the staged Overtune.app into the active
// application bundle path after the current process exits, then relaunches.
func (s *Service) InstallStagedUpdate() error {
	s.mu.Lock()
	staged := s.stagedAppPath
	if s.status.Phase != PhaseReady || staged == "" {
		s.mu.Unlock()
		return errors.New("no verified update is staged")
	}
	targetApp, ok := s.detectAppBundlePath()
	if !ok {
		s.mu.Unlock()
		return errors.New("in-app installation requires running from a packaged Overtune.app bundle")
	}
	st := s.status
	st.Phase = PhaseInstalling
	s.setStatusLocked(st)
	// Clear pending notification suppression/deferral so the next release notifies cleanly.
	s.notifRow.releaseVersion = ""
	s.notifRow.deferredUntil = 0
	s.notifRow.dismissedVersion = ""
	s.notifRow.nativeNotifiedVersion = ""
	_ = s.store.save(context.Background(), s.notifRow, s.nowFn().Unix())
	s.emitNotificationLocked()
	quitFn := s.onQuit
	s.mu.Unlock()

	scriptPath := filepath.Join(filepath.Dir(staged), "apply_update.sh")
	if err := writeSwapScript(scriptPath, os.Getpid(), staged, targetApp); err != nil {
		return err
	}

	cmd := exec.Command("/bin/sh", scriptPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("launch updater helper: %w", err)
	}
	if quitFn != nil {
		quitFn()
	}
	return nil
}

func (s *Service) detectAppBundlePath() (string, bool) {
	if s.exePathFn == nil {
		return "", false
	}
	exe, err := s.exePathFn()
	if err != nil {
		return "", false
	}
	// Expected layout: /Applications/Overtune.app/Contents/MacOS/overtune
	macosDir := filepath.Dir(exe)
	contentsDir := filepath.Dir(macosDir)
	bundleDir := filepath.Dir(contentsDir)
	if filepath.Base(macosDir) == "MacOS" && filepath.Base(contentsDir) == "Contents" && strings.HasSuffix(bundleDir, ".app") {
		return bundleDir, true
	}
	return "", false
}

func writeSwapScript(scriptPath string, pid int, stagedApp, targetApp string) error {
	bakApp := targetApp + ".bak"
	script := fmt.Sprintf(`#!/bin/sh
set -e
PID=%d
TARGET=%s
STAGED=%s
BAK=%s

# Wait up to 15s for the current process to exit cleanly.
i=0
while kill -0 "$PID" 2>/dev/null; do
  i=$((i + 1))
  if [ "$i" -ge 150 ]; then
    exit 1
  fi
  sleep 0.1
done

rm -rf "$BAK"
mv "$TARGET" "$BAK"
if ! mv "$STAGED" "$TARGET"; then
  mv "$BAK" "$TARGET" || true
  exit 1
fi
rm -rf "$BAK"
open -n "$TARGET"
`, pid, shellQuote(targetApp), shellQuote(stagedApp), shellQuote(bakApp))
	return os.WriteFile(scriptPath, []byte(script), 0o700)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func sanitizeReleaseNotes(raw string) string {
	cleaned := htmlTagRe.ReplaceAllString(raw, "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")
	cleaned = strings.TrimSpace(cleaned)
	if len(cleaned) > 1200 {
		cleaned = strings.TrimSpace(cleaned[:1200]) + "..."
	}
	return cleaned
}

// NotificationState returns the authoritative update notification state.
func (s *Service) NotificationState() NotificationState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buildNotificationStateLocked()
}

func (s *Service) buildNotificationStateLocked() NotificationState {
	nowUnix := s.nowFn().Unix()
	st := s.status
	row := s.notifRow

	showInApp := false
	hasUpdate := st.LatestVersion != "" &&
		(st.Phase == PhaseAvailable ||
			st.Phase == PhaseDownloading ||
			st.Phase == PhaseVerifying ||
			st.Phase == PhaseReady ||
			(st.Phase == PhaseError && st.LatestVersion != ""))
	if hasUpdate && row.inAppEnabled {
		activeTransfer := st.Phase == PhaseDownloading || st.Phase == PhaseVerifying || st.Phase == PhaseReady
		notDismissed := row.dismissedVersion != st.LatestVersion
		notDeferred := nowUnix >= row.deferredUntil
		if activeTransfer || (notDismissed && notDeferred) {
			showInApp = true
		}
	}

	return NotificationState{
		ShowInApp:             showInApp,
		ReleaseVersion:        st.LatestVersion,
		CurrentVersion:        s.currentVersion,
		ReleaseTitle:          st.ReleaseTitle,
		ReleaseNotes:          st.ReleaseNotes,
		ReleaseURL:            st.ReleaseURL,
		FirstDetectedAt:       row.firstDetectedAt,
		LastNotifiedAt:        row.lastNotifiedAt,
		DeferredUntil:         row.deferredUntil,
		DismissedVersion:      row.dismissedVersion,
		NativeNotifiedVersion: row.nativeNotifiedVersion,
		Preferences: NotificationPreferences{
			InAppEnabled:     row.inAppEnabled,
			NativeEnabled:    row.nativeEnabled,
			NativePermission: row.nativePermission,
		},
	}
}

func (s *Service) emitNotificationLocked() NotificationState {
	ns := s.buildNotificationStateLocked()
	if cb := s.onNotify; cb != nil {
		go cb(ns)
	}
	return ns
}

func (s *Service) handleDetectedRelease(ctx context.Context, version, title, notes string, now time.Time) {
	nowUnix := now.Unix()
	s.mu.Lock()
	if s.notifRow.releaseVersion != version {
		s.notifRow.releaseVersion = version
		s.notifRow.firstDetectedAt = nowUnix
		// A genuinely new release clears any prior 24h deferral.
		s.notifRow.deferredUntil = 0
	}
	shouldCheckNative := s.notifRow.nativeEnabled &&
		s.notifRow.dismissedVersion != version &&
		nowUnix >= s.notifRow.deferredUntil &&
		s.notifRow.nativeNotifiedVersion != version
	notifier := s.notifier
	perm := s.notifRow.nativePermission
	_ = s.store.save(ctx, s.notifRow, nowUnix)
	s.emitNotificationLocked()
	s.mu.Unlock()

	if !shouldCheckNative || notifier == nil {
		return
	}

	authorized, err := notifier.CheckAuthorization()
	if err == nil && authorized {
		perm = PermissionGranted
	} else if perm == PermissionNotRequested {
		// Request native notification permission at most once.
		reqGranted, reqErr := notifier.RequestAuthorization()
		if reqErr == nil && reqGranted {
			perm = PermissionGranted
			authorized = true
		} else {
			perm = PermissionDenied
			authorized = false
		}
	} else {
		if err == nil && !authorized && perm == PermissionGranted {
			// User revoked permission in macOS System Settings.
			perm = PermissionDenied
		}
		authorized = false
	}

	s.mu.Lock()
	s.notifRow.nativePermission = perm
	if authorized && s.notifRow.nativeNotifiedVersion != version {
		body := fmt.Sprintf("Overtune v%s is ready to install.", version)
		if notes != "" {
			firstLine := strings.SplitN(notes, "\n", 2)[0]
			if len(firstLine) > 120 {
				firstLine = firstLine[:120] + "..."
			}
			body = firstLine
		}
		if sendErr := notifier.Send("Overtune Update Available", title, body, version); sendErr == nil {
			s.notifRow.nativeNotifiedVersion = version
			s.notifRow.lastNotifiedAt = nowUnix
		}
	}
	_ = s.store.save(ctx, s.notifRow, nowUnix)
	s.emitNotificationLocked()
	s.mu.Unlock()
}

// RemindMeLater defers the current release notification for 24 hours.
func (s *Service) RemindMeLater(ctx context.Context) NotificationState {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.nowFn()
	s.notifRow.deferredUntil = now.Add(ReminderDelay).Unix()
	_ = s.store.save(ctx, s.notifRow, now.Unix())
	return s.emitNotificationLocked()
}

// DismissNotification suppresses notifications for the current release version
// until a newer version becomes available.
func (s *Service) DismissNotification(ctx context.Context) NotificationState {
	s.mu.Lock()
	defer s.mu.Unlock()
	nowUnix := s.nowFn().Unix()
	if s.status.LatestVersion != "" {
		s.notifRow.dismissedVersion = s.status.LatestVersion
	} else if s.notifRow.releaseVersion != "" {
		s.notifRow.dismissedVersion = s.notifRow.releaseVersion
	}
	s.notifRow.deferredUntil = 0
	_ = s.store.save(ctx, s.notifRow, nowUnix)
	return s.emitNotificationLocked()
}

// SetNotificationPrefs updates persistent in-app and native notification toggles.
func (s *Service) SetNotificationPrefs(ctx context.Context, inAppEnabled, nativeEnabled bool) (NotificationState, error) {
	s.mu.Lock()
	s.notifRow.inAppEnabled = inAppEnabled
	s.notifRow.nativeEnabled = nativeEnabled
	perm := s.notifRow.nativePermission
	notifier := s.notifier
	nowUnix := s.nowFn().Unix()
	err := s.store.save(ctx, s.notifRow, nowUnix)
	ns := s.emitNotificationLocked()
	s.mu.Unlock()

	if err != nil {
		return ns, err
	}

	if nativeEnabled && perm == PermissionNotRequested && notifier != nil {
		return s.RequestNativePermission(ctx), nil
	}
	return ns, nil
}

// RequestNativePermission checks or requests macOS notification permission once.
func (s *Service) RequestNativePermission(ctx context.Context) NotificationState {
	s.mu.Lock()
	notifier := s.notifier
	perm := s.notifRow.nativePermission
	s.mu.Unlock()

	if notifier == nil {
		return s.NotificationState()
	}

	authorized, err := notifier.CheckAuthorization()
	if err == nil && authorized {
		perm = PermissionGranted
	} else if perm == PermissionNotRequested {
		granted, reqErr := notifier.RequestAuthorization()
		if reqErr == nil && granted {
			perm = PermissionGranted
		} else {
			perm = PermissionDenied
		}
	} else if err == nil && !authorized {
		perm = PermissionDenied
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifRow.nativePermission = perm
	_ = s.store.save(ctx, s.notifRow, s.nowFn().Unix())
	return s.emitNotificationLocked()
}
