package transition

// AnalysisStatus tracks whether audio analysis succeeded for a track.
type AnalysisStatus string

const (
	StatusPending AnalysisStatus = "pending"
	StatusReady   AnalysisStatus = "ready"
	StatusFailed  AnalysisStatus = "failed"
)

// TrackAnalysis holds extracted musical & structural features for Flow planning.
type TrackAnalysis struct {
	TrackID        string         `json:"trackId"`
	BPM            float64        `json:"bpm"`
	MusicalKey     string         `json:"musicalKey"`
	LoudnessLUFS   float64        `json:"loudnessLufs"`
	Energy         float64        `json:"energy"`
	IntroSilenceMs int64          `json:"introSilenceMs"`
	OutroSilenceMs int64          `json:"outroSilenceMs"`
	BeatGrid       []float64      `json:"beatGrid"`
	Confidence     float64        `json:"confidence"`
	Status         AnalysisStatus `json:"status"`
}

// FlowSettings configures intelligent transition behavior.
type FlowSettings struct {
	Enabled               bool `json:"enabled"`
	TransitionDurationMs  int  `json:"transitionDurationMs"`
	BeatMatching          bool `json:"beatMatching"`
	HarmonicMixing        bool `json:"harmonicMixing"`
	TempoAdjustment       bool `json:"tempoAdjustment"`
	LoudnessNormalization bool `json:"loudnessNormalization"`
	AvoidVocalOverlap     bool `json:"avoidVocalOverlap"`
}

// DefaultFlowSettings returns sensible defaults for Flow.
func DefaultFlowSettings() FlowSettings {
	return FlowSettings{
		Enabled:               true,
		TransitionDurationMs:  6000,
		BeatMatching:          true,
		HarmonicMixing:        true,
		TempoAdjustment:       true,
		LoudnessNormalization: true,
		AvoidVocalOverlap:     true,
	}
}

// Strategy describes the chosen transition technique.
type Strategy string

const (
	StrategyOff       Strategy = "off"
	StrategyGapless   Strategy = "gapless"
	StrategyCrossfade Strategy = "crossfade"
	StrategyFlowBeat  Strategy = "flow_beat_matched"
	StrategyFlowHarm  Strategy = "flow_harmonic"
)

// TransitionPlan is the mixer-ready execution blueprint produced by the Planner.
type TransitionPlan struct {
	Strategy         Strategy `json:"strategy"`
	DurationMs       int      `json:"durationMs"`
	IncomingOffsetMs int64    `json:"incomingOffsetMs"`
	TempoRatio       float64  `json:"tempoRatio"`
	OutgoingGain     float32  `json:"outgoingGain"`
	IncomingGain     float32  `json:"incomingGain"`
	Reason           string   `json:"reason"`
}
