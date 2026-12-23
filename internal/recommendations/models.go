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
	FeedbackPlay        FeedbackType = "play"
	FeedbackComplete    FeedbackType = "complete"
	FeedbackSkip        FeedbackType = "skip"
	FeedbackLike        FeedbackType = "like"
	FeedbackDislike     FeedbackType = "dislike"
	FeedbackHide        FeedbackType = "hide"
	FeedbackAddPlaylist FeedbackType = "add_playlist"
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
	LibraryTracks       []catalog.Track
	Now                 time.Time
}
