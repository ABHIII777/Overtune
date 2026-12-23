package playback

import "overtune/internal/catalog"

// Status represents the current transport state of the playback controller.
type Status string

const (
	StatusStopped Status = "stopped"
	StatusPlaying Status = "playing"
	StatusPaused  Status = "paused"
)

// RepeatMode controls how the queue repeats at the end of playback.
type RepeatMode string

const (
	RepeatOff RepeatMode = "off"
	RepeatAll RepeatMode = "all"
	RepeatOne RepeatMode = "one"
)

// TransitionMode selects how consecutive tracks transition.
type TransitionMode string

const (
	TransitionOff       TransitionMode = "off"
	TransitionGapless   TransitionMode = "gapless"
	TransitionCrossfade TransitionMode = "crossfade"
	TransitionFlow      TransitionMode = "flow"
)

// QueueItemMeta records provenance and recommendation context for a queue entry.
type QueueItemMeta struct {
	Source string `json:"source"`
	Reason string `json:"reason,omitempty"`
}

// State is the authoritative snapshot of playback and queue state owned by Go.
type State struct {
	Status           Status          `json:"status"`
	CurrentTrack     *catalog.Track  `json:"currentTrack"`
	PositionMs       int64           `json:"positionMs"`
	DurationMs       int64           `json:"durationMs"`
	Volume           float64         `json:"volume"`
	IsMuted          bool            `json:"isMuted"`
	Shuffle          bool            `json:"shuffle"`
	Repeat           RepeatMode      `json:"repeat"`
	Transition       TransitionMode  `json:"transition"`
	Queue            []catalog.Track `json:"queue"`
	QueueMeta        []QueueItemMeta `json:"queueMeta,omitempty"`
	QueueIndex       int             `json:"queueIndex"`
	AutoplayEnabled  bool            `json:"autoplayEnabled"`
	AutoplayStatus   string          `json:"autoplayStatus,omitempty"`
	AudioEngineReady bool            `json:"audioEngineReady"`
	Buffering        bool            `json:"buffering"`
	LastError        string          `json:"lastError,omitempty"`
	FlowStatus       string          `json:"flowStatus,omitempty"`
}

// DefaultState returns the initial idle playback state.
func DefaultState() State {
	return State{
		Status:           StatusStopped,
		Volume:           0.82,
		Repeat:           RepeatOff,
		Transition:       TransitionFlow,
		Queue:            []catalog.Track{},
		QueueMeta:        []QueueItemMeta{},
		QueueIndex:       -1,
		AutoplayEnabled:  true,
		AutoplayStatus:   "idle",
		AudioEngineReady: false,
	}
}
