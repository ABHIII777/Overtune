package youtube

import (
	"context"
	"errors"
	"time"

	"overtune/internal/catalog"
)

type rpcCaller interface {
	Call(ctx context.Context, method string, params map[string]any, out any) error
	Health(ctx context.Context) (HealthStatus, error)
}

// Provider implements catalog.MusicProvider backed by either the Kotlin
// streaming adapter or the pure-Go DirectInnerTubeClient.
type Provider struct {
	client     rpcCaller
	maxRetries int
}

// NewProvider creates a YouTube Music provider using the given AdapterClient.
func NewProvider(client *AdapterClient) *Provider {
	return &Provider{
		client:     client,
		maxRetries: 2,
	}
}

// NewDirectProvider creates a YouTube Music provider using the pure-Go InnerTube HTTP client.
func NewDirectProvider() *Provider {
	return &Provider{
		client:     NewDirectInnerTubeClient(),
		maxRetries: 1,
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
	if err == nil {
		normalizeSearchResults(&res)
	}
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

func (p *Provider) GetTrack(_ context.Context, _ string) (catalog.Track, error) {
	return catalog.Track{}, catalog.ErrNotFound
}

func (p *Provider) SearchContinuation(ctx context.Context, query, continuation string) (catalog.SearchResults, error) {
	var res catalog.SearchResults
	err := p.callWithRetry(ctx, "search", map[string]any{"query": query, "continuation": continuation}, &res)
	if err == nil {
		normalizeSearchResults(&res)
	}
	return res, err
}

func normalizeSearchResults(res *catalog.SearchResults) {
	for i := range res.Tracks {
		catalog.NormalizeTrackArtists(&res.Tracks[i])
	}
	for i := range res.Albums {
		catalog.NormalizeAlbumArtists(&res.Albums[i])
	}
}

func (p *Provider) SearchSuggestions(ctx context.Context, query string) ([]string, error) {
	var out []string
	err := p.callWithRetry(ctx, "searchSuggestions", map[string]any{"query": query}, &out)
	if out == nil {
		out = []string{}
	}
	return out, err
}

func (p *Provider) SearchPlaylists(ctx context.Context, query string) ([]catalog.Playlist, error) {
	var out []catalog.Playlist
	err := p.callWithRetry(ctx, "searchPlaylists", map[string]any{"query": query}, &out)
	if out == nil {
		out = []catalog.Playlist{}
	}
	return out, err
}

func (p *Provider) GetRadio(ctx context.Context, trackID string) ([]catalog.Track, error) {
	var out []catalog.Track
	err := p.callWithRetry(ctx, "getRadio", map[string]any{"id": trackID}, &out)
	if out == nil {
		out = []catalog.Track{}
	}
	return out, err
}

func (p *Provider) ResolveTrack(ctx context.Context, id string) (catalog.MediaSource, error) {
	return p.ResolveTrackWithQuality(ctx, id, "high")
}

func (p *Provider) ResolveTrackWithQuality(ctx context.Context, id, quality string) (catalog.MediaSource, error) {
	var media catalog.MediaSource
	err := p.callWithRetry(ctx, "resolveTrack", map[string]any{"id": id, "quality": quality}, &media)
	return media, err
}

type ProviderLyrics struct {
	TrackID     string `json:"trackId"`
	PlainLyrics string `json:"plainLyrics"`
	SyncedLRC   string `json:"syncedLrc"`
	Source      string `json:"source"`
	Available   bool   `json:"available"`
}

func (p *Provider) GetLyrics(ctx context.Context, trackID string) (ProviderLyrics, error) {
	var res ProviderLyrics
	err := p.callWithRetry(ctx, "getLyrics", map[string]any{"id": trackID}, &res)
	return res, err
}

type AuthStatus struct {
	Authenticated  bool `json:"authenticated"`
	HasVisitorData bool `json:"hasVisitorData"`
}

func (p *Provider) SetAuthCookie(ctx context.Context, cookie string) (AuthStatus, error) {
	var status AuthStatus
	err := p.client.Call(ctx, "setAuth", map[string]any{"cookie": cookie}, &status)
	return status, err
}

func (p *Provider) ClearAuth(ctx context.Context) (AuthStatus, error) {
	var status AuthStatus
	err := p.client.Call(ctx, "clearAuth", nil, &status)
	return status, err
}

func (p *Provider) AuthStatus(ctx context.Context) (AuthStatus, error) {
	var status AuthStatus
	err := p.client.Call(ctx, "authStatus", nil, &status)
	return status, err
}

func (p *Provider) Health(ctx context.Context) (HealthStatus, error) {
	return p.client.Health(ctx)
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
