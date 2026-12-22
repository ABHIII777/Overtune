package catalog

import "context"

// Service coordinates catalog queries across the configured MusicProvider.
type Service struct {
	provider MusicProvider
}

// NewService creates a catalog Service backed by provider.
func NewService(provider MusicProvider) *Service {
	return &Service{provider: provider}
}

func (s *Service) GetHome(ctx context.Context) (HomeFeed, error) {
	return s.provider.GetHome(ctx)
}

func (s *Service) GetExplore(ctx context.Context) (ExploreFeed, error) {
	return s.provider.GetExplore(ctx)
}

func (s *Service) Search(ctx context.Context, query string) (SearchResults, error) {
	return s.provider.Search(ctx, query)
}

func (s *Service) GetAlbum(ctx context.Context, id string) (Album, error) {
	return s.provider.GetAlbum(ctx, id)
}

func (s *Service) GetArtist(ctx context.Context, id string) (Artist, error) {
	return s.provider.GetArtist(ctx, id)
}

func (s *Service) GetPlaylist(ctx context.Context, id string) (Playlist, error) {
	return s.provider.GetPlaylist(ctx, id)
}

func (s *Service) GetTrack(ctx context.Context, id string) (Track, error) {
	return s.provider.GetTrack(ctx, id)
}

func (s *Service) ResolveTrack(ctx context.Context, id string) (MediaSource, error) {
	return s.provider.ResolveTrack(ctx, id)
}
