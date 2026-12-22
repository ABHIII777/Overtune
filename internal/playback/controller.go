package playback

import (
	"context"
	"sync"
	"time"

	"overtune/internal/catalog"
)

// StateListener is invoked whenever playback state mutates.
type StateListener func(State)

// SourceResolver resolves a logical Track into a playable file path or stream URL.
type SourceResolver func(ctx context.Context, track catalog.Track) (string, error)

// Controller owns the authoritative playback and queue state.
type Controller struct {
	mu       sync.RWMutex
	state    State
	listener StateListener
	engine   *Engine
	resolver SourceResolver
}

// NewController creates a playback Controller with an optional state change listener.
func NewController(listener StateListener) *Controller {
	return &Controller{
		state:    DefaultState(),
		listener: listener,
	}
}

// AttachAudioEngine wires an audio Engine and SourceResolver into the controller,
// marking AudioEngineReady = true.
func (c *Controller) AttachAudioEngine(engine *Engine, resolver SourceResolver) {
	c.mu.Lock()
	c.engine = engine
	c.resolver = resolver
	c.state.AudioEngineReady = engine != nil
	if engine != nil {
		engine.SetVolume(c.state.Volume)
		engine.SetMuted(c.state.IsMuted)
		engine.SetCallbacks(func() {
			c.Next()
		}, nil)
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()
	c.notify(snap)
}

// State returns a snapshot copy of the current playback state.
func (c *Controller) State() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.snapshotLocked()
}

// PlayTrack starts playback of track and optionally replaces the queue.
func (c *Controller) PlayTrack(track catalog.Track, queue []catalog.Track) State {
	c.mu.Lock()
	if len(queue) > 0 {
		c.state.Queue = append([]catalog.Track(nil), queue...)
		c.state.QueueIndex = findTrackIndex(c.state.Queue, track.ID)
		if c.state.QueueIndex == -1 {
			c.state.Queue = append([]catalog.Track{track}, c.state.Queue...)
			c.state.QueueIndex = 0
		}
	} else {
		idx := findTrackIndex(c.state.Queue, track.ID)
		if idx == -1 {
			c.state.Queue = []catalog.Track{track}
			c.state.QueueIndex = 0
		} else {
			c.state.QueueIndex = idx
		}
	}

	t := track
	c.state.CurrentTrack = &t
	c.state.PositionMs = 0
	c.state.DurationMs = track.DurationMs
	c.state.Status = StatusPlaying
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	c.mu.Unlock()

	c.startEngineAsync(engine, resolver, t, 0)
	c.notify(snap)
	return snap
}

// TogglePlayPause toggles between playing and paused when a track is loaded.
func (c *Controller) TogglePlayPause() State {
	c.mu.Lock()
	var becamePlaying *bool
	if c.state.CurrentTrack != nil {
		if c.state.Status == StatusPlaying {
			c.state.Status = StatusPaused
			v := false
			becamePlaying = &v
		} else {
			c.state.Status = StatusPlaying
			v := true
			becamePlaying = &v
		}
	}
	snap := c.snapshotLocked()
	engine := c.engine
	c.mu.Unlock()

	if engine != nil && becamePlaying != nil {
		if *becamePlaying {
			_ = engine.Resume()
		} else {
			_ = engine.Pause()
		}
	}
	c.notify(snap)
	return snap
}

// Next advances to the next track in the queue respecting repeat mode.
func (c *Controller) Next() State {
	c.mu.Lock()
	if len(c.state.Queue) == 0 {
		snap := c.snapshotLocked()
		c.mu.Unlock()
		return snap
	}

	nextIdx := c.state.QueueIndex + 1
	if nextIdx >= len(c.state.Queue) {
		if c.state.Repeat == RepeatAll {
			nextIdx = 0
		} else {
			c.state.Status = StatusStopped
			c.state.PositionMs = 0
			snap := c.snapshotLocked()
			c.mu.Unlock()
			c.notify(snap)
			return snap
		}
	}

	c.setCurrentIndexLocked(nextIdx)
	c.state.Status = StatusPlaying
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	track := *c.state.CurrentTrack
	c.mu.Unlock()

	c.startEngineAsync(engine, resolver, track, 0)
	c.notify(snap)
	return snap
}

// Previous restarts the current track if past 3 seconds, or moves to the previous track.
func (c *Controller) Previous() State {
	c.mu.Lock()
	if len(c.state.Queue) == 0 {
		snap := c.snapshotLocked()
		c.mu.Unlock()
		return snap
	}

	if c.state.PositionMs > 3000 {
		c.state.PositionMs = 0
		snap := c.snapshotLocked()
		c.mu.Unlock()
		c.notify(snap)
		return snap
	}

	prevIdx := c.state.QueueIndex - 1
	if prevIdx < 0 {
		if c.state.Repeat == RepeatAll {
			prevIdx = len(c.state.Queue) - 1
		} else {
			prevIdx = 0
		}
	}

	c.setCurrentIndexLocked(prevIdx)
	c.state.Status = StatusPlaying
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	track := *c.state.CurrentTrack
	c.mu.Unlock()

	c.startEngineAsync(engine, resolver, track, 0)
	c.notify(snap)
	return snap
}

// Seek updates the current playback position clamped to [0, DurationMs].
func (c *Controller) Seek(positionMs int64) State {
	c.mu.Lock()
	var trackCopy *catalog.Track
	if c.state.CurrentTrack != nil {
		if positionMs < 0 {
			positionMs = 0
		}
		if c.state.DurationMs > 0 && positionMs > c.state.DurationMs {
			positionMs = c.state.DurationMs
		}
		c.state.PositionMs = positionMs
		t := *c.state.CurrentTrack
		trackCopy = &t
	}
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	c.mu.Unlock()

	if trackCopy != nil {
		c.startEngineAsync(engine, resolver, *trackCopy, time.Duration(positionMs)*time.Millisecond)
	}
	c.notify(snap)
	return snap
}

// SetVolume sets volume clamped to [0.0, 1.0].
func (c *Controller) SetVolume(volume float64) State {
	c.mu.Lock()
	if volume < 0 {
		volume = 0
	} else if volume > 1 {
		volume = 1
	}
	c.state.Volume = volume
	if volume > 0 {
		c.state.IsMuted = false
	}
	snap := c.snapshotLocked()
	engine := c.engine
	c.mu.Unlock()

	if engine != nil {
		engine.SetVolume(snap.Volume)
		engine.SetMuted(snap.IsMuted)
	}
	c.notify(snap)
	return snap
}

// ToggleMute toggles the mute flag without losing the configured volume level.
func (c *Controller) ToggleMute() State {
	c.mu.Lock()
	c.state.IsMuted = !c.state.IsMuted
	snap := c.snapshotLocked()
	engine := c.engine
	c.mu.Unlock()

	if engine != nil {
		engine.SetMuted(snap.IsMuted)
	}
	c.notify(snap)
	return snap
}

// ToggleShuffle toggles shuffle mode.
func (c *Controller) ToggleShuffle() State {
	c.mu.Lock()
	c.state.Shuffle = !c.state.Shuffle
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)
	return snap
}

// CycleRepeat cycles through off -> all -> one -> off.
func (c *Controller) CycleRepeat() State {
	c.mu.Lock()
	switch c.state.Repeat {
	case RepeatOff:
		c.state.Repeat = RepeatAll
	case RepeatAll:
		c.state.Repeat = RepeatOne
	default:
		c.state.Repeat = RepeatOff
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)
	return snap
}

// SetTransitionMode updates the transition mode if valid.
func (c *Controller) SetTransitionMode(mode TransitionMode) State {
	c.mu.Lock()
	switch mode {
	case TransitionOff, TransitionGapless, TransitionCrossfade, TransitionFlow:
		c.state.Transition = mode
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)
	return snap
}

// AddToQueue appends a track to the end of the queue.
func (c *Controller) AddToQueue(track catalog.Track) State {
	c.mu.Lock()
	c.state.Queue = append(c.state.Queue, track)
	if c.state.CurrentTrack == nil {
		c.setCurrentIndexLocked(0)
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)
	return snap
}

// RemoveFromQueue removes the track at index if within bounds.
func (c *Controller) RemoveFromQueue(index int) State {
	c.mu.Lock()
	if index >= 0 && index < len(c.state.Queue) {
		c.state.Queue = append(c.state.Queue[:index], c.state.Queue[index+1:]...)
		if len(c.state.Queue) == 0 {
			c.state.CurrentTrack = nil
			c.state.QueueIndex = -1
			c.state.Status = StatusStopped
			c.state.PositionMs = 0
			c.state.DurationMs = 0
		} else if index == c.state.QueueIndex {
			if c.state.QueueIndex >= len(c.state.Queue) {
				c.state.QueueIndex = len(c.state.Queue) - 1
			}
			c.setCurrentIndexLocked(c.state.QueueIndex)
		} else if index < c.state.QueueIndex {
			c.state.QueueIndex--
		}
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)
	return snap
}

// ClearQueue empties the queue and resets playback to stopped.
func (c *Controller) ClearQueue() State {
	c.mu.Lock()
	c.state.Queue = []catalog.Track{}
	c.state.QueueIndex = -1
	c.state.CurrentTrack = nil
	c.state.Status = StatusStopped
	c.state.PositionMs = 0
	c.state.DurationMs = 0
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)
	return snap
}

// SyncLikedTrack updates liked status on any matching track in the queue or current track.
func (c *Controller) SyncLikedTrack(updated catalog.Track) {
	c.mu.Lock()
	changed := false
	if c.state.CurrentTrack != nil && c.state.CurrentTrack.ID == updated.ID {
		t := *c.state.CurrentTrack
		t.IsLiked = updated.IsLiked
		c.state.CurrentTrack = &t
		changed = true
	}
	for i := range c.state.Queue {
		if c.state.Queue[i].ID == updated.ID {
			c.state.Queue[i].IsLiked = updated.IsLiked
			changed = true
		}
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()

	if changed {
		c.notify(snap)
	}
}

func (c *Controller) setCurrentIndexLocked(idx int) {
	c.state.QueueIndex = idx
	t := c.state.Queue[idx]
	c.state.CurrentTrack = &t
	c.state.PositionMs = 0
	c.state.DurationMs = t.DurationMs
}

func (c *Controller) snapshotLocked() State {
	snap := c.state
	snap.Queue = append([]catalog.Track(nil), c.state.Queue...)
	if c.state.CurrentTrack != nil {
		t := *c.state.CurrentTrack
		snap.CurrentTrack = &t
	}
	return snap
}

func (c *Controller) notify(snap State) {
	if c.listener != nil {
		c.listener(snap)
	}
}

func (c *Controller) startEngineAsync(
	engine *Engine,
	resolver SourceResolver,
	track catalog.Track,
	startAt time.Duration,
) {
	if engine == nil || resolver == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		src, err := resolver(ctx, track)
		if err != nil || src == "" {
			return
		}
		_ = engine.PlaySource(ctx, src, startAt)
	}()
}

func findTrackIndex(queue []catalog.Track, trackID string) int {
	for i, t := range queue {
		if t.ID == trackID {
			return i
		}
	}
	return -1
}
