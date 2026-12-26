package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"overtune/internal/audio"
	"overtune/internal/auth"
	"overtune/internal/catalog"
	"overtune/internal/discovery"
	"overtune/internal/library"
	"overtune/internal/lyrics"
	"overtune/internal/mediacore"
	darwinaudio "overtune/internal/platform/darwin/audio"
	darwinsecurity "overtune/internal/platform/darwin/security"
	"overtune/internal/playback"
	"overtune/internal/providers/youtube"
	"overtune/internal/recommendations"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
	"overtune/internal/transition"
	"overtune/internal/updater"
)

const keychainCookieAccount = "youtube_music_cookie"

// AppVersion is the running Overtune version (overridable at release build time via -ldflags).
var AppVersion = "0.2.3"

// AppInfo describes the running application metadata and subsystem readiness.
type AppInfo struct {
	Name             string `json:"name"`
	Version          string `json:"version"`
	Phase            string `json:"phase"`
	CatalogSource    string `json:"catalogSource"`
	AudioEngineReady bool   `json:"audioEngineReady"`
	StreamingReady   bool   `json:"streamingReady"`
	DBError          string `json:"dbError,omitempty"`
}

// Service is the Wails-bound backend facade exposed to the React frontend.
// It delegates to focused internal subsystems without leaking provider details.
type Service struct {
	catalog  *catalog.Service
	yt       *youtube.Provider
	ytClient *youtube.AdapterClient
	playback *playback.Controller
	db       *sql.DB
	dbErr    string
	repo     *repositories.LibraryRepository
	scanner  *library.Scanner
	artwork  *library.ArtworkCache
	lyrics     *lyrics.Service
	engine     *playback.Engine
	mediaCore  *mediacore.MediaCore
	recEngine  *recommendations.Engine
	smartQueue *recommendations.SmartQueue
	discovery  *discovery.Service
	auth       *auth.Service
	updater    *updater.Service

	streamMu        sync.Mutex
	streamCache     map[string]catalog.MediaSource
	fullStreamCache map[string]catalog.MediaSource
	folderPicker    func() (string, error)
	updateListener  func(updater.UpdateStatus)
	notifListener   func(updater.NotificationState)
}

// SetFolderPicker registers a native OS directory picker callback.
func (s *Service) SetFolderPicker(fn func() (string, error)) {
	s.folderPicker = fn
}

// SetUpdateCallbacks registers update status, notification, and app-quit callbacks.
func (s *Service) SetUpdateCallbacks(onStatus func(updater.UpdateStatus), onQuit func()) {
	s.updateListener = onStatus
	if s.updater != nil {
		s.updater.SetQuitHandler(onQuit)
	}
}

// SetUpdateNotificationCallbacks registers update status, notification, native notifier, and quit callbacks.
func (s *Service) SetUpdateNotificationCallbacks(
	onStatus func(updater.UpdateStatus),
	onNotify func(updater.NotificationState),
	notifier updater.NativeNotifier,
	onQuit func(),
) {
	s.updateListener = onStatus
	s.notifListener = onNotify
	if s.updater != nil {
		s.updater.SetNotificationCallbacks(onStatus, onNotify, onQuit)
		s.updater.SetNativeNotifier(notifier)
	}
}

// NewService constructs the production application service, launching the Kotlin
// streaming adapter if present, opening SQLite, and wiring Core Audio + FFmpeg.
func NewService(onPlaybackChange playback.StateListener) *Service {
	var ytClient *youtube.AdapterClient
	var provider catalog.MusicProvider

	if javaBin, jarPath, ok := locateStreamingAdapter(); ok {
		if client, err := youtube.NewProcessClient(javaBin, jarPath); err == nil {
			ytClient = client
			ytProvider := youtube.NewProvider(client)
			provider = ytProvider
			// Restore saved YouTube Music cookie from macOS Keychain if present.
			if cookie, err := darwinsecurity.LoadSecret(keychainCookieAccount); err == nil && cookie != "" {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_, _ = ytProvider.SetAuthCookie(ctx, cookie)
				cancel()
			}
		}
	}
	if provider == nil {
		ytProvider := youtube.NewDirectProvider()
		provider = ytProvider
		if cookie, err := darwinsecurity.LoadSecret(keychainCookieAccount); err == nil && cookie != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, _ = ytProvider.SetAuthCookie(ctx, cookie)
			cancel()
		}
	}

	return newServiceWithDeps(
		onPlaybackChange,
		provider,
		ytClient,
		defaultDBPath(),
		audio.NewFFmpegDecoder(locateBinary("ffmpeg")),
		darwinaudio.NewCoreAudioOutput(),
	)
}

// newServiceWithDeps builds a Service with explicit dependencies (used by tests and NewService).
func newServiceWithDeps(
	onPlaybackChange playback.StateListener,
	provider catalog.MusicProvider,
	ytClient *youtube.AdapterClient,
	dbPath string,
	decoder audio.Decoder,
	output audio.OutputDevice,
) *Service {
	var catalogSvc *catalog.Service
	if provider != nil {
		catalogSvc = catalog.NewService(provider)
	}
	ytProv, _ := provider.(*youtube.Provider)

	playbackController := playback.NewController(onPlaybackChange)

	var dbErrMsg string
	db, err := storage.OpenSQLite(dbPath)
	if err != nil {
		dbErrMsg = err.Error()
		fmt.Fprintf(os.Stderr, "[overtune] WARNING: failed to open persistent SQLite DB at %s: %v (falling back to in-memory DB)\n", dbPath, err)
		db, _ = storage.OpenSQLite(":memory:")
	}

	var repo *repositories.LibraryRepository
	var scanner *library.Scanner
	var artCache *library.ArtworkCache
	var lyricsSvc *lyrics.Service
	if db != nil {
		repo = repositories.NewLibraryRepository(db)
		scanner = library.NewScanner(repo, locateBinary("ffprobe"))
		if cacheDir := defaultArtworkDir(); cacheDir != "" {
			if c, err := library.NewArtworkCache(cacheDir); err == nil {
				artCache = c
				scanner.SetArtworkCache(c, locateBinary("ffmpeg"))
			}
		}
		lyricsSvc = lyrics.NewService(db)
	}

	var mc *mediacore.MediaCore
	if dbPath != "" && dbPath != ":memory:" {
		baseDir := filepath.Dir(dbPath)
		if c, mErr := mediacore.New(mediacore.Config{
			CacheDir:   filepath.Join(baseDir, "rust_audio_cache"),
			DBPath:     filepath.Join(baseDir, "rust_cache_meta.db"),
			FFmpegPath: locateBinary("ffmpeg"),
		}); mErr == nil {
			mc = c
		}
	}

	var discoverySvc *discovery.Service
	if ytProv != nil {
		discoverySvc = discovery.NewService(ytProv)
	}

	svc := &Service{
		catalog:         catalogSvc,
		yt:              ytProv,
		ytClient:        ytClient,
		playback:        playbackController,
		db:              db,
		dbErr:           dbErrMsg,
		repo:            repo,
		scanner:         scanner,
		artwork:         artCache,
		lyrics:          lyricsSvc,
		mediaCore:       mc,
		discovery:       discoverySvc,
		streamCache:     make(map[string]catalog.MediaSource),
		fullStreamCache: make(map[string]catalog.MediaSource),
	}
	svc.updater = updater.NewService(updater.Config{
		CurrentVersion: AppVersion,
		DB:             db,
		OnStatus: func(st updater.UpdateStatus) {
			if svc.updateListener != nil {
				svc.updateListener(st)
			}
		},
		OnNotification: func(ns updater.NotificationState) {
			if svc.notifListener != nil {
				svc.notifListener(ns)
			}
		},
	})

	var recRepo *recommendations.Repository
	if db != nil {
		recRepo = recommendations.NewRepository(db)
	}
	var secretStore auth.SecretStore
	if dbPath == ":memory:" {
		secretStore = auth.NewMemorySecretStore()
	}
	authSvc := auth.NewService(db, secretStore, nil)
	if repo != nil {
		repo.SetUserIDProvider(authSvc.ActiveUserID)
	}
	if recRepo != nil {
		recRepo.SetUserIDProvider(authSvc.ActiveUserID)
	}
	svc.auth = authSvc
	if dbPath != "" && dbPath != ":memory:" {
		restCtx, restCancel := context.WithTimeout(context.Background(), 6*time.Second)
		_ = authSvc.RestoreSession(restCtx)
		restCancel()
	}
	var discProv recommendations.DiscoveryProvider
	if dp, ok := provider.(recommendations.DiscoveryProvider); ok {
		discProv = dp
	}
	recCfg := recommendations.DefaultConfig()
	recEngine := recommendations.NewEngine(recCfg, recRepo, discProv)
	sessionID := fmt.Sprintf("sess-%d", time.Now().UnixNano())
	smartQueue := recommendations.NewSmartQueue(recEngine, recCfg, sessionID, recommendations.SmartQueueCallbacks{
		OnStateChange: func(st recommendations.AutoplayState) {
			playbackController.SetAutoplayStatus(string(st))
		},
		OnFillQueue: func(recs []recommendations.ScoredRecommendation, expectedGen uint64) bool {
			tracks := make([]catalog.Track, 0, len(recs))
			metas := make([]playback.QueueItemMeta, 0, len(recs))
			for _, r := range recs {
				tracks = append(tracks, r.Track)
				metas = append(metas, playback.QueueItemMeta{
					Source: string(recommendations.QueueSourceSmartQueue),
					Reason: r.Reason,
				})
			}
			_, ok := playbackController.AppendSmartQueue(tracks, metas, expectedGen)
			return ok
		},
	})
	svc.recEngine = recEngine
	svc.smartQueue = smartQueue

	playbackController.SetAutoplayHooks(
		func(current catalog.Track, queue []catalog.Track, queueIndex int, positionMs int64, gen uint64) {
			smartQueue.TriggerAsync(current, queue, queueIndex, positionMs, gen)
		},
		func(ctx context.Context, current catalog.Track, queue []catalog.Track, queueIndex int, positionMs int64, gen uint64) ([]catalog.Track, []playback.QueueItemMeta) {
			recs := smartQueue.FillSync(ctx, current, queue, queueIndex, positionMs, gen)
			if len(recs) == 0 {
				return nil, nil
			}
			tracks := make([]catalog.Track, 0, len(recs))
			metas := make([]playback.QueueItemMeta, 0, len(recs))
			for _, r := range recs {
				tracks = append(tracks, r.Track)
				metas = append(metas, playback.QueueItemMeta{
					Source: string(recommendations.QueueSourceSmartQueue),
					Reason: r.Reason,
				})
			}
			return tracks, metas
		},
	)
	playbackController.SetFeedbackRecorder(func(ctx context.Context, track catalog.Track, event string, positionMs, durationMs int64) {
		if recEngine.Feedback() != nil {
			_ = recEngine.Feedback().RecordFeedback(ctx, track, recommendations.FeedbackType(event), positionMs, durationMs, sessionID)
		}
	})

	if decoder != nil && output != nil {
		eng := playback.NewEngine(decoder, output)
		svc.engine = eng
		playbackController.AttachAudioEngine(eng, svc.resolveStream)
	}

	if repo != nil {
		svc.restorePlaybackPrefs(context.Background())
		playbackController.SetQueuePersister(func(queue []catalog.Track, idx int) {
			_ = repo.SaveQueue(context.Background(), queue, idx)
		})
		playbackController.SetFlowSettingsProvider(func() transition.FlowSettings {
			return svc.GetFlowSettings(context.Background())
		})
		playbackController.SetAnalysisProvider(svc.getOrAnalyzeTrack)
		playbackController.SetHistoryRecorder(func(ctx context.Context, track catalog.Track) {
			_ = repo.UpsertTrack(ctx, track)
			_ = repo.RecordHistory(ctx, track.ID)
			if svc.mediaCore != nil {
				dur := track.DurationMs
				if dur <= 0 {
					dur = 180_000
				}
				_, _ = svc.mediaCore.RecordPlayProgress(track.ID, dur, dur)
			}
		})
		if q, idx, err := repo.LoadQueue(context.Background()); err == nil && len(q) > 0 {
			playbackController.RestoreQueue(q, idx)
		}
	}

	return svc
}

func (s *Service) getOrAnalyzeTrack(ctx context.Context, track catalog.Track) transition.TrackAnalysis {
	if s.repo != nil {
		if cached, ok, err := s.repo.GetTrackAnalysis(ctx, track.ID); err == nil && ok {
			return cached
		}
	}
	if track.SourceType == "local" && s.repo != nil {
		if localPath, err := s.repo.ResolveLocalPath(ctx, track.ID); err == nil {
			if analyzed, aErr := transition.AnalyzeAudioFile(ctx, track.ID, localPath, "ffmpeg"); aErr == nil {
				if track.MusicalKey != "" {
					analyzed.MusicalKey = track.MusicalKey
				}
				_ = s.repo.SaveTrackAnalysis(ctx, analyzed)
				return analyzed
			}
		}
	}
	return transition.TrackAnalysis{
		TrackID:    track.ID,
		BPM:        float64(track.BPM),
		MusicalKey: track.MusicalKey,
		Status:     transition.StatusPending,
	}
}

func (s *Service) resolveStream(ctx context.Context, track catalog.Track, forceRefresh bool) (playback.ResolvedStream, error) {
	if track.SourceType == "local" && s.repo != nil {
		p, err := s.repo.ResolveLocalPath(ctx, track.ID)
		if err != nil {
			return playback.ResolvedStream{}, err
		}
		return playback.ResolvedStream{URL: p}, nil
	}

	if s.mediaCore != nil {
		if cachedPath, ok := s.mediaCore.GetCachedPath(track.ID); ok && cachedPath != "" {
			return playback.ResolvedStream{
				URL:        cachedPath,
				DurationMs: track.DurationMs,
			}, nil
		}
	}

	if s.catalog == nil && locateBinary("yt-dlp") == "yt-dlp" {
		if _, err := exec.LookPath("yt-dlp"); err != nil {
			return playback.ResolvedStream{}, errors.New("streaming provider unavailable")
		}
	}

	nowMs := time.Now().UnixMilli()
	s.streamMu.Lock()
	if full, ok := s.fullStreamCache[track.ID]; ok && full.URL != "" && (full.ExpiresAtEpochMs == 0 || full.ExpiresAtEpochMs > nowMs+30000) {
		s.streamMu.Unlock()
		return playback.ResolvedStream{
			URL:        full.URL,
			Headers:    full.Headers,
			DurationMs: full.DurationMs,
			MimeType:   full.MimeType,
			BitrateBps: full.BitrateBps,
			LoudnessDB: full.LoudnessDB,
		}, nil
	}
	if !forceRefresh {
		cached, ok := s.streamCache[track.ID]
		if ok && cached.URL != "" && (cached.ExpiresAtEpochMs == 0 || cached.ExpiresAtEpochMs > nowMs+30000) {
			s.streamMu.Unlock()
			go s.warmFullStream(track.ID)
			return playback.ResolvedStream{
				URL:            cached.URL,
				Headers:        cached.Headers,
				DurationMs:     cached.DurationMs,
				MimeType:       cached.MimeType,
				BitrateBps:     cached.BitrateBps,
				LoudnessDB:     cached.LoudnessDB,
				FallbackOpener: makeYtDlpOpener(track.ID, cached.MimeType),
			}, nil
		}
	}
	s.streamMu.Unlock()

	var media catalog.MediaSource
	var err error
	if forceRefresh {
		// On forceRefresh (e.g. 1 MiB InnerTube 403 cutoff), prefer full deciphered yt-dlp stream.
		if ytDlpMedia, yErr := resolveViaYtDlp(ctx, track.ID); yErr == nil && ytDlpMedia.URL != "" {
			media = ytDlpMedia
			err = nil
		} else if s.catalog != nil {
			media, err = s.catalog.ResolveTrack(ctx, track.ID)
		} else {
			err = yErr
		}
	} else {
		if s.catalog != nil {
			media, err = s.catalog.ResolveTrack(ctx, track.ID)
		}
		if err != nil || media.URL == "" {
			if ytDlpMedia, yErr := resolveViaYtDlp(ctx, track.ID); yErr == nil && ytDlpMedia.URL != "" {
				media = ytDlpMedia
				err = nil
			} else if err == nil {
				err = yErr
			}
		} else {
			// Warm the full deciphered stream in the background so mid-stream 403 refresh is 0ms.
			go s.warmFullStream(track.ID)
		}
	}
	if err != nil {
		return playback.ResolvedStream{}, err
	}
	validatedURL, isRemote, vErr := audio.ValidateSource(media.URL)
	if vErr != nil || !isRemote {
		return playback.ResolvedStream{}, errors.New("resolved stream URL is invalid or non-HTTP")
	}
	media.URL = validatedURL

	s.streamMu.Lock()
	s.streamCache[track.ID] = media
	if forceRefresh {
		s.fullStreamCache[track.ID] = media
	}
	s.streamMu.Unlock()

	return playback.ResolvedStream{
		URL:            media.URL,
		Headers:        media.Headers,
		DurationMs:     media.DurationMs,
		MimeType:       media.MimeType,
		BitrateBps:     media.BitrateBps,
		LoudnessDB:     media.LoudnessDB,
		FallbackOpener: makeYtDlpOpener(track.ID, media.MimeType),
	}, nil
}

func (s *Service) warmFullStream(trackID string) {
	if trackID == "" {
		return
	}
	nowMs := time.Now().UnixMilli()
	s.streamMu.Lock()
	if full, ok := s.fullStreamCache[trackID]; ok && full.URL != "" && (full.ExpiresAtEpochMs == 0 || full.ExpiresAtEpochMs > nowMs+30000) {
		s.streamMu.Unlock()
		return
	}
	s.streamMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	media, err := resolveViaYtDlp(ctx, trackID)
	if err != nil || media.URL == "" {
		return
	}
	validatedURL, isRemote, vErr := audio.ValidateSource(media.URL)
	if vErr != nil || !isRemote {
		return
	}
	media.URL = validatedURL
	s.streamMu.Lock()
	s.fullStreamCache[trackID] = media
	s.streamMu.Unlock()
}

var safeVideoIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{6,32}$`)

func resolveViaYtDlp(ctx context.Context, videoID string) (catalog.MediaSource, error) {
	if !safeVideoIDRe.MatchString(videoID) {
		return catalog.MediaSource{}, fmt.Errorf("invalid video ID")
	}
	ytDlpBin := locateBinary("yt-dlp")
	if ytDlpBin == "yt-dlp" {
		resolved, err := exec.LookPath("yt-dlp")
		if err != nil {
			return catalog.MediaSource{}, err
		}
		ytDlpBin = resolved
	}

	watchURL := "https://music.youtube.com/watch?v=" + videoID
	cmd := exec.CommandContext(ctx, ytDlpBin,
		"-f", "bestaudio",
		"--no-playlist",
		"--no-warnings",
		"--dump-single-json",
		watchURL,
	)
	out, err := cmd.Output()
	if err != nil {
		return catalog.MediaSource{}, fmt.Errorf("yt-dlp failed: %w", err)
	}

	var parsed struct {
		URL         string            `json:"url"`
		HTTPHeaders map[string]string `json:"http_headers"`
		ABR         float64           `json:"abr"`
		ASR         int               `json:"asr"`
		Duration    float64           `json:"duration"`
		Ext         string            `json:"ext"`
	}
	if err := json.Unmarshal(out, &parsed); err != nil {
		return catalog.MediaSource{}, fmt.Errorf("parse yt-dlp json: %w", err)
	}
	if parsed.URL == "" {
		return catalog.MediaSource{}, errors.New("yt-dlp returned empty stream URL")
	}
	return catalog.MediaSource{
		TrackID:          videoID,
		URL:              parsed.URL,
		MimeType:         "audio/" + parsed.Ext,
		BitrateBps:       int(parsed.ABR * 1000),
		SampleRateHz:     parsed.ASR,
		DurationMs:       int64(parsed.Duration * 1000),
		ExpiresAtEpochMs: time.Now().Add(5 * time.Hour).UnixMilli(),
		Headers:          parsed.HTTPHeaders,
	}, nil
}

func makeYtDlpOpener(videoID, mimeType string) func(ctx context.Context) (io.ReadCloser, error) {
	if !safeVideoIDRe.MatchString(videoID) {
		return nil
	}
	return func(ctx context.Context) (io.ReadCloser, error) {
		ytDlpBin := locateBinary("yt-dlp")
		if ytDlpBin == "yt-dlp" {
			resolved, err := exec.LookPath("yt-dlp")
			if err != nil {
				return nil, err
			}
			ytDlpBin = resolved
		}
		formatSel := "bestaudio"
		switch mimeType {
		case "audio/webm":
			formatSel = "bestaudio[ext=webm]/bestaudio"
		case "audio/mp4":
			formatSel = "bestaudio[ext=m4a]/bestaudio"
		}
		watchURL := "https://music.youtube.com/watch?v=" + videoID
		cmd := exec.CommandContext(ctx, ytDlpBin,
			"-f", formatSel,
			"--no-playlist",
			"--no-warnings",
			"-q",
			"-o", "-",
			watchURL,
		)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return &cmdReadCloser{ReadCloser: stdout, cmd: cmd}, nil
	}
}

type cmdReadCloser struct {
	io.ReadCloser
	cmd *exec.Cmd
}

func (c *cmdReadCloser) Close() error {
	err := c.ReadCloser.Close()
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Wait()
	}
	return err
}

func locateBinary(name string) string {
	candidates := []string{
		filepath.Join("/opt/homebrew/bin", name),
		filepath.Join("/usr/local/bin", name),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return name
}

func locateStreamingAdapter() (string, string, bool) {
	javaBin := "/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home/bin/java"
	if _, err := os.Stat(javaBin); err != nil {
		javaBin = "java"
	}

	const jarRel = "streaming-adapter/build/libs/overtune-streaming-adapter-0.1.0.jar"
	candidates := []string{
		jarRel,
		filepath.Join("..", jarRel),
		filepath.Join("..", "..", jarRel),
		filepath.Join("..", "..", "..", jarRel),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "overtune-streaming-adapter-0.1.0.jar"),
			filepath.Join(exeDir, "..", "Resources", "overtune-streaming-adapter-0.1.0.jar"),
			filepath.Join(exeDir, "..", jarRel),
			filepath.Join(exeDir, "..", "..", "..", "..", jarRel),
		)
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return javaBin, c, true
		}
	}
	return "", "", false
}

func androidAppFilesDir() string {
	pkg := "com.wails.app"
	if raw, err := os.ReadFile("/proc/self/cmdline"); err == nil {
		if idx := strings.IndexByte(string(raw), 0); idx > 0 {
			if candidate := strings.TrimSpace(string(raw[:idx])); candidate != "" && !strings.Contains(candidate, "/") {
				pkg = candidate
			}
		}
	}
	return filepath.Join("/data/data", pkg, "files")
}

func defaultDBPath() string {
	cfg, err := os.UserConfigDir()
	if err != nil || cfg == "" {
		if runtime.GOOS == "android" {
			return filepath.Join(androidAppFilesDir(), "Overtune", "overtune.db")
		}
		return ":memory:"
	}
	return filepath.Join(cfg, "Overtune", "overtune.db")
}

func defaultArtworkDir() string {
	cfg, err := os.UserCacheDir()
	if err != nil || cfg == "" {
		if runtime.GOOS == "android" {
			return filepath.Join(androidAppFilesDir(), "Overtune", "artwork")
		}
		return ""
	}
	return filepath.Join(cfg, "Overtune", "artwork")
}

func (s *Service) GetAppInfo() AppInfo {
	source := "local"
	if s.catalog != nil {
		source = "youtube+local"
	}
	return AppInfo{
		Name:             "Overtune",
		Version:          AppVersion,
		Phase:            "Production",
		CatalogSource:    source,
		AudioEngineReady: s.playback.State().AudioEngineReady,
		StreamingReady:   s.catalog != nil,
		DBError:          s.dbErr,
	}
}

func (s *Service) GetUpdateStatus() updater.UpdateStatus {
	if s.updater == nil {
		return updater.UpdateStatus{Phase: updater.PhaseIdle, CurrentVersion: AppVersion}
	}
	return s.updater.Status()
}

func (s *Service) CheckForUpdates(ctx context.Context, force bool) updater.UpdateStatus {
	if s.updater == nil {
		return updater.UpdateStatus{Phase: updater.PhaseIdle, CurrentVersion: AppVersion}
	}
	return s.updater.CheckForUpdates(ctx, force)
}

func (s *Service) DownloadUpdate(ctx context.Context) (updater.UpdateStatus, error) {
	if s.updater == nil {
		return updater.UpdateStatus{Phase: updater.PhaseIdle, CurrentVersion: AppVersion}, errors.New("updater unavailable")
	}
	return s.updater.DownloadUpdate(ctx)
}

func (s *Service) InstallStagedUpdate() error {
	if s.updater == nil {
		return errors.New("updater unavailable")
	}
	return s.updater.InstallStagedUpdate()
}

func (s *Service) GetUpdateNotificationState() updater.NotificationState {
	if s.updater == nil {
		return updater.NotificationState{CurrentVersion: AppVersion}
	}
	return s.updater.NotificationState()
}

func (s *Service) RemindUpdateLater(ctx context.Context) updater.NotificationState {
	if s.updater == nil {
		return updater.NotificationState{CurrentVersion: AppVersion}
	}
	return s.updater.RemindMeLater(ctx)
}

func (s *Service) DismissUpdateNotification(ctx context.Context) updater.NotificationState {
	if s.updater == nil {
		return updater.NotificationState{CurrentVersion: AppVersion}
	}
	return s.updater.DismissNotification(ctx)
}

func (s *Service) SetUpdateNotificationPrefs(ctx context.Context, inAppEnabled, nativeEnabled bool) (updater.NotificationState, error) {
	if s.updater == nil {
		return updater.NotificationState{CurrentVersion: AppVersion}, errors.New("updater unavailable")
	}
	return s.updater.SetNotificationPrefs(ctx, inAppEnabled, nativeEnabled)
}

func (s *Service) RequestNativeNotificationPermission(ctx context.Context) updater.NotificationState {
	if s.updater == nil {
		return updater.NotificationState{CurrentVersion: AppVersion}
	}
	return s.updater.RequestNativePermission(ctx)
}

func (s *Service) GetHome(ctx context.Context) (catalog.HomeFeed, error) {
	if s.catalog == nil {
		var recent []catalog.Track
		if s.repo != nil {
			recent, _ = s.repo.ListRecentHistory(ctx, 12)
		}
		return catalog.HomeFeed{RecentlyPlayed: recent}, nil
	}
	feed, err := s.catalog.GetHome(ctx)
	if err != nil {
		return catalog.HomeFeed{}, err
	}
	if s.repo != nil {
		if recent, rErr := s.repo.ListRecentHistory(ctx, 8); rErr == nil {
			feed.RecentlyPlayed = recent
		}
	}
	return feed, nil
}

func (s *Service) GetHomeFeed(ctx context.Context) (recommendations.PersonalizedHomeFeed, error) {
	if s.recEngine == nil {
		return recommendations.PersonalizedHomeFeed{IsColdStart: true}, nil
	}
	return s.recEngine.GetHomeFeed(ctx, false)
}

func (s *Service) RefreshHomeFeed(ctx context.Context) (recommendations.PersonalizedHomeFeed, error) {
	if s.recEngine == nil {
		return recommendations.PersonalizedHomeFeed{IsColdStart: true}, nil
	}
	return s.recEngine.GetHomeFeed(ctx, true)
}

func (s *Service) GetTasteProfile(ctx context.Context) (recommendations.TasteProfile, error) {
	if s.recEngine == nil {
		return recommendations.TasteProfile{IsColdStart: true}, nil
	}
	return s.recEngine.GetTasteProfile(ctx)
}

func (s *Service) SubmitRecommendationFeedback(ctx context.Context, req recommendations.RecommendationFeedbackRequest) error {
	if s.recEngine == nil || s.recEngine.Repo() == nil {
		return nil
	}
	if req.Track != nil && s.repo != nil {
		_ = s.repo.UpsertTrack(ctx, *req.Track)
	}
	if err := s.recEngine.Repo().RecordExplicitFeedback(ctx, req); err != nil {
		return err
	}
	s.recEngine.InvalidateCache()
	return nil
}

func (s *Service) RecordSearchSelection(ctx context.Context, query, selectedID, selectedType, artistID, artistName, albumID, albumTitle string) error {
	if s.recEngine == nil || s.recEngine.Repo() == nil {
		return nil
	}
	return s.recEngine.Repo().RecordSearchSelection(ctx, query, selectedID, selectedType, artistID, artistName, albumID, albumTitle)
}

func (s *Service) ClearListeningHistory(ctx context.Context) error {
	if s.recEngine != nil && s.recEngine.Repo() != nil {
		if err := s.recEngine.Repo().ClearListeningHistory(ctx); err != nil {
			return err
		}
		s.recEngine.InvalidateCache()
	}
	return nil
}

func (s *Service) ResetTasteProfile(ctx context.Context) error {
	if s.recEngine != nil && s.recEngine.Repo() != nil {
		if err := s.recEngine.Repo().ResetTasteProfile(ctx); err != nil {
			return err
		}
		s.recEngine.InvalidateCache()
	}
	return nil
}

func (s *Service) RefreshRecommendationProfile(ctx context.Context) (recommendations.PersonalizedHomeFeed, error) {
	if s.recEngine == nil {
		return recommendations.PersonalizedHomeFeed{IsColdStart: true}, nil
	}
	s.recEngine.InvalidateCache()
	return s.recEngine.GetHomeFeed(ctx, true)
}

func (s *Service) GetExplore(ctx context.Context) (catalog.ExploreFeed, error) {
	if s.catalog == nil {
		return catalog.ExploreFeed{}, errors.New("streaming adapter unavailable")
	}
	return s.catalog.GetExplore(ctx)
}

func (s *Service) GetDiscoveryTaxonomy() discovery.DiscoveryTaxonomy {
	if s.discovery == nil {
		return discovery.NewService(nil).Taxonomy()
	}
	return s.discovery.Taxonomy()
}

func (s *Service) DiscoverGlobal(ctx context.Context, language, mood, genre string) (discovery.DiscoveryResponse, error) {
	if s.discovery == nil {
		return discovery.DiscoveryResponse{}, errors.New("streaming adapter unavailable")
	}
	return s.discovery.Discover(ctx, language, mood, genre)
}

func (s *Service) Search(ctx context.Context, query string) (catalog.SearchResults, error) {
	if s.catalog == nil {
		return catalog.SearchResults{}, errors.New("streaming adapter unavailable")
	}
	q := strings.TrimSpace(query)
	if runes := []rune(q); len(runes) > 512 {
		q = string(runes[:512])
	}
	if q != "" && s.recEngine != nil && s.recEngine.Repo() != nil {
		go func(qStr string) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = s.recEngine.Repo().RecordSearchQuery(bgCtx, qStr)
		}(q)
	}
	return s.catalog.Search(ctx, q)
}

func (s *Service) SearchMore(ctx context.Context, query, continuation string) (catalog.SearchResults, error) {
	if s.yt == nil {
		return catalog.SearchResults{}, errors.New("streaming adapter unavailable")
	}
	if strings.TrimSpace(continuation) == "" {
		return catalog.SearchResults{}, errors.New("empty continuation token")
	}
	return s.yt.SearchContinuation(ctx, strings.TrimSpace(query), strings.TrimSpace(continuation))
}

func (s *Service) SearchSuggestions(ctx context.Context, query string) ([]string, error) {
	if s.yt == nil {
		return []string{}, nil
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return []string{}, nil
	}
	return s.yt.SearchSuggestions(ctx, q)
}

func (s *Service) StartTrackRadio(ctx context.Context, track catalog.Track) (playback.State, error) {
	if s.yt == nil {
		return s.playback.State(), errors.New("streaming adapter unavailable")
	}
	related, err := s.yt.GetRadio(ctx, track.ID)
	if err != nil {
		return s.playback.State(), err
	}
	queue := append([]catalog.Track{track}, related...)
	if s.repo != nil {
		for _, t := range queue {
			_ = s.repo.UpsertTrack(ctx, t)
		}
	}
	return s.playback.PlayTrack(track, queue), nil
}

func (s *Service) GetAudioLevels() audio.AudioLevels {
	if s.engine == nil || s.playback.State().Status != playback.StatusPlaying {
		return audio.AudioLevels{Bands: make([]float64, 12)}
	}
	return s.engine.Levels()
}

func (s *Service) GetStreamingTelemetry() audio.StreamingTelemetry {
	if s.engine == nil {
		return audio.StreamingTelemetry{}
	}
	return s.engine.Telemetry()
}

func (s *Service) GetAlbum(ctx context.Context, id string) (catalog.Album, error) {
	if s.catalog == nil {
		return catalog.Album{}, errors.New("streaming adapter unavailable")
	}
	return s.catalog.GetAlbum(ctx, id)
}

func (s *Service) GetArtist(ctx context.Context, id string) (catalog.Artist, error) {
	if s.catalog == nil {
		return catalog.Artist{}, errors.New("streaming adapter unavailable")
	}
	return s.catalog.GetArtist(ctx, id)
}

func (s *Service) GetPlaylist(ctx context.Context, id string) (catalog.Playlist, error) {
	if s.repo != nil {
		if pl, err := s.repo.GetPlaylistWithTracks(ctx, id); err == nil {
			return pl, nil
		}
	}
	if s.catalog == nil {
		return catalog.Playlist{}, errors.New("playlist not found")
	}
	return s.catalog.GetPlaylist(ctx, id)
}

func (s *Service) GetPlaybackState() playback.State {
	return s.playback.State()
}

func (s *Service) PlayTrackData(ctx context.Context, track catalog.Track, queue []catalog.Track) playback.State {
	fmt.Fprintf(os.Stderr, "[overtune:playback] PlayTrackData track=%s title=%q queueLen=%d\n", track.ID, track.Title, len(queue))
	if s.repo != nil {
		_ = s.repo.UpsertTrack(ctx, track)
		for _, qt := range queue {
			_ = s.repo.UpsertTrack(ctx, qt)
		}
	}
	return s.playback.PlayTrack(track, queue)
}

func (s *Service) PlayTrack(ctx context.Context, trackID string, queueIDs []string) (playback.State, error) {
	track, err := s.lookupTrack(ctx, trackID)
	if err != nil {
		return s.playback.State(), err
	}

	var queue []catalog.Track
	for _, id := range queueIDs {
		t, err := s.lookupTrack(ctx, id)
		if err == nil {
			queue = append(queue, t)
		}
	}

	if s.repo != nil {
		_ = s.repo.UpsertTrack(ctx, track)
		for _, qt := range queue {
			_ = s.repo.UpsertTrack(ctx, qt)
		}
	}

	return s.playback.PlayTrack(track, queue), nil
}

func (s *Service) lookupTrack(ctx context.Context, trackID string) (catalog.Track, error) {
	if s.repo != nil {
		if t, ok, err := s.repo.GetTrackByID(ctx, trackID); err == nil && ok {
			return t, nil
		}
	}
	if s.catalog != nil {
		if t, err := s.catalog.GetTrack(ctx, trackID); err == nil {
			return t, nil
		}
	}
	return catalog.Track{}, catalog.ErrNotFound
}

func (s *Service) TogglePlayPause() playback.State {
	return s.playback.TogglePlayPause()
}

func (s *Service) EnsurePlaying() playback.State {
	if s.playback.State().Status != playback.StatusPlaying {
		return s.playback.TogglePlayPause()
	}
	return s.playback.State()
}

func (s *Service) EnsurePaused() playback.State {
	if s.playback.State().Status == playback.StatusPlaying {
		return s.playback.TogglePlayPause()
	}
	return s.playback.State()
}

func (s *Service) NextTrack() playback.State {
	return s.playback.Next()
}

func (s *Service) PreviousTrack() playback.State {
	return s.playback.Previous()
}

func (s *Service) SeekTo(positionMs int64) playback.State {
	return s.playback.SeekTo(positionMs)
}

func (s *Service) SetVolume(volume float64) playback.State {
	st := s.playback.SetVolume(volume)
	s.savePlaybackPrefs(context.Background(), st)
	return st
}

func (s *Service) ToggleMute() playback.State {
	st := s.playback.ToggleMute()
	s.savePlaybackPrefs(context.Background(), st)
	return st
}

func (s *Service) ToggleShuffle() playback.State {
	st := s.playback.ToggleShuffle()
	s.savePlaybackPrefs(context.Background(), st)
	return st
}

func (s *Service) CycleRepeat() playback.State {
	st := s.playback.CycleRepeat()
	s.savePlaybackPrefs(context.Background(), st)
	return st
}

func (s *Service) SetTransitionMode(mode string) playback.State {
	st := s.playback.SetTransitionMode(playback.TransitionMode(mode))
	s.savePlaybackPrefs(context.Background(), st)
	return st
}

// SetAutoplayEnabled toggles Smart Queue autoplay and persists the preference.
func (s *Service) SetAutoplayEnabled(enabled bool) playback.State {
	if s.smartQueue != nil {
		s.smartQueue.SetEnabled(enabled)
	}
	st := s.playback.SetAutoplayEnabled(enabled)
	s.savePlaybackPrefs(context.Background(), st)
	return st
}

// DismissRecommendation records negative feedback for a recommended track,
// invalidates the recommendation cache, and removes it from the queue.
func (s *Service) DismissRecommendation(ctx context.Context, track catalog.Track, queueIndex int) playback.State {
	if s.recEngine != nil {
		if fb := s.recEngine.Feedback(); fb != nil {
			_ = fb.RecordFeedback(ctx, track, recommendations.FeedbackHide, 0, track.DurationMs, "")
		}
		s.recEngine.InvalidateCache()
	}
	return s.playback.RemoveFromQueue(queueIndex)
}

// DislikeTrack records an explicit negative preference for a track.
func (s *Service) DislikeTrack(ctx context.Context, track catalog.Track) error {
	if s.recEngine != nil {
		if fb := s.recEngine.Feedback(); fb != nil {
			if err := fb.RecordFeedback(ctx, track, recommendations.FeedbackDislike, 0, track.DurationMs, ""); err != nil {
				return err
			}
		}
		s.recEngine.InvalidateCache()
	}
	return nil
}

type playbackPrefs struct {
	Volume          float64 `json:"volume"`
	IsMuted         bool    `json:"isMuted"`
	Shuffle         bool    `json:"shuffle"`
	Repeat          string  `json:"repeat"`
	Transition      string  `json:"transition"`
	AutoplayEnabled *bool   `json:"autoplayEnabled,omitempty"`
}

func (s *Service) savePlaybackPrefs(ctx context.Context, st playback.State) {
	if s.repo == nil {
		return
	}
	ap := st.AutoplayEnabled
	p := playbackPrefs{
		Volume:          st.Volume,
		IsMuted:         st.IsMuted,
		Shuffle:         st.Shuffle,
		Repeat:          string(st.Repeat),
		Transition:      string(st.Transition),
		AutoplayEnabled: &ap,
	}
	if b, err := json.Marshal(p); err == nil {
		_ = s.repo.SetSetting(ctx, "playback_prefs", string(b))
	}
}

func (s *Service) restorePlaybackPrefs(ctx context.Context) {
	if s.repo == nil {
		return
	}
	raw, ok, err := s.repo.GetSetting(ctx, "playback_prefs")
	if err != nil || !ok {
		return
	}
	var p playbackPrefs
	if json.Unmarshal([]byte(raw), &p) != nil {
		return
	}
	s.playback.SetVolume(p.Volume)
	if p.IsMuted {
		s.playback.ToggleMute()
	}
	if p.Shuffle {
		s.playback.ToggleShuffle()
	}
	switch playback.RepeatMode(p.Repeat) {
	case playback.RepeatAll:
		s.playback.CycleRepeat()
	case playback.RepeatOne:
		s.playback.CycleRepeat()
		s.playback.CycleRepeat()
	}
	if p.Transition != "" {
		s.playback.SetTransitionMode(playback.TransitionMode(p.Transition))
	}
	if p.AutoplayEnabled != nil {
		if s.smartQueue != nil {
			s.smartQueue.SetEnabled(*p.AutoplayEnabled)
		}
		s.playback.SetAutoplayEnabled(*p.AutoplayEnabled)
	}
}

func (s *Service) AddToQueue(ctx context.Context, trackID string) (playback.State, error) {
	track, err := s.lookupTrack(ctx, trackID)
	if err != nil {
		return s.playback.State(), err
	}
	return s.playback.AddToQueue(track), nil
}

func (s *Service) AddTrackDataToQueue(ctx context.Context, track catalog.Track) playback.State {
	if s.repo != nil {
		_ = s.repo.UpsertTrack(ctx, track)
	}
	return s.playback.AddToQueue(track)
}

func (s *Service) PlayNextTrack(ctx context.Context, track catalog.Track) playback.State {
	if s.repo != nil {
		_ = s.repo.UpsertTrack(ctx, track)
	}
	return s.playback.PlayNext(track)
}

func (s *Service) ReorderQueue(fromIndex, toIndex int) playback.State {
	return s.playback.ReorderQueue(fromIndex, toIndex)
}

func (s *Service) PlayQueueIndex(index int) playback.State {
	return s.playback.PlayAt(index)
}

func (s *Service) RemoveFromQueue(index int) playback.State {
	return s.playback.RemoveFromQueue(index)
}

func (s *Service) ClearQueue() playback.State {
	return s.playback.ClearQueue()
}

func (s *Service) ToggleLikeTrack(ctx context.Context, track catalog.Track) (catalog.Track, error) {
	if s.repo == nil {
		return track, errors.New("database unavailable")
	}
	if err := s.repo.UpsertTrack(ctx, track); err != nil {
		return track, err
	}
	liked, err := s.repo.IsLiked(ctx, track.ID)
	if err != nil {
		return track, err
	}
	nextLiked := !liked
	if err := s.repo.SetLiked(ctx, track.ID, nextLiked); err != nil {
		return track, err
	}
	track.IsLiked = nextLiked
	s.playback.SyncLikedTrack(track)
	if nextLiked && s.recEngine != nil && s.recEngine.Feedback() != nil {
		_ = s.recEngine.Feedback().RecordFeedback(ctx, track, recommendations.FeedbackLike, 0, track.DurationMs, "")
		s.recEngine.InvalidateCache()
	}
	return track, nil
}

func (s *Service) ToggleLike(ctx context.Context, trackID string) (catalog.Track, error) {
	track, err := s.lookupTrack(ctx, trackID)
	if err != nil {
		return catalog.Track{}, err
	}
	return s.ToggleLikeTrack(ctx, track)
}

func (s *Service) ListLikedTracks(ctx context.Context) ([]catalog.Track, error) {
	if s.repo == nil {
		return []catalog.Track{}, nil
	}
	return s.repo.ListLikedTracks(ctx)
}

func (s *Service) ReorderLikedTracks(ctx context.Context, fromIndex, toIndex int) error {
	if s.repo == nil {
		return fmt.Errorf("database unavailable")
	}
	return s.repo.ReorderLikedTracks(ctx, fromIndex, toIndex)
}

func (s *Service) ListAllLibraryTracks(ctx context.Context) ([]catalog.Track, error) {
	if s.repo == nil {
		return []catalog.Track{}, nil
	}
	return s.repo.ListTracks(ctx, "")
}

func (s *Service) ListRecentHistory(ctx context.Context) ([]catalog.Track, error) {
	if s.repo == nil {
		return []catalog.Track{}, nil
	}
	return s.repo.ListRecentHistory(ctx, 30)
}

func (s *Service) GetFlowSettings(ctx context.Context) transition.FlowSettings {
	defaults := transition.DefaultFlowSettings()
	if s.repo == nil {
		return defaults
	}
	raw, ok, err := s.repo.GetSetting(ctx, "flow_settings")
	if err != nil || !ok {
		return defaults
	}
	loaded := defaults
	if json.Unmarshal([]byte(raw), &loaded) != nil {
		return defaults
	}
	return sanitizeFlowSettings(loaded)
}

func (s *Service) UpdateFlowSettings(ctx context.Context, settings transition.FlowSettings) transition.FlowSettings {
	settings = sanitizeFlowSettings(settings)
	if s.repo != nil {
		if b, err := json.Marshal(settings); err == nil {
			_ = s.repo.SetSetting(ctx, "flow_settings", string(b))
		}
	}
	return settings
}

func sanitizeFlowSettings(s transition.FlowSettings) transition.FlowSettings {
	if s.TransitionDurationMs < 500 {
		s.TransitionDurationMs = 500
	} else if s.TransitionDurationMs > 15000 {
		s.TransitionDurationMs = 15000
	}
	return s
}

func (s *Service) GetLyrics(ctx context.Context, trackID string) lyrics.LyricsResult {
	if s.lyrics == nil {
		return lyrics.LyricsResult{TrackID: trackID, Lines: []lyrics.LyricLine{}}
	}
	var localPath string
	if s.repo != nil {
		localPath, _ = s.repo.ResolveLocalPath(ctx, trackID)
	}
	res := s.lyrics.GetLyrics(ctx, trackID, localPath)
	if res.Available && res.IsSynced {
		return res
	}
	if s.yt != nil {
		if provRes, err := s.yt.GetLyrics(ctx, trackID); err == nil && provRes.Available {
			lines := lyrics.ParseLRC(provRes.SyncedLRC)
			usableSync := lyrics.HasUsableSync(lines)
			if !usableSync {
				lines = nil
			}
			// Upgrade older plain-only cache entries once the provider can
			// supply synchronized lines; keep the cached plain fallback if the
			// provider still has no timed lyrics.
			if usableSync || !res.Available {
				rawLRC := ""
				if usableSync {
					rawLRC = provRes.SyncedLRC
				}
				out := lyrics.LyricsResult{
					TrackID:     trackID,
					PlainLyrics: provRes.PlainLyrics,
					Lines:       lines,
					IsSynced:    usableSync,
					Source:      provRes.Source,
					Available:   usableSync || strings.TrimSpace(provRes.PlainLyrics) != "",
				}
				_ = s.lyrics.SaveCache(ctx, out, rawLRC)
				return out
			}
		}
	}
	return res
}

func (s *Service) ScanLocalFolder(ctx context.Context, folderPath string) (library.ScanSummary, error) {
	if s.scanner == nil {
		return library.ScanSummary{}, fmt.Errorf("local library unavailable")
	}
	return s.scanner.ScanFolder(ctx, folderPath)
}

func (s *Service) SelectAndScanLocalFolder(ctx context.Context) (library.ScanSummary, error) {
	if s.folderPicker == nil {
		return library.ScanSummary{}, fmt.Errorf("native folder picker unavailable")
	}
	dir, err := s.folderPicker()
	if err != nil || strings.TrimSpace(dir) == "" {
		return library.ScanSummary{}, err
	}
	return s.ScanLocalFolder(ctx, dir)
}

func (s *Service) ListLocalTracks(ctx context.Context) ([]catalog.Track, error) {
	if s.repo == nil {
		return []catalog.Track{}, nil
	}
	return s.repo.ListTracks(ctx, "local")
}

func (s *Service) ListLocalFolders(ctx context.Context) ([]string, error) {
	if s.repo == nil {
		return []string{}, nil
	}
	return s.repo.ListLocalFolders(ctx)
}

func (s *Service) CreatePlaylist(ctx context.Context, title, description string) (catalog.Playlist, error) {
	if s.repo == nil {
		return catalog.Playlist{}, fmt.Errorf("database unavailable")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return catalog.Playlist{}, fmt.Errorf("playlist title cannot be empty")
	}
	id := fmt.Sprintf("pls-%d", time.Now().UnixNano())
	return s.repo.CreatePlaylist(ctx, id, title, strings.TrimSpace(description))
}

func (s *Service) AddTrackToPlaylist(ctx context.Context, playlistID string, track catalog.Track) error {
	if s.repo == nil {
		return fmt.Errorf("database unavailable")
	}
	if err := s.repo.UpsertTrack(ctx, track); err != nil {
		return err
	}
	if s.recEngine != nil && s.recEngine.Feedback() != nil {
		_ = s.recEngine.Feedback().RecordFeedback(ctx, track, recommendations.FeedbackAddPlaylist, 0, track.DurationMs, "")
	}
	return s.repo.AddTrackToPlaylist(ctx, playlistID, track.ID)
}

func (s *Service) RemoveTrackFromPlaylist(ctx context.Context, playlistID string, position int) error {
	if s.repo == nil {
		return fmt.Errorf("database unavailable")
	}
	return s.repo.RemoveTrackFromPlaylist(ctx, playlistID, position)
}

func (s *Service) ReorderPlaylistTracks(ctx context.Context, playlistID string, fromIndex, toIndex int) error {
	if s.repo == nil {
		return fmt.Errorf("database unavailable")
	}
	return s.repo.ReorderPlaylistTracks(ctx, playlistID, fromIndex, toIndex)
}

func (s *Service) RenamePlaylist(ctx context.Context, playlistID, title, description string) error {
	if s.repo == nil {
		return fmt.Errorf("database unavailable")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("playlist title cannot be empty")
	}
	return s.repo.RenamePlaylist(ctx, playlistID, title, strings.TrimSpace(description))
}

func (s *Service) DeletePlaylist(ctx context.Context, playlistID string) error {
	if s.repo == nil {
		return fmt.Errorf("database unavailable")
	}
	return s.repo.DeletePlaylist(ctx, playlistID)
}

func (s *Service) ToggleSaveAlbum(ctx context.Context, album catalog.Album) (bool, error) {
	if s.repo == nil {
		return false, fmt.Errorf("database unavailable")
	}
	if err := s.repo.UpsertAlbum(ctx, album); err != nil {
		return false, err
	}
	saved, err := s.repo.IsAlbumSaved(ctx, album.ID)
	if err != nil {
		return false, err
	}
	next := !saved
	if err := s.repo.SetAlbumSaved(ctx, album.ID, next); err != nil {
		return false, err
	}
	if s.recEngine != nil && s.recEngine.Repo() != nil {
		_ = s.recEngine.Repo().RecordAlbumSaved(ctx, album, next)
	}
	return next, nil
}

func (s *Service) IsAlbumSaved(ctx context.Context, albumID string) bool {
	if s.repo == nil || albumID == "" {
		return false
	}
	saved, err := s.repo.IsAlbumSaved(ctx, albumID)
	return err == nil && saved
}

func (s *Service) ListSavedAlbums(ctx context.Context) ([]catalog.Album, error) {
	if s.repo == nil {
		return []catalog.Album{}, nil
	}
	return s.repo.ListSavedAlbums(ctx)
}

func (s *Service) ToggleFollowArtist(ctx context.Context, artist catalog.Artist) (bool, error) {
	if s.repo == nil {
		return false, fmt.Errorf("database unavailable")
	}
	if err := s.repo.UpsertArtist(ctx, artist); err != nil {
		return false, err
	}
	saved, err := s.repo.IsArtistSaved(ctx, artist.ID)
	if err != nil {
		return false, err
	}
	next := !saved
	if err := s.repo.SetArtistSaved(ctx, artist.ID, next); err != nil {
		return false, err
	}
	if s.recEngine != nil && s.recEngine.Repo() != nil {
		_ = s.recEngine.Repo().RecordArtistFollowed(ctx, artist, next)
	}
	return next, nil
}

func (s *Service) IsArtistSaved(ctx context.Context, artistID string) bool {
	if s.repo == nil || artistID == "" {
		return false
	}
	saved, err := s.repo.IsArtistSaved(ctx, artistID)
	return err == nil && saved
}

func (s *Service) ListSavedArtists(ctx context.Context) ([]catalog.Artist, error) {
	if s.repo == nil {
		return []catalog.Artist{}, nil
	}
	return s.repo.ListSavedArtists(ctx)
}

func (s *Service) ListUserPlaylists(ctx context.Context) ([]catalog.Playlist, error) {
	if s.repo == nil {
		return []catalog.Playlist{}, nil
	}
	return s.repo.ListPlaylists(ctx)
}

func (s *Service) SetStreamingAuth(ctx context.Context, cookie string) (youtube.AuthStatus, error) {
	if s.yt == nil {
		return youtube.AuthStatus{}, errors.New("streaming adapter unavailable")
	}
	cookie = strings.TrimSpace(cookie)
	if cookie == "" || len(cookie) > 16384 || strings.ContainsAny(cookie, "\r\n\x00\"") {
		return youtube.AuthStatus{}, errors.New("invalid authentication cookie")
	}
	status, err := s.yt.SetAuthCookie(ctx, cookie)
	if err != nil {
		return youtube.AuthStatus{}, err
	}
	if err := darwinsecurity.SaveSecret(keychainCookieAccount, cookie); err != nil {
		_, _ = s.yt.ClearAuth(ctx)
		return youtube.AuthStatus{}, err
	}
	return status, nil
}

func (s *Service) ClearStreamingAuth(ctx context.Context) (youtube.AuthStatus, error) {
	_ = darwinsecurity.DeleteSecret(keychainCookieAccount)
	if s.yt == nil {
		return youtube.AuthStatus{}, nil
	}
	return s.yt.ClearAuth(ctx)
}

func (s *Service) GetStreamingAuthStatus(ctx context.Context) youtube.AuthStatus {
	if s.yt == nil {
		return youtube.AuthStatus{}
	}
	st, err := s.yt.AuthStatus(ctx)
	if err != nil {
		return youtube.AuthStatus{}
	}
	return st
}

// GetAccountStatus returns the active Google-linked Overtune account, device, and sync state.
func (s *Service) GetAccountStatus(ctx context.Context) auth.AccountStatus {
	if s.auth == nil {
		return auth.AccountStatus{}
	}
	return s.auth.GetAccountStatus(ctx)
}

// SignInWithGoogle initiates Google OAuth 2.0 / OIDC PKCE sign-in via the system browser.
func (s *Service) SignInWithGoogle(ctx context.Context) (auth.AccountStatus, error) {
	if s.auth == nil {
		return auth.AccountStatus{}, errors.New("account service unavailable")
	}
	st, err := s.auth.StartGoogleLogin(ctx)
	if err == nil && s.recEngine != nil {
		s.recEngine.InvalidateCache()
	}
	return st, err
}

// CancelGoogleSignIn cancels an in-progress Google sign-in browser flow.
func (s *Service) CancelGoogleSignIn() {
	if s.auth != nil {
		s.auth.CancelGoogleLogin()
	}
}

// SignOutGoogle revokes the active Overtune session and reverts to local-only scope
// without interrupting playback or disconnecting YouTube Music.
func (s *Service) SignOutGoogle(ctx context.Context) (auth.AccountStatus, error) {
	if s.auth == nil {
		return auth.AccountStatus{}, nil
	}
	st, err := s.auth.SignOut(ctx)
	if s.recEngine != nil {
		s.recEngine.InvalidateCache()
	}
	return st, err
}

// SyncAccountNow reconciles pending offline personalization mutations for the signed-in account.
func (s *Service) SyncAccountNow(ctx context.Context) auth.SyncStatus {
	if s.auth == nil {
		return auth.SyncStatus{}
	}
	return s.auth.SyncNow(ctx)
}

func (s *Service) GetAudioCacheStats() mediacore.CacheStats {
	if s.mediaCore == nil {
		return mediacore.CacheStats{}
	}
	st, err := s.mediaCore.CacheStats()
	if err != nil {
		return mediacore.CacheStats{}
	}
	return st
}

func (s *Service) ClearAudioCache() error {
	if s.mediaCore == nil {
		return nil
	}
	return s.mediaCore.ClearCache()
}

func (s *Service) HandleSystemWake() {
	if s.engine != nil {
		s.engine.HandleSystemWake()
	}
	if s.mediaCore != nil {
		s.mediaCore.HandleWake()
	}
}

// Shutdown cleanly closes the audio engine, Rust Media Core, streaming adapter, and database.
func (s *Service) Shutdown() {
	if s.smartQueue != nil {
		s.smartQueue.CancelInFlight()
	}
	s.playback.Close()
	if s.engine != nil {
		_ = s.engine.Close()
	}
	if s.mediaCore != nil {
		_ = s.mediaCore.Close()
	}
	if s.ytClient != nil {
		_ = s.ytClient.Close()
	}
	if s.auth != nil {
		s.auth.Shutdown()
	}
	if s.db != nil {
		_ = s.db.Close()
	}
}
