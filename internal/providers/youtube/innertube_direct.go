package youtube

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"overtune/internal/catalog"
)

const (
	ytMusicBaseURL = "https://music.youtube.com/youtubei/v1"
	ytMusicOrigin  = "https://music.youtube.com"
	ytWebUA        = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"
	ytIOSUA        = "com.google.ios.youtube/20.10.4 (iPhone16,2; U; CPU iOS 18_3_2 like Mac OS X; en_US)"
	ytAndroidUA    = "com.google.android.apps.youtube.vr.oculus/1.56.21 (Linux; U; Android 12; en_US)"
)

var accentPalette = []string{"#E9B995", "#38bdf8", "#a78bfa", "#34d399", "#fb7185", "#f59e0b"}

// DirectInnerTubeClient is a pure-Go YouTube Music InnerTube client used when
// the external Kotlin/JVM adapter is unavailable (e.g. on Android).
type DirectInnerTubeClient struct {
	httpClient  *http.Client
	mu          sync.RWMutex
	cookie      string
	visitorData string
}

// NewDirectInnerTubeClient creates a pure-Go InnerTube client.
func NewDirectInnerTubeClient() *DirectInnerTubeClient {
	return &DirectInnerTubeClient{
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (d *DirectInnerTubeClient) Health(_ context.Context) (HealthStatus, error) {
	return HealthStatus{
		Status: "ok",
	}, nil
}

func (d *DirectInnerTubeClient) Call(ctx context.Context, method string, params map[string]any, out any) error {
	p := params
	if p == nil {
		p = map[string]any{}
	}

	var res any
	var err error
	switch method {
	case "getHome":
		res, err = d.getHome(ctx)
	case "getExplore":
		res, err = d.getExplore(ctx)
	case "search":
		q, _ := p["query"].(string)
		cont, _ := p["continuation"].(string)
		res, err = d.search(ctx, q, cont)
	case "searchSuggestions":
		q, _ := p["query"].(string)
		res, err = d.searchSuggestions(ctx, q)
	case "searchPlaylists":
		q, _ := p["query"].(string)
		res, err = d.searchPlaylists(ctx, q)
	case "getAlbum":
		id, _ := p["id"].(string)
		res, err = d.getAlbum(ctx, id)
	case "getArtist":
		id, _ := p["id"].(string)
		res, err = d.getArtist(ctx, id)
	case "getPlaylist":
		id, _ := p["id"].(string)
		res, err = d.getPlaylist(ctx, id)
	case "getRadio":
		id, _ := p["id"].(string)
		res, err = d.getRadio(ctx, id)
	case "getLyrics":
		id, _ := p["id"].(string)
		res, err = d.getLyrics(ctx, id)
	case "resolveTrack":
		id, _ := p["id"].(string)
		quality, _ := p["quality"].(string)
		res, err = d.resolveTrack(ctx, id, quality)
	case "setAuth":
		c, _ := p["cookie"].(string)
		d.mu.Lock()
		d.cookie = strings.TrimSpace(c)
		d.mu.Unlock()
		res = d.authStatus()
	case "clearAuth":
		d.mu.Lock()
		d.cookie = ""
		d.mu.Unlock()
		res = d.authStatus()
	case "authStatus":
		res = d.authStatus()
	default:
		return &RPCError{Code: -32601, Message: "Method not found: " + method, Category: "method_not_found"}
	}
	if err != nil {
		return err
	}
	if out == nil || res == nil {
		return nil
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func (d *DirectInnerTubeClient) authStatus() AuthStatus {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return AuthStatus{
		Authenticated:  d.cookie != "",
		HasVisitorData: d.visitorData != "",
	}
}

func webRemixContext() map[string]any {
	return map[string]any{
		"client": map[string]any{
			"clientName":    "WEB_REMIX",
			"clientVersion": "1.20250317.01.00",
			"hl":            "en",
			"gl":            "US",
		},
	}
}

func (d *DirectInnerTubeClient) postJSON(ctx context.Context, endpoint string, payload map[string]any, ua string) (map[string]any, error) {
	if ua == "" {
		ua = ytWebUA
	}
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ytMusicBaseURL+"/"+endpoint+"?prettyPrint=false", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Origin", ytMusicOrigin)
	req.Header.Set("Referer", ytMusicOrigin+"/")

	d.mu.RLock()
	vd := d.visitorData
	cookie := d.cookie
	d.mu.RUnlock()

	if vd != "" {
		req.Header.Set("X-Goog-Visitor-Id", vd)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
		if sapisid := extractSapisid(cookie); sapisid != "" {
			ts := time.Now().Unix()
			sum := sha1.Sum([]byte(fmt.Sprintf("%d %s %s", ts, sapisid, ytMusicOrigin)))
			req.Header.Set("Authorization", fmt.Sprintf("SAPISIDHASH %d_%s", ts, hex.EncodeToString(sum[:])))
			req.Header.Set("X-Origin", ytMusicOrigin)
		}
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, &RPCError{Code: -32001, Message: err.Error(), Category: "network", Retryable: true}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, &RPCError{Code: -32001, Message: err.Error(), Category: "network", Retryable: true}
	}
	if resp.StatusCode == 429 {
		return nil, &RPCError{Code: -32002, Message: "rate limited", Category: "rate_limited", Retryable: true}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &RPCError{Code: -32003, Message: fmt.Sprintf("HTTP %d", resp.StatusCode), Category: "upstream", Retryable: resp.StatusCode >= 500}
	}

	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, &RPCError{Code: -32005, Message: err.Error(), Category: "parse_error"}
	}
	if rc := jObj(parsed, "responseContext"); rc != nil {
		if newVD := jStr(rc, "visitorData"); newVD != "" {
			d.mu.Lock()
			if d.visitorData == "" {
				d.visitorData = newVD
			}
			d.mu.Unlock()
		}
	}
	return parsed, nil
}

func extractSapisid(cookie string) string {
	for _, part := range strings.Split(cookie, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && (kv[0] == "SAPISID" || kv[0] == "__Secure-3PAPISID") {
			return strings.TrimSpace(kv[1])
		}
	}
	return ""
}

func (d *DirectInnerTubeClient) getHome(ctx context.Context) (catalog.HomeFeed, error) {
	homeRoot, err := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": "FEmusic_home",
	}, ytWebUA)
	if err != nil {
		return catalog.HomeFeed{}, err
	}
	feed := parseBrowseHome(homeRoot)
	if chartsRoot, cErr := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": "FEmusic_charts",
	}, ytWebUA); cErr == nil {
		charts := parseBrowseHome(chartsRoot)
		if len(charts.QuickPicks) > 0 {
			feed.QuickPicks = charts.QuickPicks
		}
	}
	return feed, nil
}

func (d *DirectInnerTubeClient) getExplore(ctx context.Context) (catalog.ExploreFeed, error) {
	root, err := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": "FEmusic_explore",
	}, ytWebUA)
	if err != nil {
		return catalog.ExploreFeed{}, err
	}
	home := parseBrowseHome(root)
	out := catalog.ExploreFeed{
		TopTracks:   home.QuickPicks,
		NewReleases: home.FeaturedAlbums,
	}
	if chartsRoot, cErr := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": "FEmusic_charts",
	}, ytWebUA); cErr == nil {
		charts := parseBrowseHome(chartsRoot)
		if len(charts.QuickPicks) > 0 {
			out.TopTracks = charts.QuickPicks
		}
	}
	for i, pl := range home.MoodPlaylists {
		out.Moods = append(out.Moods, catalog.MoodCategory{
			ID:          pl.ID,
			Title:       pl.Title,
			AccentColor: accentPalette[i%len(accentPalette)],
		})
	}
	return out, nil
}

func (d *DirectInnerTubeClient) search(ctx context.Context, query, continuation string) (catalog.SearchResults, error) {
	if strings.TrimSpace(query) == "" {
		return catalog.SearchResults{}, nil
	}
	if continuation != "" {
		root, err := d.postJSON(ctx, "search", map[string]any{
			"context":      webRemixContext(),
			"continuation": continuation,
		}, ytWebUA)
		if err != nil {
			return catalog.SearchResults{}, err
		}
		return parseSearchRoot(root), nil
	}
	root, err := d.postJSON(ctx, "search", map[string]any{
		"context": webRemixContext(),
		"query":   query,
	}, ytWebUA)
	if err != nil {
		return catalog.SearchResults{}, err
	}
	return parseSearchRoot(root), nil
}

func (d *DirectInnerTubeClient) searchPlaylists(ctx context.Context, query string) ([]catalog.Playlist, error) {
	root, err := d.postJSON(ctx, "search", map[string]any{
		"context": webRemixContext(),
		"query":   query,
		"params":  "EgeKAoQBABgBQAM%3D",
	}, ytWebUA)
	if err != nil {
		return nil, err
	}
	return parseSearchRoot(root).Playlists, nil
}

func (d *DirectInnerTubeClient) searchSuggestions(ctx context.Context, query string) ([]string, error) {
	if strings.TrimSpace(query) == "" {
		return []string{}, nil
	}
	root, err := d.postJSON(ctx, "music/get_search_suggestions", map[string]any{
		"context": webRemixContext(),
		"input":   query,
	}, ytWebUA)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, sec := range jArr(root, "contents") {
		sm, _ := sec.(map[string]any)
		sr := jObj(sm, "searchSuggestionsSectionRenderer")
		for _, item := range jArr(sr, "contents") {
			im, _ := item.(map[string]any)
			if ssr := jObj(im, "searchSuggestionRenderer"); ssr != nil {
				if txt := runsText(jObj(ssr, "suggestion")); txt != "" {
					out = append(out, txt)
				}
			}
		}
	}
	return out, nil
}

func (d *DirectInnerTubeClient) getAlbum(ctx context.Context, id string) (catalog.Album, error) {
	root, err := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": id,
	}, ytWebUA)
	if err != nil {
		return catalog.Album{}, err
	}
	return parseAlbumRoot(id, root), nil
}

func (d *DirectInnerTubeClient) getArtist(ctx context.Context, id string) (catalog.Artist, error) {
	root, err := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": id,
	}, ytWebUA)
	if err != nil {
		return catalog.Artist{}, err
	}
	return parseArtistRoot(id, root), nil
}

func (d *DirectInnerTubeClient) getPlaylist(ctx context.Context, id string) (catalog.Playlist, error) {
	browseID := id
	if !strings.HasPrefix(browseID, "VL") && !strings.HasPrefix(browseID, "PL") && !strings.HasPrefix(browseID, "RD") {
		browseID = "VL" + id
	} else if strings.HasPrefix(browseID, "PL") {
		browseID = "VL" + browseID
	}
	root, err := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": browseID,
	}, ytWebUA)
	if err != nil {
		return catalog.Playlist{}, err
	}
	return parsePlaylistRoot(id, root), nil
}

func (d *DirectInnerTubeClient) getRadio(ctx context.Context, videoID string) ([]catalog.Track, error) {
	root, err := d.postJSON(ctx, "next", map[string]any{
		"context":    webRemixContext(),
		"videoId":    videoID,
		"playlistId": "RDAMVM" + videoID,
		"isAudioOnly": true,
	}, ytWebUA)
	if err != nil {
		return nil, err
	}
	return parseNextTracks(root), nil
}

func (d *DirectInnerTubeClient) getLyrics(ctx context.Context, videoID string) (ProviderLyrics, error) {
	nextRoot, err := d.postJSON(ctx, "next", map[string]any{
		"context":     webRemixContext(),
		"videoId":     videoID,
		"isAudioOnly": true,
	}, ytWebUA)
	if err != nil {
		return ProviderLyrics{TrackID: videoID}, err
	}
	browseID := findLyricsBrowseID(nextRoot)
	if browseID == "" {
		return ProviderLyrics{TrackID: videoID, Available: false}, nil
	}
	browseRoot, err := d.postJSON(ctx, "browse", map[string]any{
		"context":  webRemixContext(),
		"browseId": browseID,
	}, ytWebUA)
	if err != nil {
		return ProviderLyrics{TrackID: videoID}, err
	}
	return parseLyricsRoot(videoID, browseRoot), nil
}

func (d *DirectInnerTubeClient) resolveTrack(ctx context.Context, videoID, quality string) (catalog.MediaSource, error) {
	clients := []struct {
		name    string
		version string
		ua      string
		extra   map[string]any
	}{
		{
			name:    "IOS",
			version: "20.10.4",
			ua:      ytIOSUA,
			extra:   map[string]any{"deviceModel": "iPhone16,2", "osName": "iPhone", "osVersion": "18.3.2.22D82"},
		},
		{
			name:    "ANDROID_VR",
			version: "1.56.21",
			ua:      ytAndroidUA,
			extra:   map[string]any{"androidSdkVersion": 32, "deviceMake": "Oculus", "deviceModel": "Quest 3"},
		},
	}

	var lastErr error
	for _, cl := range clients {
		clientInfo := map[string]any{
			"clientName":    cl.name,
			"clientVersion": cl.version,
			"hl":            "en",
			"gl":            "US",
		}
		for k, v := range cl.extra {
			clientInfo[k] = v
		}
		root, err := d.postJSON(ctx, "player", map[string]any{
			"context": map[string]any{"client": clientInfo},
			"videoId": videoID,
			"contentCheckOk": true,
			"racyCheckOk":    true,
		}, cl.ua)
		if err != nil {
			lastErr = err
			continue
		}
		if src, ok := pickBestAudioFormat(videoID, root, cl.ua, quality); ok {
			return src, nil
		}
	}
	if lastErr != nil {
		return catalog.MediaSource{}, lastErr
	}
	return catalog.MediaSource{}, fmt.Errorf("no direct playable audio stream for %s", videoID)
}

func pickBestAudioFormat(videoID string, root map[string]any, ua, quality string) (catalog.MediaSource, bool) {
	sd := jObj(root, "streamingData")
	if sd == nil {
		return catalog.MediaSource{}, false
	}
	var best map[string]any
	bestScore := -1
	for _, rawFmt := range jArr(sd, "adaptiveFormats") {
		f, _ := rawFmt.(map[string]any)
		if f == nil {
			continue
		}
		mime := jStr(f, "mimeType")
		streamURL := jStr(f, "url")
		if !strings.HasPrefix(mime, "audio/") || streamURL == "" {
			continue
		}
		bitrate := jInt(f, "bitrate")
		score := bitrate
		if strings.Contains(mime, "mp4a") {
			score += 50000 // Android MediaPlayer & ExoPlayer handle AAC/MP4 cleanly
		}
		if quality == "low" && bitrate > 96000 {
			score -= bitrate / 2
		}
		if score > bestScore {
			bestScore = score
			best = f
		}
	}
	if best == nil {
		return catalog.MediaSource{}, false
	}
	durMs := jInt64(best, "approxDurationMs")
	if durMs == 0 {
		if vd := jObj(root, "videoDetails"); vd != nil {
			if sec, err := strconv.ParseInt(jStr(vd, "lengthSeconds"), 10, 64); err == nil {
				durMs = sec * 1000
			}
		}
	}
	return catalog.MediaSource{
		TrackID:    videoID,
		URL:        jStr(best, "url"),
		Headers:    map[string]string{"User-Agent": ua},
		MimeType:   jStr(best, "mimeType"),
		BitrateBps: jInt(best, "bitrate"),
		DurationMs: durMs,
	}, true
}

// --- JSON Traversal & Catalog Parsers ---

func jObj(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	v, _ := m[key].(map[string]any)
	return v
}

func jArr(m map[string]any, key string) []any {
	if m == nil {
		return nil
	}
	v, _ := m[key].([]any)
	return v
}

func jStr(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func jInt(m map[string]any, key string) int {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, _ := strconv.Atoi(v)
		return n
	}
	return 0
}

func jInt64(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return 0
}

func runsText(obj map[string]any) string {
	if obj == nil {
		return ""
	}
	if s := jStr(obj, "simpleText"); s != "" {
		return s
	}
	var b strings.Builder
	for _, r := range jArr(obj, "runs") {
		if rm, ok := r.(map[string]any); ok {
			b.WriteString(jStr(rm, "text"))
		}
	}
	return b.String()
}

var googleThumbSizeRe = regexp.MustCompile(`=w\d+-h\d+[^&\s]*`)

func highResThumbFromObj(obj map[string]any) string {
	if obj == nil {
		return ""
	}
	thumbs := jArr(obj, "thumbnails")
	if len(thumbs) == 0 {
		if tr := jObj(obj, "musicThumbnailRenderer"); tr != nil {
			thumbs = jArr(jObj(tr, "thumbnail"), "thumbnails")
		}
	}
	if len(thumbs) == 0 {
		return ""
	}
	last, _ := thumbs[len(thumbs)-1].(map[string]any)
	raw := jStr(last, "url")
	if strings.Contains(raw, "lh3.googleusercontent.com") || strings.Contains(raw, "yt3.googleusercontent.com") {
		return googleThumbSizeRe.ReplaceAllString(raw, "=w1440-h1440-l90-rj")
	}
	return raw
}

func parseDurationStr(s string) int64 {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0
	}
	var total int64
	for _, p := range parts {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return 0
		}
		total = total*60 + n
	}
	return total * 1000
}

func findSectionLists(root map[string]any) []map[string]any {
	var out []map[string]any
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if sl := jObj(x, "sectionListRenderer"); sl != nil {
				out = append(out, sl)
			}
			for _, val := range x {
				walk(val)
			}
		case []any:
			for _, item := range x {
				walk(item)
			}
		}
	}
	walk(root)
	return out
}

func parseBrowseHome(root map[string]any) catalog.HomeFeed {
	var feed catalog.HomeFeed
	seenTracks := map[string]bool{}
	seenAlbums := map[string]bool{}
	seenPlaylists := map[string]bool{}

	for _, sl := range findSectionLists(root) {
		for _, sec := range jArr(sl, "contents") {
			sm, _ := sec.(map[string]any)
			if sm == nil {
				continue
			}
			if shelf := jObj(sm, "musicCarouselShelfRenderer"); shelf != nil {
				for _, item := range jArr(shelf, "contents") {
					im, _ := item.(map[string]any)
					if im == nil {
						continue
					}
					if twoRow := jObj(im, "musicTwoRowItemRenderer"); twoRow != nil {
						nav := jObj(twoRow, "navigationEndpoint")
						if we := jObj(nav, "watchEndpoint"); we != nil {
							trk := parseTwoRowTrack(twoRow)
							if trk.ID != "" && !seenTracks[trk.ID] {
								seenTracks[trk.ID] = true
								feed.QuickPicks = append(feed.QuickPicks, trk)
							}
						} else if be := jObj(nav, "browseEndpoint"); be != nil {
							bid := jStr(be, "browseId")
							title := runsText(jObj(twoRow, "title"))
							sub := runsText(jObj(twoRow, "subtitle"))
							art := highResThumbFromObj(jObj(twoRow, "thumbnailRenderer"))
							if strings.HasPrefix(bid, "MPREb") || strings.HasPrefix(bid, "OLAK") {
								if !seenAlbums[bid] {
									seenAlbums[bid] = true
									feed.FeaturedAlbums = append(feed.FeaturedAlbums, catalog.Album{
										ID: bid, Title: title, ArtistName: sub, ArtworkURL: art, AccentColor: "#E9B995",
									})
								}
							} else if strings.HasPrefix(bid, "VL") || strings.HasPrefix(bid, "RDCLAK") || strings.HasPrefix(bid, "PL") {
								if !seenPlaylists[bid] {
									seenPlaylists[bid] = true
									feed.MoodPlaylists = append(feed.MoodPlaylists, catalog.Playlist{
										ID: bid, Title: title, Description: sub, ArtworkURL: art, AccentColor: "#E9B995",
									})
								}
							}
						}
					} else if listItem := jObj(im, "musicResponsiveListItemRenderer"); listItem != nil {
						trk := parseListItemTrack(listItem)
						if trk.ID != "" && !seenTracks[trk.ID] {
							seenTracks[trk.ID] = true
							feed.QuickPicks = append(feed.QuickPicks, trk)
						}
					}
				}
			}
		}
	}
	return feed
}

func parseTwoRowTrack(twoRow map[string]any) catalog.Track {
	vid := jStr(jObj(jObj(twoRow, "navigationEndpoint"), "watchEndpoint"), "videoId")
	title := runsText(jObj(twoRow, "title"))
	sub := runsText(jObj(twoRow, "subtitle"))
	art := highResThumbFromObj(jObj(twoRow, "thumbnailRenderer"))
	trk := catalog.Track{
		ID:         vid,
		Title:      title,
		ArtistName: sub,
		ArtworkURL: art,
		SourceType: "youtube",
	}
	catalog.NormalizeTrackArtists(&trk)
	return trk
}

func extractListItemVideoID(item map[string]any) string {
	if vid := jStr(jObj(item, "playlistItemData"), "videoId"); vid != "" {
		return vid
	}
	if overlay := jObj(jObj(item, "overlay"), "musicItemThumbnailOverlayRenderer"); overlay != nil {
		if content := jObj(overlay, "content"); content != nil {
			if vid := jStr(content, "videoId"); vid != "" {
				return vid
			}
			if playBtn := jObj(content, "musicPlayButtonRenderer"); playBtn != nil {
				if vid := jStr(jObj(jObj(playBtn, "playNavigationEndpoint"), "watchEndpoint"), "videoId"); vid != "" {
					return vid
				}
			}
		}
	}
	if cols := jArr(item, "flexColumns"); len(cols) > 0 {
		if c0, ok := cols[0].(map[string]any); ok {
			runs := jArr(jObj(jObj(c0, "musicResponsiveListItemFlexColumnRenderer"), "text"), "runs")
			for _, r := range runs {
				if rm, ok := r.(map[string]any); ok {
					if vid := jStr(jObj(jObj(rm, "navigationEndpoint"), "watchEndpoint"), "videoId"); vid != "" {
						return vid
					}
				}
			}
		}
	}
	return ""
}

func parseListItemTrack(item map[string]any) catalog.Track {
	vid := extractListItemVideoID(item)
	cols := jArr(item, "flexColumns")
	title := ""
	var artistRuns []any
	albumTitle, albumID := "", ""
	var durMs int64
	if len(cols) > 0 {
		if c0, ok := cols[0].(map[string]any); ok {
			title = runsText(jObj(jObj(c0, "musicResponsiveListItemFlexColumnRenderer"), "text"))
		}
	}
	if len(cols) > 1 {
		if c1, ok := cols[1].(map[string]any); ok {
			txt := jObj(jObj(c1, "musicResponsiveListItemFlexColumnRenderer"), "text")
			artistRuns = jArr(txt, "runs")
		}
	}
	for _, fc := range jArr(item, "fixedColumns") {
		if fm, ok := fc.(map[string]any); ok {
			t := runsText(jObj(jObj(fm, "musicResponsiveListItemFixedColumnRenderer"), "text"))
			if d := parseDurationStr(t); d > 0 {
				durMs = d
			}
		}
	}

	var artists []catalog.ArtistCredit
	var artistNames []string
	for _, r := range artistRuns {
		rm, _ := r.(map[string]any)
		if rm == nil {
			continue
		}
		txt := jStr(rm, "text")
		if d := parseDurationStr(txt); d > 0 && durMs == 0 {
			durMs = d
			continue
		}
		bid := jStr(jObj(jObj(rm, "navigationEndpoint"), "browseEndpoint"), "browseId")
		if strings.HasPrefix(bid, "MPREb") || strings.HasPrefix(bid, "OLAK") {
			albumID = bid
			albumTitle = txt
			continue
		}
		if strings.HasPrefix(bid, "UC") {
			artists = append(artists, catalog.ArtistCredit{ID: bid, Name: txt, Role: "primary", ProviderID: bid})
			artistNames = append(artistNames, txt)
		} else if len(artists) == 0 && txt != "" && txt != " • " && txt != " & " && txt != ", " && !strings.EqualFold(txt, "Song") && !strings.EqualFold(txt, "Video") {
			artistNames = append(artistNames, txt)
		}
	}
	artistID := ""
	if len(artists) > 0 {
		artistID = artists[0].ID
	}
	trk := catalog.Track{
		ID:         vid,
		Title:      title,
		ArtistID:   artistID,
		ArtistName: strings.Join(artistNames, " & "),
		Artists:    artists,
		AlbumID:    albumID,
		AlbumTitle: albumTitle,
		DurationMs: durMs,
		ArtworkURL: highResThumbFromObj(jObj(item, "thumbnail")),
		SourceType: "youtube",
	}
	catalog.NormalizeTrackArtists(&trk)
	return trk
}

func appendSearchListItem(res *catalog.SearchResults, li map[string]any) {
	if li == nil {
		return
	}
	vid := extractListItemVideoID(li)
	bid := jStr(jObj(jObj(li, "navigationEndpoint"), "browseEndpoint"), "browseId")
	if vid != "" {
		trk := parseListItemTrack(li)
		if trk.ID != "" {
			res.Tracks = append(res.Tracks, trk)
		}
	} else if strings.HasPrefix(bid, "MPREb") || strings.HasPrefix(bid, "OLAK") {
		trk := parseListItemTrack(li)
		alb := catalog.Album{
			ID:         bid,
			Title:      trk.Title,
			ArtistID:   trk.ArtistID,
			ArtistName: trk.ArtistName,
			Artists:    trk.Artists,
			ArtworkURL: trk.ArtworkURL,
		}
		catalog.NormalizeAlbumArtists(&alb)
		res.Albums = append(res.Albums, alb)
	} else if strings.HasPrefix(bid, "UC") {
		trk := parseListItemTrack(li)
		res.Artists = append(res.Artists, catalog.Artist{
			ID:       bid,
			Name:     trk.Title,
			ImageURL: trk.ArtworkURL,
		})
	} else if strings.HasPrefix(bid, "VL") || strings.HasPrefix(bid, "PL") {
		trk := parseListItemTrack(li)
		res.Playlists = append(res.Playlists, catalog.Playlist{
			ID:         bid,
			Title:      trk.Title,
			ArtworkURL: trk.ArtworkURL,
		})
	}
}

func parseSearchRoot(root map[string]any) catalog.SearchResults {
	var res catalog.SearchResults
	for _, sl := range findSectionLists(root) {
		for _, c := range jArr(sl, "continuations") {
			if cm, ok := c.(map[string]any); ok {
				if cont := jStr(jObj(cm, "nextContinuationData"), "continuation"); cont != "" && res.Continuation == "" {
					res.Continuation = cont
				}
			}
		}
		for _, sec := range jArr(sl, "contents") {
			sm, _ := sec.(map[string]any)
			if sm == nil {
				continue
			}
			if shelf := jObj(sm, "musicShelfRenderer"); shelf != nil {
				for _, item := range jArr(shelf, "contents") {
					im, _ := item.(map[string]any)
					appendSearchListItem(&res, jObj(im, "musicResponsiveListItemRenderer"))
				}
			} else if itemSec := jObj(sm, "itemSectionRenderer"); itemSec != nil {
				for _, item := range jArr(itemSec, "contents") {
					im, _ := item.(map[string]any)
					if li := jObj(im, "musicResponsiveListItemRenderer"); li != nil {
						appendSearchListItem(&res, li)
					} else if shelf := jObj(im, "musicShelfRenderer"); shelf != nil {
						for _, sitem := range jArr(shelf, "contents") {
							sim, _ := sitem.(map[string]any)
							appendSearchListItem(&res, jObj(sim, "musicResponsiveListItemRenderer"))
						}
					}
				}
			} else if card := jObj(sm, "musicCardShelfRenderer"); card != nil {
				for _, item := range jArr(card, "contents") {
					im, _ := item.(map[string]any)
					appendSearchListItem(&res, jObj(im, "musicResponsiveListItemRenderer"))
				}
			}
		}
	}
	return res
}

func parseAlbumRoot(id string, root map[string]any) catalog.Album {
	alb := catalog.Album{ID: id}
	if hdr := findHeaderRenderer(root); hdr != nil {
		alb.Title = runsText(jObj(hdr, "title"))
		alb.ArtworkURL = highResThumbFromObj(jObj(hdr, "thumbnail"))
		alb.ArtistName = runsText(jObj(hdr, "subtitle"))
	}
	for _, sl := range findSectionLists(root) {
		for _, sec := range jArr(sl, "contents") {
			sm, _ := sec.(map[string]any)
			if shelf := jObj(sm, "musicShelfRenderer"); shelf != nil {
				for _, item := range jArr(shelf, "contents") {
					if im, ok := item.(map[string]any); ok {
						if li := jObj(im, "musicResponsiveListItemRenderer"); li != nil {
							trk := parseListItemTrack(li)
							if trk.ID != "" {
								if trk.AlbumID == "" {
									trk.AlbumID = id
								}
								if trk.AlbumTitle == "" {
									trk.AlbumTitle = alb.Title
								}
								if trk.ArtworkURL == "" {
									trk.ArtworkURL = alb.ArtworkURL
								}
								if trk.ArtistName == "" {
									trk.ArtistName = alb.ArtistName
								}
								alb.Tracks = append(alb.Tracks, trk)
							}
						}
					}
				}
			}
		}
	}
	alb.TrackCount = len(alb.Tracks)
	catalog.NormalizeAlbumArtists(&alb)
	return alb
}

func parseArtistRoot(id string, root map[string]any) catalog.Artist {
	art := catalog.Artist{ID: id}
	if hdr := findHeaderRenderer(root); hdr != nil {
		art.Name = runsText(jObj(hdr, "title"))
		art.Description = runsText(jObj(hdr, "description"))
		art.ImageURL = highResThumbFromObj(jObj(hdr, "thumbnail"))
	}
	for _, sl := range findSectionLists(root) {
		for _, sec := range jArr(sl, "contents") {
			sm, _ := sec.(map[string]any)
			if shelf := jObj(sm, "musicShelfRenderer"); shelf != nil {
				for _, item := range jArr(shelf, "contents") {
					if im, ok := item.(map[string]any); ok {
						if li := jObj(im, "musicResponsiveListItemRenderer"); li != nil {
							trk := parseListItemTrack(li)
							if trk.ID != "" {
								art.TopTracks = append(art.TopTracks, trk)
							}
						}
					}
				}
			} else if carousel := jObj(sm, "musicCarouselShelfRenderer"); carousel != nil {
				for _, item := range jArr(carousel, "contents") {
					if im, ok := item.(map[string]any); ok {
						if twoRow := jObj(im, "musicTwoRowItemRenderer"); twoRow != nil {
							bid := jStr(jObj(jObj(twoRow, "navigationEndpoint"), "browseEndpoint"), "browseId")
							if strings.HasPrefix(bid, "MPREb") || strings.HasPrefix(bid, "OLAK") {
								art.Albums = append(art.Albums, catalog.Album{
									ID:         bid,
									Title:      runsText(jObj(twoRow, "title")),
									ArtistID:   id,
									ArtistName: art.Name,
									ArtworkURL: highResThumbFromObj(jObj(twoRow, "thumbnailRenderer")),
								})
							}
						}
					}
				}
			}
		}
	}
	return art
}

func parsePlaylistRoot(id string, root map[string]any) catalog.Playlist {
	pl := catalog.Playlist{ID: id}
	if hdr := findHeaderRenderer(root); hdr != nil {
		pl.Title = runsText(jObj(hdr, "title"))
		pl.Description = runsText(jObj(hdr, "description"))
		pl.ArtworkURL = highResThumbFromObj(jObj(hdr, "thumbnail"))
	}
	for _, sl := range findSectionLists(root) {
		for _, sec := range jArr(sl, "contents") {
			sm, _ := sec.(map[string]any)
			shelf := jObj(sm, "musicPlaylistShelfRenderer")
			if shelf == nil {
				shelf = jObj(sm, "musicShelfRenderer")
			}
			if shelf != nil {
				for _, item := range jArr(shelf, "contents") {
					if im, ok := item.(map[string]any); ok {
						if li := jObj(im, "musicResponsiveListItemRenderer"); li != nil {
							trk := parseListItemTrack(li)
							if trk.ID != "" {
								pl.Tracks = append(pl.Tracks, trk)
							}
						}
					}
				}
			}
		}
	}
	pl.TrackCount = len(pl.Tracks)
	return pl
}

func findHeaderRenderer(root map[string]any) map[string]any {
	if h := jObj(root, "header"); h != nil {
		for _, k := range []string{
			"musicResponsiveHeaderRenderer",
			"musicDetailHeaderRenderer",
			"musicImmersiveHeaderRenderer",
			"musicVisualHeaderRenderer",
		} {
			if r := jObj(h, k); r != nil {
				return r
			}
		}
	}
	return nil
}

func parseNextTracks(root map[string]any) []catalog.Track {
	var out []catalog.Track
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if pvr := jObj(x, "playlistPanelVideoRenderer"); pvr != nil {
				vid := jStr(pvr, "videoId")
				if vid != "" {
					trk := catalog.Track{
						ID:         vid,
						Title:      runsText(jObj(pvr, "title")),
						ArtistName: runsText(jObj(pvr, "longBylineText")),
						DurationMs: parseDurationStr(runsText(jObj(pvr, "lengthText"))),
						ArtworkURL: highResThumbFromObj(jObj(pvr, "thumbnail")),
						SourceType: "youtube",
					}
					catalog.NormalizeTrackArtists(&trk)
					out = append(out, trk)
				}
			}
			for _, val := range x {
				walk(val)
			}
		case []any:
			for _, item := range x {
				walk(item)
			}
		}
	}
	walk(root)
	return out
}

func findLyricsBrowseID(root map[string]any) string {
	var found string
	var walk func(v any)
	walk = func(v any) {
		if found != "" {
			return
		}
		switch x := v.(type) {
		case map[string]any:
			if tr := jObj(x, "tabRenderer"); tr != nil {
				if strings.EqualFold(jStr(tr, "title"), "Lyrics") {
					if bid := jStr(jObj(jObj(tr, "endpoint"), "browseEndpoint"), "browseId"); bid != "" {
						found = bid
						return
					}
				}
			}
			for _, val := range x {
				walk(val)
			}
		case []any:
			for _, item := range x {
				walk(item)
			}
		}
	}
	walk(root)
	return found
}

func parseLyricsRoot(videoID string, root map[string]any) ProviderLyrics {
	res := ProviderLyrics{TrackID: videoID, Source: "youtube-music"}
	if timed := jArr(root, "timedLyricsData"); len(timed) > 0 {
		var plain []string
		var lrc []string
		nonZero := false
		for _, item := range timed {
			im, _ := item.(map[string]any)
			line := jStr(im, "lyricLine")
			if line != "" {
				plain = append(plain, line)
				startMs := jInt64(jObj(im, "cueRange"), "startTimeMilliseconds")
				if startMs > 0 {
					nonZero = true
				}
				min := startMs / 60000
				sec := (startMs % 60000) / 1000
				cs := (startMs % 1000) / 10
				lrc = append(lrc, fmt.Sprintf("[%02d:%02d.%02d]%s", min, sec, cs, line))
			}
		}
		if len(plain) > 0 {
			res.Available = true
			res.PlainLyrics = strings.Join(plain, "\n")
			if nonZero {
				res.SyncedLRC = strings.Join(lrc, "\n")
			}
			return res
		}
	}
	for _, sl := range findSectionLists(root) {
		for _, sec := range jArr(sl, "contents") {
			if sm, ok := sec.(map[string]any); ok {
				if dr := jObj(sm, "musicDescriptionShelfRenderer"); dr != nil {
					if txt := runsText(jObj(dr, "description")); txt != "" {
						res.Available = true
						res.PlainLyrics = txt
						return res
					}
				}
			}
		}
	}
	return res
}
