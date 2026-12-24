package recommendations

import (
	"time"

	"overtune/internal/catalog"
)

// QueueSource identifies how a track entered the playback queue.
type QueueSource string

const (
	QueueSourceManual     QueueSource = "manual"
	QueueSourcePlaylist   QueueSource = "playlist"
	QueueSourceAlbum      QueueSource = "album"
	QueueSourceSmartQueue QueueSource = "smart_queue"
)

// AutoplayState represents the Smart Queue state machine.
type AutoplayState string

const (
	StateDisabled              AutoplayState = "disabled"
	StateIdle                  AutoplayState = "idle"
	StateCollectingContext     AutoplayState = "collecting_context"
	StateGeneratingCandidates  AutoplayState = "generating_candidates"
	StateRankingCandidates     AutoplayState = "ranking_candidates"
	StateFillingQueue          AutoplayState = "filling_queue"
	StateWaitingForPlayback    AutoplayState = "waiting_for_playback"
	StateRecoveringFromFailure AutoplayState = "recovering_from_failure"
)

// FeedbackType captures implicit and explicit listening behaviour.
type FeedbackType string

const (
	FeedbackPlay            FeedbackType = "play"
	FeedbackComplete        FeedbackType = "complete"
	FeedbackSkip            FeedbackType = "skip"
	FeedbackReplay          FeedbackType = "replay"
	FeedbackLike            FeedbackType = "like"
	FeedbackDislike         FeedbackType = "dislike"
	FeedbackHide            FeedbackType = "hide"
	FeedbackAddPlaylist     FeedbackType = "add_playlist"
	FeedbackAlbumSaved      FeedbackType = "album_saved"
	FeedbackArtistFollowed  FeedbackType = "artist_followed"
	FeedbackMoreLikeThis    FeedbackType = "more_like_this"
	FeedbackNotInterested   FeedbackType = "not_interested"
	FeedbackSearchSubmitted FeedbackType = "search_submitted"
	FeedbackSearchSelected  FeedbackType = "search_selected"
)

// CandidateSource describes which discovery strategy surfaced a candidate.
type CandidateSource string

const (
	SourceRelatedTrack  CandidateSource = "related_track"
	SourceSameArtist    CandidateSource = "same_artist"
	SourceRelatedArtist CandidateSource = "related_artist"
	SourceGenreSearch   CandidateSource = "genre_search"
	SourceMoodSearch    CandidateSource = "mood_search"
	SourceLibrary       CandidateSource = "library"
	SourceLikedSimilar  CandidateSource = "liked_similar"
	SourceExploreCharts CandidateSource = "explore_charts"
)

// TrackCandidate is a candidate track enriched with discovery and audio metadata.
type TrackCandidate struct {
	Track       catalog.Track
	Source      CandidateSource
	Genre       string
	Mood        string
	Energy      float64
	HasEnergy   bool
	ReleaseYear int
	ReasonHint  string
}

// ScoreBreakdown records the normalized signal contributions for explainability.
type ScoreBreakdown struct {
	TrackSimilarity      float64 `json:"trackSimilarity"`
	ArtistAffinity       float64 `json:"artistAffinity"`
	GenreAffinity        float64 `json:"genreAffinity"`
	MoodCompatibility    float64 `json:"moodCompatibility"`
	EnergyCompatibility  float64 `json:"energyCompatibility"`
	UserPreference       float64 `json:"userPreference"`
	HistoricalEngagement float64 `json:"historicalEngagement"`
	DiscoveryBonus       float64 `json:"discoveryBonus"`
	RepetitionPenalty    float64 `json:"repetitionPenalty"`
	SkipPenalty          float64 `json:"skipPenalty"`
	DislikePenalty       float64 `json:"dislikePenalty"`
	TotalScore           float64 `json:"totalScore"`
}

// ScoredRecommendation is a ranked recommendation ready for queue insertion.
type ScoredRecommendation struct {
	Track  catalog.Track  `json:"track"`
	Source CandidateSource `json:"source"`
	Reason string         `json:"reason"`
	Score  ScoreBreakdown `json:"score"`
}

// TrackAffinity stores persistent decayed affinity for a track.
type TrackAffinity struct {
	TrackID      string
	Score        float64
	PlayCount    int
	SkipCount    int
	Disliked     bool
	Hidden       bool
	LastPlayedAt int64
	UpdatedAt    int64
}

// ArtistAffinity stores persistent decayed affinity for an artist.
type ArtistAffinity struct {
	ArtistKey    string
	ArtistID     string
	ArtistName   string
	Score        float64
	PlayCount    int
	SkipCount    int
	LastPlayedAt int64
	UpdatedAt    int64
}

// GenreAffinity stores persistent decayed affinity for a genre.
type GenreAffinity struct {
	Genre        string
	Score        float64
	PlayCount    int
	LastPlayedAt int64
	UpdatedAt    int64
}

// ListeningEvent represents a persisted behavioral signal.
type ListeningEvent struct {
	TrackID    string
	ArtistID   string
	ArtistName string
	Genre      string
	EventType  FeedbackType
	PositionMs int64
	DurationMs int64
	SessionID  string
	CreatedAt  int64
}

// Context holds the authoritative playback + user profile snapshot for a recommendation run.
type Context struct {
	CurrentTrack        *catalog.Track
	CurrentGenre        string
	CurrentMood         string
	CurrentEnergy       float64
	HasCurrentEnergy    bool
	PlaybackPositionMs  int64
	SessionID           string
	Queue               []catalog.Track
	QueueIndex          int
	RecentTrackIDs      map[string]int64 // trackID -> unix timestamp
	RecentArtistKeys    map[string]int   // artistKey -> count in recent window
	PreviouslyRecIDs    map[string]int64 // trackID -> unix timestamp
	LikedTrackIDs       map[string]bool
	DislikedTrackIDs    map[string]bool
	HiddenTrackIDs      map[string]bool
	TrackAffinities     map[string]TrackAffinity
	ArtistAffinities    map[string]ArtistAffinity
	GenreAffinities     map[string]GenreAffinity
	LanguageAffinities  map[string]LanguageAffinity
	AlbumAffinities     map[string]AlbumAffinity
	LibraryTracks       []catalog.Track
	Now                 time.Time
}

// LanguageAffinity stores persistent decayed affinity for a language.
type LanguageAffinity struct {
	Language     string  `json:"language"`
	Score        float64 `json:"score"`
	PlayCount    int     `json:"playCount"`
	LastPlayedAt int64   `json:"lastPlayedAt"`
	UpdatedAt    int64   `json:"updatedAt"`
}

// AlbumAffinity stores persistent decayed affinity for an album.
type AlbumAffinity struct {
	AlbumID      string  `json:"albumId"`
	AlbumTitle   string  `json:"albumTitle"`
	ArtistID     string  `json:"artistId"`
	ArtistName   string  `json:"artistName"`
	Score        float64 `json:"score"`
	PlayCount    int     `json:"playCount"`
	Saved        bool    `json:"saved"`
	LastPlayedAt int64   `json:"lastPlayedAt"`
	UpdatedAt    int64   `json:"updatedAt"`
}

// SearchHistoryEntry represents a recorded search query and optional selected entity.
type SearchHistoryEntry struct {
	ID              int64  `json:"id"`
	Query           string `json:"query"`
	NormalizedQuery string `json:"normalizedQuery"`
	SelectedID      string `json:"selectedId,omitempty"`
	SelectedType    string `json:"selectedType,omitempty"`
	CreatedAt       int64  `json:"createdAt"`
}

// RecommendationFeedbackEntry represents explicit user feedback on a recommendation.
type RecommendationFeedbackEntry struct {
	ID           int64  `json:"id"`
	EntityID     string `json:"entityId"`
	EntityType   string `json:"entityType"`
	FeedbackType string `json:"feedbackType"`
	SectionID    string `json:"sectionId"`
	CreatedAt    int64  `json:"createdAt"`
}

// TasteDimensionScore represents a normalized entry in the computed TasteProfile.
type TasteDimensionScore struct {
	Key        string  `json:"key"`
	Label      string  `json:"label"`
	Score      float64 `json:"score"`
	PlayCount  int     `json:"playCount,omitempty"`
	LastSeenAt int64   `json:"lastSeenAt,omitempty"`
}

// TasteProfile summarizes the user's locally computed music preferences.
type TasteProfile struct {
	Version          int64                 `json:"version"`
	IsColdStart      bool                  `json:"isColdStart"`
	TotalEvents      int                   `json:"totalEvents"`
	LikedCount       int                   `json:"likedCount"`
	SearchCount      int                   `json:"searchCount"`
	TopGenres        []TasteDimensionScore `json:"topGenres"`
	TopArtists       []TasteDimensionScore `json:"topArtists"`
	TopLanguages     []TasteDimensionScore `json:"topLanguages"`
	TopAlbums        []TasteDimensionScore `json:"topAlbums"`
	DiscoveryGenres  []TasteDimensionScore `json:"discoveryGenres"`
	ComputedAt       int64                 `json:"computedAt"`
}

// FeedEntityType identifies the kind of entity in a personalized feed item.
type FeedEntityType string

const (
	FeedEntityTrack    FeedEntityType = "track"
	FeedEntityAlbum    FeedEntityType = "album"
	FeedEntityArtist   FeedEntityType = "artist"
	FeedEntityPlaylist FeedEntityType = "playlist"
)

// FeedItem represents a single scored recommendation inside a Home feed section.
type FeedItem struct {
	StableID   string          `json:"stableId"`
	EntityType FeedEntityType  `json:"entityType"`
	Score      float64         `json:"score"`
	Reason     string          `json:"reason"`
	Source     CandidateSource `json:"source"`
	Track      *catalog.Track  `json:"track,omitempty"`
	Album      *catalog.Album  `json:"album,omitempty"`
	Artist     *catalog.Artist `json:"artist,omitempty"`
}

// FeedSection represents a dynamically composed section on the Home screen.
type FeedSection struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Subtitle    string         `json:"subtitle"`
	Type        FeedEntityType `json:"type"`
	Items       []FeedItem     `json:"items"`
	GeneratedAt int64          `json:"generatedAt"`
	ExpiresAt   int64          `json:"expiresAt"`
}

// PersonalizedHomeFeed is the complete local-first personalized Home feed.
type PersonalizedHomeFeed struct {
	GeneratedAt    int64         `json:"generatedAt"`
	ProfileVersion int64         `json:"profileVersion"`
	IsColdStart    bool          `json:"isColdStart"`
	FromCache      bool          `json:"fromCache"`
	Stale          bool          `json:"stale"`
	Sections       []FeedSection `json:"sections"`
}

// RecommendationFeedbackRequest captures user feedback submitted from the UI.
type RecommendationFeedbackRequest struct {
	EntityID     string         `json:"entityId"`
	EntityType   FeedEntityType `json:"entityType"`
	FeedbackType FeedbackType   `json:"feedbackType"`
	SectionID    string         `json:"sectionId,omitempty"`
	Track        *catalog.Track `json:"track,omitempty"`
}
