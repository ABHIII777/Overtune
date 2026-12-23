package recommendations

import "time"

// Weights configures the relative influence of each normalized ranking signal.
type Weights struct {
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
}

// Config governs Smart Queue and recommendation engine behaviour.
type Config struct {
	Enabled                  bool          `json:"enabled"`
	BatchSize                int           `json:"batchSize"`
	MinUpcomingBuffer        int           `json:"minUpcomingBuffer"`
	MaxCandidatesPerSource   int           `json:"maxCandidatesPerSource"`
	MaxConcurrentSources     int           `json:"maxConcurrentSources"`
	DiscoveryTimeout         time.Duration `json:"discoveryTimeout"`
	CacheTTL                 time.Duration `json:"cacheTtl"`
	MMRLambda                float64       `json:"mmrLambda"`
	MaxConsecutiveSameArtist int           `json:"maxConsecutiveSameArtist"`
	MaxPerArtistInBatch      int           `json:"maxPerArtistInBatch"`
	RecentHistoryWindow      int           `json:"recentHistoryWindow"`
	AffinityHalfLifeDays     float64       `json:"affinityHalfLifeDays"`
	Weights                  Weights       `json:"weights"`
}

// DefaultConfig returns production-tuned recommendation and Smart Queue defaults.
func DefaultConfig() Config {
	return Config{
		Enabled:                  true,
		BatchSize:                5,
		MinUpcomingBuffer:        0,
		MaxCandidatesPerSource:   15,
		MaxConcurrentSources:     4,
		DiscoveryTimeout:         8 * time.Second,
		CacheTTL:                 3 * time.Minute,
		MMRLambda:                0.72,
		MaxConsecutiveSameArtist: 1,
		MaxPerArtistInBatch:      2,
		RecentHistoryWindow:      30,
		AffinityHalfLifeDays:     14.0,
		Weights: Weights{
			TrackSimilarity:      0.32,
			ArtistAffinity:       0.20,
			GenreAffinity:        0.12,
			MoodCompatibility:    0.08,
			EnergyCompatibility:  0.10,
			UserPreference:       0.18,
			HistoricalEngagement: 0.12,
			DiscoveryBonus:       0.10,
			RepetitionPenalty:    0.45,
			SkipPenalty:          0.35,
			DislikePenalty:       1.50,
		},
	}
}
