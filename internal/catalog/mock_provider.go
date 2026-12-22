package catalog

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var ErrNotFound = errors.New("catalog item not found")

// MockProvider supplies deterministic placeholder catalog data for Phase 1 UI
// development. It is kept separate from production streaming providers.
type MockProvider struct {
	mu        sync.RWMutex
	tracks    []Track
	albums    []Album
	artists   []Artist
	playlists []Playlist
}

// NewMockProvider creates a MockProvider populated with sample catalog data.
func NewMockProvider() *MockProvider {
	artists := []Artist{
		{
			ID:          "art-1",
			Name:        "Kiasmos",
			ImageURL:    artworkDataURI("K", "#1e293b", "#38bdf8"),
			Subscribers: "420K listeners",
			Description: "Minimalist techno and neoclassical electronic duo blending acoustic strings with warm analog synthesis.",
		},
		{
			ID:          "art-2",
			Name:        "Nils Frahm",
			ImageURL:    artworkDataURI("NF", "#1c1917", "#f59e0b"),
			Subscribers: "1.1M listeners",
			Description: "Berlin-based composer bridging classical piano intimacy and modular synthesizer textures.",
		},
		{
			ID:          "art-3",
			Name:        "Bicep",
			ImageURL:    artworkDataURI("B", "#0f172a", "#a855f7"),
			Subscribers: "2.4M listeners",
			Description: "Electronic music duo crafting euphoric breakbeats, ambient pads, and analog club architecture.",
		},
		{
			ID:          "art-4",
			Name:        "Khruangbin",
			ImageURL:    artworkDataURI("KH", "#271c19", "#fb7185"),
			Subscribers: "3.2M listeners",
			Description: "Psychedelic funk trio weaving global grooves, dub basslines, and reverb-drenched guitar.",
		},
	}

	tracks := []Track{
		{
			ID:          "trk-1",
			Title:       "Blurred",
			ArtistID:    "art-1",
			ArtistName:  "Kiasmos",
			AlbumID:     "alb-1",
			AlbumTitle:  "Blurred EP",
			DurationMs:  304000,
			ArtworkURL:  artworkDataURI("BL", "#0f172a", "#38bdf8"),
			SourceType:  "mock",
			IsLiked:     true,
			AccentColor: "#38bdf8",
			BPM:         120,
			MusicalKey:  "8A",
		},
		{
			ID:          "trk-2",
			Title:       "Looped",
			ArtistID:    "art-1",
			ArtistName:  "Kiasmos",
			AlbumID:     "alb-1",
			AlbumTitle:  "Blurred EP",
			DurationMs:  361000,
			ArtworkURL:  artworkDataURI("LP", "#0f172a", "#38bdf8"),
			SourceType:  "mock",
			IsLiked:     false,
			AccentColor: "#38bdf8",
			BPM:         122,
			MusicalKey:  "8A",
		},
		{
			ID:          "trk-3",
			Title:       "Says",
			ArtistID:    "art-2",
			ArtistName:  "Nils Frahm",
			AlbumID:     "alb-2",
			AlbumTitle:  "Spaces",
			DurationMs:  498000,
			ArtworkURL:  artworkDataURI("SP", "#1c1917", "#f59e0b"),
			SourceType:  "mock",
			IsLiked:     true,
			AccentColor: "#f59e0b",
			BPM:         118,
			MusicalKey:  "5A",
		},
		{
			ID:          "trk-4",
			Title:       "Glue",
			ArtistID:    "art-3",
			ArtistName:  "Bicep",
			AlbumID:     "alb-3",
			AlbumTitle:  "Bicep",
			DurationMs:  269000,
			ArtworkURL:  artworkDataURI("GL", "#1e1b4b", "#a855f7"),
			SourceType:  "mock",
			IsLiked:     true,
			AccentColor: "#a855f7",
			BPM:         130,
			MusicalKey:  "11A",
		},
		{
			ID:          "trk-5",
			Title:       "Apricots",
			ArtistID:    "art-3",
			ArtistName:  "Bicep",
			AlbumID:     "alb-4",
			AlbumTitle:  "Isles",
			DurationMs:  246000,
			ArtworkURL:  artworkDataURI("IS", "#172554", "#60a5fa"),
			SourceType:  "mock",
			IsLiked:     false,
			AccentColor: "#60a5fa",
			BPM:         128,
			MusicalKey:  "10A",
		},
		{
			ID:          "trk-6",
			Title:       "Time (You and I)",
			ArtistID:    "art-4",
			ArtistName:  "Khruangbin",
			AlbumID:     "alb-5",
			AlbumTitle:  "Mordechai",
			DurationMs:  342000,
			ArtworkURL:  artworkDataURI("MD", "#271c19", "#fb7185"),
			SourceType:  "mock",
			IsLiked:     true,
			AccentColor: "#fb7185",
			BPM:         106,
			MusicalKey:  "7B",
		},
		{
			ID:          "trk-7",
			Title:       "So We Won't Forget",
			ArtistID:    "art-4",
			ArtistName:  "Khruangbin",
			AlbumID:     "alb-5",
			AlbumTitle:  "Mordechai",
			DurationMs:  298000,
			ArtworkURL:  artworkDataURI("MD", "#271c19", "#fb7185"),
			SourceType:  "mock",
			IsLiked:     false,
			AccentColor: "#fb7185",
			BPM:         104,
			MusicalKey:  "7B",
		},
		{
			ID:          "trk-8",
			Title:       "Swayed",
			ArtistID:    "art-1",
			ArtistName:  "Kiasmos",
			AlbumID:     "alb-1",
			AlbumTitle:  "Blurred EP",
			DurationMs:  319000,
			ArtworkURL:  artworkDataURI("SW", "#0f172a", "#38bdf8"),
			SourceType:  "mock",
			IsLiked:     false,
			AccentColor: "#38bdf8",
			BPM:         121,
			MusicalKey:  "8A",
		},
	}

	albums := []Album{
		{
			ID:          "alb-1",
			Title:       "Blurred EP",
			ArtistID:    "art-1",
			ArtistName:  "Kiasmos",
			ReleaseYear: 2017,
			ArtworkURL:  artworkDataURI("BL", "#0f172a", "#38bdf8"),
			TrackCount:  3,
			AccentColor: "#38bdf8",
			Tracks:      []Track{tracks[0], tracks[1], tracks[7]},
		},
		{
			ID:          "alb-2",
			Title:       "Spaces",
			ArtistID:    "art-2",
			ArtistName:  "Nils Frahm",
			ReleaseYear: 2013,
			ArtworkURL:  artworkDataURI("SP", "#1c1917", "#f59e0b"),
			TrackCount:  1,
			AccentColor: "#f59e0b",
			Tracks:      []Track{tracks[2]},
		},
		{
			ID:          "alb-3",
			Title:       "Bicep",
			ArtistID:    "art-3",
			ArtistName:  "Bicep",
			ReleaseYear: 2017,
			ArtworkURL:  artworkDataURI("GL", "#1e1b4b", "#a855f7"),
			TrackCount:  1,
			AccentColor: "#a855f7",
			Tracks:      []Track{tracks[3]},
		},
		{
			ID:          "alb-4",
			Title:       "Isles",
			ArtistID:    "art-3",
			ArtistName:  "Bicep",
			ReleaseYear: 2021,
			ArtworkURL:  artworkDataURI("IS", "#172554", "#60a5fa"),
			TrackCount:  1,
			AccentColor: "#60a5fa",
			Tracks:      []Track{tracks[4]},
		},
		{
			ID:          "alb-5",
			Title:       "Mordechai",
			ArtistID:    "art-4",
			ArtistName:  "Khruangbin",
			ReleaseYear: 2020,
			ArtworkURL:  artworkDataURI("MD", "#271c19", "#fb7185"),
			TrackCount:  2,
			AccentColor: "#fb7185",
			Tracks:      []Track{tracks[5], tracks[6]},
		},
	}

	playlists := []Playlist{
		{
			ID:          "pls-1",
			Title:       "Late Night Flow",
			Description: "Beat-matched electronic and ambient cuts curated for seamless transitions.",
			ArtworkURL:  artworkDataURI("LN", "#090d16", "#38bdf8"),
			TrackCount:  4,
			AccentColor: "#38bdf8",
			Tracks:      []Track{tracks[0], tracks[1], tracks[3], tracks[4]},
		},
		{
			ID:          "pls-2",
			Title:       "Focus Architecture",
			Description: "Warm neoclassical piano and hypnotic analog pulses.",
			ArtworkURL:  artworkDataURI("FA", "#18181b", "#f59e0b"),
			TrackCount:  3,
			AccentColor: "#f59e0b",
			Tracks:      []Track{tracks[2], tracks[0], tracks[7]},
		},
		{
			ID:          "pls-3",
			Title:       "Velvet Grooves",
			Description: "Sun-drenched basslines and laid-back psych funk.",
			ArtworkURL:  artworkDataURI("VG", "#271c19", "#fb7185"),
			TrackCount:  2,
			AccentColor: "#fb7185",
			Tracks:      []Track{tracks[5], tracks[6]},
		},
	}

	return &MockProvider{
		tracks:    tracks,
		albums:    albums,
		artists:   artists,
		playlists: playlists,
	}
}

func (m *MockProvider) GetHome(_ context.Context) (HomeFeed, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return HomeFeed{
		QuickPicks:     append([]Track(nil), m.tracks[:6]...),
		FeaturedAlbums: append([]Album(nil), m.albums...),
		MoodPlaylists:  append([]Playlist(nil), m.playlists...),
		RecentlyPlayed: []Track{m.tracks[0], m.tracks[2], m.tracks[3], m.tracks[5]},
	}, nil
}

func (m *MockProvider) GetExplore(_ context.Context) (ExploreFeed, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return ExploreFeed{
		Moods: []MoodCategory{
			{ID: "mood-focus", Title: "Deep Focus", AccentColor: "#38bdf8"},
			{ID: "mood-late", Title: "Late Night", AccentColor: "#a855f7"},
			{ID: "mood-ambient", Title: "Ambient & Minimal", AccentColor: "#14b8a6"},
			{ID: "mood-groove", Title: "Analog Grooves", AccentColor: "#fb7185"},
			{ID: "mood-piano", Title: "Neoclassical", AccentColor: "#f59e0b"},
			{ID: "mood-club", Title: "Melodic Club", AccentColor: "#6366f1"},
		},
		TopTracks:   append([]Track(nil), m.tracks...),
		NewReleases: append([]Album(nil), m.albums...),
	}, nil
}

func (m *MockProvider) Search(_ context.Context, query string) (SearchResults, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return SearchResults{
			Tracks:    append([]Track(nil), m.tracks...),
			Albums:    append([]Album(nil), m.albums...),
			Artists:   append([]Artist(nil), m.artists...),
			Playlists: append([]Playlist(nil), m.playlists...),
		}, nil
	}

	var res SearchResults
	for _, t := range m.tracks {
		if strings.Contains(strings.ToLower(t.Title), q) ||
			strings.Contains(strings.ToLower(t.ArtistName), q) ||
			strings.Contains(strings.ToLower(t.AlbumTitle), q) {
			res.Tracks = append(res.Tracks, t)
		}
	}
	for _, a := range m.albums {
		if strings.Contains(strings.ToLower(a.Title), q) ||
			strings.Contains(strings.ToLower(a.ArtistName), q) {
			res.Albums = append(res.Albums, a)
		}
	}
	for _, ar := range m.artists {
		if strings.Contains(strings.ToLower(ar.Name), q) {
			res.Artists = append(res.Artists, ar)
		}
	}
	for _, p := range m.playlists {
		if strings.Contains(strings.ToLower(p.Title), q) ||
			strings.Contains(strings.ToLower(p.Description), q) {
			res.Playlists = append(res.Playlists, p)
		}
	}
	return res, nil
}

func (m *MockProvider) GetAlbum(_ context.Context, id string) (Album, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, a := range m.albums {
		if a.ID == id {
			return a, nil
		}
	}
	return Album{}, ErrNotFound
}

func (m *MockProvider) GetArtist(_ context.Context, id string) (Artist, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, a := range m.artists {
		if a.ID == id {
			return a, nil
		}
	}
	return Artist{}, ErrNotFound
}

func (m *MockProvider) GetPlaylist(_ context.Context, id string) (Playlist, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, p := range m.playlists {
		if p.ID == id {
			return p, nil
		}
	}
	return Playlist{}, ErrNotFound
}

func (m *MockProvider) GetTrack(_ context.Context, id string) (Track, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, t := range m.tracks {
		if t.ID == id {
			return t, nil
		}
	}
	return Track{}, ErrNotFound
}

func (m *MockProvider) ResolveTrack(_ context.Context, _ string) (MediaSource, error) {
	return MediaSource{}, errors.New("mock provider does not supply playable audio streams")
}

// ToggleLike flips the liked flag on a mock track and returns the updated track.
func (m *MockProvider) ToggleLike(id string) (Track, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range m.tracks {
		if m.tracks[i].ID == id {
			m.tracks[i].IsLiked = !m.tracks[i].IsLiked
			return m.tracks[i], nil
		}
	}
	return Track{}, ErrNotFound
}

// artworkDataURI generates a crisp SVG placeholder artwork data URI so mock
// items render rich, deterministic visuals offline without external image URLs.
func artworkDataURI(initials, bgHex, accentHex string) string {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 300 300">` +
		`<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1">` +
		`<stop offset="0%" stop-color="` + bgHex + `"/>` +
		`<stop offset="100%" stop-color="` + accentHex + `" stop-opacity="0.45"/>` +
		`</linearGradient></defs>` +
		`<rect width="300" height="300" fill="` + bgHex + `"/>` +
		`<rect width="300" height="300" fill="url(#g)"/>` +
		`<circle cx="230" cy="70" r="90" fill="` + accentHex + `" fill-opacity="0.18"/>` +
		`<text x="28" y="260" fill="#ffffff" fill-opacity="0.88" font-family="system-ui, -apple-system, sans-serif" font-size="54" font-weight="600" letter-spacing="-2">` + initials + `</text>` +
		`</svg>`
	return "data:image/svg+xml;utf8," + strings.ReplaceAll(svg, "#", "%23")
}
