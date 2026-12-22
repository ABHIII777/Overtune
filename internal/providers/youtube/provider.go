package youtube

import (
	"context"
	"errors"
	"time"

	"overtune/internal/catalog"
)

// Provider implements catalog.MusicProvider backed by the Kotlin streaming adapter.
type Provider struct {
	client     *AdapterClient
	maxRetries int
}

// NewProvider creates a YouTube Music provider using the given AdapterClient.
func NewProvider(client *AdapterClient) *Provider {
	return &Provider{
		client:     client,
		maxRetries: 2,
	}
}

func (p *Provider) GetHome(ctx context.Context) (catalog.HomeFeed, error) {
	var feed catalog.HomeFeed
	err := p.callWithRetry(ctx, "getHome", nil, &feed)
	return feed, err
}

func (p *Provider) GetExplore(ctx context.Context) (catalog.ExploreFeed, error) {
	var feed catalog.ExploreFeed
	err := p.callWithRetry(ctx, "getExplore", nil, &feed)
	return feed, err
}

func (p *Provider) Search(ctx context.Context, query string) (catalog.SearchResults, error) {
	var res catalog.SearchResults
	err := p.callWithRetry(ctx, "search", map[string]any{"query": query}, &res)
	return res, err
}

func (p *Provider) GetAlbum(ctx context.Context, id string) (catalog.Album, error) {
	var album catalog.Album
	err := p.callWithRetry(ctx, "getAlbum", map[string]any{"id": id}, &album)
	return album, err
}

func (p *Provider) GetArtist(ctx context.Context, id string) (catalog.Artist, error) {
	var artist catalog.Artist
	err := p.callWithRetry(ctx, "getArtist", map[string]any{"id": id}, &artist)
	return artist, err
}

func (p *Provider) GetPlaylist(ctx context.Context, id string) (catalog.Playlist, error) {
	var playlist catalog.Playlist
	err := p.callWithRetry(ctx, "getPlaylist", map[string]any{"id": id}, &playlist)
	return playlist, err
}

func (p *Provider) GetTrack(_ context.Context, id string) (catalog.Track, error) {
	return catalog.Track{ID: id, SourceType: "youtube"}, nil
}

func (p *Provider) ResolveTrack(ctx context.Context, id string) (catalog.MediaSource, error) {
	var media catalog.MediaSource
	err := p.callWithRetry(ctx, "resolveTrack", map[string]any{"id": id}, &media)
	return media, err
}

func (p *Provider) callWithRetry(ctx context.Context, method string, params map[string]any, out any) error {
	var lastErr error
	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := p.client.Call(ctx, method, params, out)
		if err == nil {
			return nil
		}
		lastErr = err

		var rpcErr *RPCError
		if !errors.As(err, &rpcErr) || !rpcErr.Retryable {
			return err
		}

		backoff := time.Duration(attempt+1) * 150 * time.Millisecond
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
	}
	return lastErr
}
