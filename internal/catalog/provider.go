package catalog

import "context"

// MusicProvider defines the boundary between the catalog service and any
// streaming or local music source implementation.
type MusicProvider interface {
	GetHome(ctx context.Context) (HomeFeed, error)
	GetExplore(ctx context.Context) (ExploreFeed, error)
	Search(ctx context.Context, query string) (SearchResults, error)
	GetAlbum(ctx context.Context, id string) (Album, error)
	GetArtist(ctx context.Context, id string) (Artist, error)
	GetPlaylist(ctx context.Context, id string) (Playlist, error)
	GetTrack(ctx context.Context, id string) (Track, error)
	ResolveTrack(ctx context.Context, id string) (MediaSource, error)
}
