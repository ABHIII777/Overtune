package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"overtune/internal/audio"
	"overtune/internal/catalog"
	"overtune/internal/library"
	"overtune/internal/lyrics"
	darwinaudio "overtune/internal/platform/darwin/audio"
	"overtune/internal/playback"
	"overtune/internal/storage"
	"overtune/internal/storage/repositories"
	"overtune/internal/transition"
)

// AppInfo describes the running application metadata and subsystem readiness.
type AppInfo struct {
	Name             string `json:"name"`
	Version          string `json:"version"`
	Phase            string `json:"phase"`
	CatalogSource    string `json:"catalogSource"`
	AudioEngineReady bool   `json:"audioEngineReady"`
}

// Service is the Wails-bound backend facade exposed to the React frontend.
// It delegates to focused internal subsystems without leaking provider details.
type Service struct {
	catalog  *catalog.Service
	mock     *catalog.MockProvider
	playback *playback.Controller
	db       *sql.DB
	repo     *repositories.LibraryRepository
	scanner  *library.Scanner
	lyrics   *lyrics.Service
	engine   *playback.Engine
}

// NewService constructs the application service and wires internal subsystems.
func NewService(onPlaybackChange playback.StateListener) *Service {
	mockProvider := catalog.NewMockProvider()
	catalogService := catalog.NewService(mockProvider)
	playbackController := playback.NewController(onPlaybackChange)

	dbPath := defaultDBPath()
	db, err := storage.OpenSQLite(dbPath)
	if err != nil {
		db, _ = storage.OpenSQLite(":memory:")
	}

	var repo *repositories.LibraryRepository
	var scanner *library.Scanner
	var lyricsSvc *lyrics.Service
	if db != nil {
		repo = repositories.NewLibraryRepository(db)
		scanner = library.NewScanner(repo, "ffprobe")
		lyricsSvc = lyrics.NewService(db)
	}

	eng := playback.NewEngine(audio.NewFFmpegDecoder("ffmpeg"), darwinaudio.NewCoreAudioOutput())
	playbackController.AttachAudioEngine(eng, func(ctx context.Context, track catalog.Track, _ bool) (playback.ResolvedStream, error) {
		if track.SourceType == "local" && repo != nil {
			p, err := repo.ResolveLocalPath(ctx, track.ID)
			return playback.ResolvedStream{URL: p}, err
		}
		return playback.ResolvedStream{}, fmt.Errorf("no direct audio stream for %s", track.ID)
	})

	return &Service{
		catalog:  catalogService,
		mock:     mockProvider,
		playback: playbackController,
		db:       db,
		repo:     repo,
		scanner:  scanner,
		lyrics:   lyricsSvc,
		engine:   eng,
	}
}

func defaultDBPath() string {
	cfg, err := os.UserConfigDir()
	if err != nil || cfg == "" {
		return ":memory:"
	}
	return filepath.Join(cfg, "Overtune", "overtune.db")
}

func (s *Service) GetAppInfo() AppInfo {
	return AppInfo{
		Name:             "Overtune",
		Version:          "0.1.0",
		Phase:            "Phase 8 — Complete",
		CatalogSource:    "mock+local",
		AudioEngineReady: s.playback.State().AudioEngineReady,
	}
}

func (s *Service) GetHome(ctx context.Context) (catalog.HomeFeed, error) {
	return s.catalog.GetHome(ctx)
}

func (s *Service) GetExplore(ctx context.Context) (catalog.ExploreFeed, error) {
	return s.catalog.GetExplore(ctx)
}

func (s *Service) Search(ctx context.Context, query string) (catalog.SearchResults, error) {
	return s.catalog.Search(ctx, query)
}

func (s *Service) GetAlbum(ctx context.Context, id string) (catalog.Album, error) {
	return s.catalog.GetAlbum(ctx, id)
}

func (s *Service) GetArtist(ctx context.Context, id string) (catalog.Artist, error) {
	return s.catalog.GetArtist(ctx, id)
}

func (s *Service) GetPlaylist(ctx context.Context, id string) (catalog.Playlist, error) {
	return s.catalog.GetPlaylist(ctx, id)
}

func (s *Service) GetPlaybackState() playback.State {
	return s.playback.State()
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
		_ = s.repo.RecordHistory(ctx, track.ID)
	}

	return s.playback.PlayTrack(track, queue), nil
}

func (s *Service) lookupTrack(ctx context.Context, trackID string) (catalog.Track, error) {
	if t, err := s.catalog.GetTrack(ctx, trackID); err == nil {
		return t, nil
	}
	if s.repo != nil {
		tracks, err := s.repo.ListTracks(ctx, "")
		if err == nil {
			for _, t := range tracks {
				if t.ID == trackID {
					return t, nil
				}
			}
		}
	}
	return catalog.Track{}, catalog.ErrNotFound
}

func (s *Service) TogglePlayPause() playback.State {
	return s.playback.TogglePlayPause()
}

func (s *Service) NextTrack() playback.State {
	return s.playback.Next()
}

func (s *Service) PreviousTrack() playback.State {
	return s.playback.Previous()
}

func (s *Service) Seek(positionMs int64) playback.State {
	return s.playback.Seek(positionMs)
}

func (s *Service) SetVolume(volume float64) playback.State {
	return s.playback.SetVolume(volume)
}

func (s *Service) ToggleMute() playback.State {
	return s.playback.ToggleMute()
}

func (s *Service) ToggleShuffle() playback.State {
	return s.playback.ToggleShuffle()
}

func (s *Service) CycleRepeat() playback.State {
	return s.playback.CycleRepeat()
}

func (s *Service) SetTransitionMode(mode string) playback.State {
	return s.playback.SetTransitionMode(playback.TransitionMode(mode))
}

func (s *Service) AddToQueue(ctx context.Context, trackID string) (playback.State, error) {
	track, err := s.lookupTrack(ctx, trackID)
	if err != nil {
		return s.playback.State(), err
	}
	return s.playback.AddToQueue(track), nil
}

func (s *Service) RemoveFromQueue(index int) playback.State {
	return s.playback.RemoveFromQueue(index)
}

func (s *Service) ClearQueue() playback.State {
	return s.playback.ClearQueue()
}

func (s *Service) ToggleLike(ctx context.Context, trackID string) (catalog.Track, error) {
	updated, err := s.mock.ToggleLike(trackID)
	if err != nil {
		return catalog.Track{}, err
	}
	if s.repo != nil {
		_ = s.repo.UpsertTrack(ctx, updated)
		_ = s.repo.SetLiked(ctx, updated.ID, updated.IsLiked)
	}
	s.playback.SyncLikedTrack(updated)
	return updated, nil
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
	var loaded transition.FlowSettings
	if json.Unmarshal([]byte(raw), &loaded) != nil {
		return defaults
	}
	return loaded
}

func (s *Service) UpdateFlowSettings(ctx context.Context, settings transition.FlowSettings) transition.FlowSettings {
	if s.repo != nil {
		if b, err := json.Marshal(settings); err == nil {
			_ = s.repo.SetSetting(ctx, "flow_settings", string(b))
		}
	}
	return settings
}

func (s *Service) GetLyrics(ctx context.Context, trackID string) lyrics.LyricsResult {
	if s.lyrics == nil {
		return lyrics.LyricsResult{TrackID: trackID, Lines: []lyrics.LyricLine{}}
	}
	var localPath string
	if s.repo != nil {
		localPath, _ = s.repo.ResolveLocalPath(ctx, trackID)
	}
	return s.lyrics.GetLyrics(ctx, trackID, localPath)
}

func (s *Service) ScanLocalFolder(ctx context.Context, folderPath string) (library.ScanSummary, error) {
	if s.scanner == nil {
		return library.ScanSummary{}, fmt.Errorf("local library unavailable")
	}
	return s.scanner.ScanFolder(ctx, folderPath)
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
	id := fmt.Sprintf("pls-%d", time.Now().UnixNano())
	return s.repo.CreatePlaylist(ctx, id, title, description)
}

func (s *Service) ListUserPlaylists(ctx context.Context) ([]catalog.Playlist, error) {
	if s.repo == nil {
		return []catalog.Playlist{}, nil
	}
	return s.repo.ListPlaylists(ctx)
}

// Shutdown cleanly closes the audio engine and database.
func (s *Service) Shutdown() {
	if s.engine != nil {
		_ = s.engine.Close()
	}
	if s.db != nil {
		_ = s.db.Close()
	}
}
