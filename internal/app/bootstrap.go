package app

import (
	"context"

	"overtune/internal/catalog"
	"overtune/internal/playback"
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
}

// NewService constructs the application service and wires initial subsystems.
func NewService(onPlaybackChange playback.StateListener) *Service {
	mockProvider := catalog.NewMockProvider()
	catalogService := catalog.NewService(mockProvider)
	playbackController := playback.NewController(onPlaybackChange)

	return &Service{
		catalog:  catalogService,
		mock:     mockProvider,
		playback: playbackController,
	}
}

func (s *Service) GetAppInfo() AppInfo {
	return AppInfo{
		Name:             "Overtune",
		Version:          "0.1.0",
		Phase:            "Phase 1 — Foundation",
		CatalogSource:    "mock",
		AudioEngineReady: false,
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
	track, err := s.catalog.GetTrack(ctx, trackID)
	if err != nil {
		return s.playback.State(), err
	}

	var queue []catalog.Track
	for _, id := range queueIDs {
		t, err := s.catalog.GetTrack(ctx, id)
		if err == nil {
			queue = append(queue, t)
		}
	}

	return s.playback.PlayTrack(track, queue), nil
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
	track, err := s.catalog.GetTrack(ctx, trackID)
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

func (s *Service) ToggleLike(trackID string) (catalog.Track, error) {
	updated, err := s.mock.ToggleLike(trackID)
	if err != nil {
		return catalog.Track{}, err
	}
	s.playback.SyncLikedTrack(updated)
	return updated, nil
}
