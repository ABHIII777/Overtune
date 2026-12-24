package catalog

// ArtistCredit represents a single credited artist on a track or album.
type ArtistCredit struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	ProviderID string `json:"providerId,omitempty"`
}

// Track represents a logical music entity independent of any streaming provider.
type Track struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	ArtistID    string         `json:"artistId"`
	ArtistName  string         `json:"artistName"`
	Artists     []ArtistCredit `json:"artists,omitempty"`
	AlbumID     string         `json:"albumId"`
	AlbumTitle  string `json:"albumTitle"`
	DurationMs  int64  `json:"durationMs"`
	ArtworkURL  string `json:"artworkUrl"`
	SourceType  string `json:"sourceType"`
	IsLiked     bool   `json:"isLiked"`
	AccentColor string `json:"accentColor"`
	BPM         int    `json:"bpm,omitempty"`
	MusicalKey  string `json:"musicalKey,omitempty"`
}

// Artist represents a musical artist in the unified catalog.
type Artist struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	ImageURL       string     `json:"imageUrl"`
	Subscribers    string     `json:"subscribers"`
	Description    string     `json:"description"`
	TopTracks      []Track    `json:"topTracks,omitempty"`
	Albums         []Album    `json:"albums,omitempty"`
	RelatedArtists []Artist   `json:"relatedArtists,omitempty"`
	Playlists      []Playlist `json:"playlists,omitempty"`
}

// Album represents a music album and its ordered tracks.
type Album struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	ArtistID    string         `json:"artistId"`
	ArtistName  string         `json:"artistName"`
	Artists     []ArtistCredit `json:"artists,omitempty"`
	ReleaseYear int            `json:"releaseYear"`
	AlbumType   string         `json:"albumType,omitempty"`
	ArtworkURL  string         `json:"artworkUrl"`
	TrackCount  int     `json:"trackCount"`
	AccentColor string  `json:"accentColor"`
	Tracks      []Track `json:"tracks"`
}

// Playlist represents a curated or user-created collection of tracks.
type Playlist struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	ArtworkURL  string  `json:"artworkUrl"`
	TrackCount  int     `json:"trackCount"`
	AccentColor string  `json:"accentColor"`
	Tracks      []Track `json:"tracks"`
}

// HomeFeed represents the structured discovery feed for the Home screen.
type HomeFeed struct {
	QuickPicks     []Track    `json:"quickPicks"`
	FeaturedAlbums []Album    `json:"featuredAlbums"`
	MoodPlaylists  []Playlist `json:"moodPlaylists"`
	RecentlyPlayed []Track    `json:"recentlyPlayed"`
}

// MoodCategory represents a mood or genre tile in Explore.
type MoodCategory struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	AccentColor string `json:"accentColor"`
}

// ExploreFeed represents discovery categories and charts for the Explore screen.
type ExploreFeed struct {
	Moods       []MoodCategory `json:"moods"`
	TopTracks   []Track        `json:"topTracks"`
	NewReleases []Album        `json:"newReleases"`
}

// SearchResults groups catalog matches across entity types.
type SearchResults struct {
	Tracks       []Track    `json:"tracks"`
	Albums       []Album    `json:"albums"`
	Artists      []Artist   `json:"artists"`
	Playlists    []Playlist `json:"playlists"`
	Continuation string     `json:"continuation,omitempty"`
}

// MediaSource describes a resolved, playable audio stream or local file.
type MediaSource struct {
	TrackID          string            `json:"trackId"`
	URL              string            `json:"url"`
	MimeType         string            `json:"mimeType"`
	BitrateBps       int               `json:"bitrateBps"`
	SampleRateHz     int               `json:"sampleRateHz"`
	DurationMs       int64             `json:"durationMs"`
	LoudnessDB       float64           `json:"loudnessDb"`
	ContentLength    int64             `json:"contentLength"`
	ExpiresAtEpochMs int64             `json:"expiresAtEpochMs"`
	IsSegmented      bool              `json:"isSegmented"`
	Headers          map[string]string `json:"headers,omitempty"`
}
