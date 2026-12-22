package playback

import (
	"context"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"overtune/internal/catalog"
	"overtune/internal/transition"
)

// StateListener is invoked whenever playback state mutates.
type StateListener func(State)

// ResolvedStream holds a playable file path or remote HTTP stream with optional headers.
type ResolvedStream struct {
	URL     string
	Headers map[string]string
}

// StreamResolver resolves a logical Track into a playable ResolvedStream.
// forceRefresh=true bypasses any cached expiring URL.
type StreamResolver func(ctx context.Context, track catalog.Track, forceRefresh bool) (ResolvedStream, error)

// QueuePersister persists queue state whenever it changes.
type QueuePersister func(queue []catalog.Track, queueIndex int)

// AnalysisProvider supplies TrackAnalysis for Flow transition planning.
type AnalysisProvider func(ctx context.Context, track catalog.Track) transition.TrackAnalysis

// Controller owns the authoritative playback and queue state.
type Controller struct {
	mu               sync.RWMutex
	state            State
	listener         StateListener
	engine           *Engine
	resolver         StreamResolver
	queueSaver       QueuePersister
	flowSettings     func() transition.FlowSettings
	analysisProvider AnalysisProvider

	playSeq       atomic.Uint64
	tickerStop    chan struct{}
	transitioning atomic.Bool
	preloadedID   string
}

// NewController creates a playback Controller with an optional state change listener.
func NewController(listener StateListener) *Controller {
	return &Controller{
		state:    DefaultState(),
		listener: listener,
	}
}

// SetQueuePersister registers a callback to persist queue snapshots.
func (c *Controller) SetQueuePersister(fn QueuePersister) {
	c.mu.Lock()
	c.queueSaver = fn
	c.mu.Unlock()
}

// SetFlowSettingsProvider registers a callback returning current FlowSettings.
func (c *Controller) SetFlowSettingsProvider(fn func() transition.FlowSettings) {
	c.mu.Lock()
	c.flowSettings = fn
	c.mu.Unlock()
}

// SetAnalysisProvider registers a callback returning TrackAnalysis for Flow planning.
func (c *Controller) SetAnalysisProvider(fn AnalysisProvider) {
	c.mu.Lock()
	c.analysisProvider = fn
	c.mu.Unlock()
}

// AttachAudioEngine wires an audio Engine and StreamResolver into the controller.
func (c *Controller) AttachAudioEngine(engine *Engine, resolver StreamResolver) {
	c.mu.Lock()
	c.engine = engine
	c.resolver = resolver
	c.state.AudioEngineReady = engine != nil
	if engine != nil {
		engine.SetVolume(c.state.Volume)
		engine.SetMuted(c.state.IsMuted)
		engine.SetCallbacks(func() {
			c.handleEOF()
		}, func(err error) {
			c.handleEngineError(err)
		})
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()

	if engine != nil {
		c.startProgressTicker()
	}
	c.notify(snap)
}

// RestoreQueue restores a persisted queue and index on startup (in stopped/paused state).
func (c *Controller) RestoreQueue(queue []catalog.Track, index int) State {
	c.mu.Lock()
	c.state.Queue = append([]catalog.Track(nil), queue...)
	if len(c.state.Queue) > 0 && index >= 0 && index < len(c.state.Queue) {
		c.setCurrentIndexLocked(index)
		c.state.Status = StatusPaused
	} else {
		c.state.QueueIndex = -1
		c.state.CurrentTrack = nil
		c.state.Status = StatusStopped
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()
	c.notify(snap)
	return snap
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
	c.state.LastError = ""
	c.preloadedID = ""
	c.transitioning.Store(false)
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.startEngineAsync(engine, resolver, t, 0, false)
	c.notify(snap)
	return snap
}

// PlayAt jumps to a specific queue index and starts playback.
func (c *Controller) PlayAt(index int) State {
	c.mu.Lock()
	if index < 0 || index >= len(c.state.Queue) {
		snap := c.snapshotLocked()
		c.mu.Unlock()
		return snap
	}
	c.setCurrentIndexLocked(index)
	c.state.Status = StatusPlaying
	c.state.LastError = ""
	c.preloadedID = ""
	track := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.startEngineAsync(engine, resolver, track, 0, false)
	c.notify(snap)
	return snap
}

// PlayNext inserts a track immediately after the current queue index.
func (c *Controller) PlayNext(track catalog.Track) State {
	c.mu.Lock()
	if len(c.state.Queue) == 0 || c.state.CurrentTrack == nil {
		c.state.Queue = []catalog.Track{track}
		c.setCurrentIndexLocked(0)
	} else {
		insertAt := c.state.QueueIndex + 1
		c.state.Queue = append(c.state.Queue, catalog.Track{})
		copy(c.state.Queue[insertAt+1:], c.state.Queue[insertAt:])
		c.state.Queue[insertAt] = track
	}
	snap := c.snapshotLocked()
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.notify(snap)
	return snap
}

// ReorderQueue moves an item from fromIndex to toIndex while preserving QueueIndex.
func (c *Controller) ReorderQueue(fromIndex, toIndex int) State {
	c.mu.Lock()
	n := len(c.state.Queue)
	if fromIndex < 0 || fromIndex >= n || toIndex < 0 || toIndex >= n || fromIndex == toIndex {
		snap := c.snapshotLocked()
		c.mu.Unlock()
		return snap
	}

	item := c.state.Queue[fromIndex]
	c.state.Queue = append(c.state.Queue[:fromIndex], c.state.Queue[fromIndex+1:]...)
	c.state.Queue = append(c.state.Queue, catalog.Track{})
	copy(c.state.Queue[toIndex+1:], c.state.Queue[toIndex:])
	c.state.Queue[toIndex] = item

	if c.state.QueueIndex == fromIndex {
		c.state.QueueIndex = toIndex
	} else if fromIndex < c.state.QueueIndex && toIndex >= c.state.QueueIndex {
		c.state.QueueIndex--
	} else if fromIndex > c.state.QueueIndex && toIndex <= c.state.QueueIndex {
		c.state.QueueIndex++
	}

	snap := c.snapshotLocked()
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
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

// Next advances to the next track in the queue respecting repeat and shuffle modes.
func (c *Controller) Next() State {
	c.mu.Lock()
	if len(c.state.Queue) == 0 {
		snap := c.snapshotLocked()
		c.mu.Unlock()
		return snap
	}

	nextIdx := c.nextIndexLocked()
	if nextIdx == -1 {
		c.state.Status = StatusStopped
		c.state.PositionMs = 0
		snap := c.snapshotLocked()
		engine := c.engine
		c.mu.Unlock()
		if engine != nil {
			_ = engine.Stop()
		}
		c.notify(snap)
		return snap
	}

	c.setCurrentIndexLocked(nextIdx)
	c.state.Status = StatusPlaying
	c.state.LastError = ""
	c.preloadedID = ""
	track := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.startEngineAsync(engine, resolver, track, 0, false)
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
		track := *c.state.CurrentTrack
		snap := c.snapshotLocked()
		engine := c.engine
		resolver := c.resolver
		c.mu.Unlock()
		c.startEngineAsync(engine, resolver, track, 0, false)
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
	c.state.LastError = ""
	c.preloadedID = ""
	track := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.startEngineAsync(engine, resolver, track, 0, false)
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
		c.startEngineAsync(engine, resolver, *trackCopy, time.Duration(positionMs)*time.Millisecond, false)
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
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.notify(snap)
	return snap
}

// RemoveFromQueue removes the track at index if within bounds.
func (c *Controller) RemoveFromQueue(index int) State {
	c.mu.Lock()
	removedCurrent := false
	if index >= 0 && index < len(c.state.Queue) {
		c.state.Queue = append(c.state.Queue[:index], c.state.Queue[index+1:]...)
		if len(c.state.Queue) == 0 {
			c.state.CurrentTrack = nil
			c.state.QueueIndex = -1
			c.state.Status = StatusStopped
			c.state.PositionMs = 0
			c.state.DurationMs = 0
			removedCurrent = true
		} else if index == c.state.QueueIndex {
			if c.state.QueueIndex >= len(c.state.Queue) {
				c.state.QueueIndex = len(c.state.Queue) - 1
			}
			c.setCurrentIndexLocked(c.state.QueueIndex)
			removedCurrent = true
		} else if index < c.state.QueueIndex {
			c.state.QueueIndex--
		}
	}
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if removedCurrent {
		if snap.CurrentTrack != nil && snap.Status == StatusPlaying {
			c.startEngineAsync(engine, resolver, *snap.CurrentTrack, 0, false)
		} else if engine != nil {
			_ = engine.Stop()
		}
	}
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
	c.state.LastError = ""
	snap := c.snapshotLocked()
	engine := c.engine
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if engine != nil {
		_ = engine.Stop()
	}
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

// Close stops background progress tickers.
func (c *Controller) Close() {
	c.mu.Lock()
	ch := c.tickerStop
	c.tickerStop = nil
	c.mu.Unlock()
	if ch != nil {
		close(ch)
	}
}

func (c *Controller) startProgressTicker() {
	c.mu.Lock()
	if c.tickerStop != nil {
		c.mu.Unlock()
		return
	}
	stop := make(chan struct{})
	c.tickerStop = stop
	c.mu.Unlock()

	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				c.tickProgress()
			}
		}
	}()
}

func (c *Controller) tickProgress() {
	c.mu.Lock()
	if c.engine == nil || c.state.Status != StatusPlaying || c.state.CurrentTrack == nil {
		c.mu.Unlock()
		return
	}
	posMs := c.engine.Position().Milliseconds()
	if c.state.DurationMs > 0 && posMs > c.state.DurationMs {
		posMs = c.state.DurationMs
	}
	c.state.PositionMs = posMs

	// Preload next track 10 seconds before track end.
	nextIdx := c.nextIndexLocked()
	var preloadTrack *catalog.Track
	if nextIdx >= 0 && c.state.DurationMs > 12000 && posMs >= c.state.DurationMs-10000 {
		cand := c.state.Queue[nextIdx]
		if cand.ID != c.preloadedID {
			c.preloadedID = cand.ID
			preloadTrack = &cand
		}
	}

	// Trigger Flow/Crossfade transition when entering transition window.
	var triggerTransition bool
	if nextIdx >= 0 && c.state.Transition != TransitionOff && c.state.DurationMs > 8000 {
		windowMs := int64(4000)
		if c.state.Transition == TransitionGapless {
			windowMs = 400
		} else if c.flowSettings != nil {
			fs := c.flowSettings()
			if fs.TransitionDurationMs > 0 {
				windowMs = int64(fs.TransitionDurationMs)
			}
		}
		if posMs >= c.state.DurationMs-windowMs && c.engine.StandbyReady() && !c.transitioning.Swap(true) {
			triggerTransition = true
		}
	}

	engine := c.engine
	resolver := c.resolver
	snap := c.snapshotLocked()
	c.mu.Unlock()

	c.notify(snap)

	if preloadTrack != nil && resolver != nil {
		go func(tr catalog.Track) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if stream, err := resolver(ctx, tr, false); err == nil && stream.URL != "" {
				engine.PreloadStandby(stream.URL, stream.Headers, 0)
			}
		}(*preloadTrack)
	}

	if triggerTransition {
		go c.executeAutoTransition()
	}
}

func (c *Controller) executeAutoTransition() {
	defer c.transitioning.Store(false)

	c.mu.RLock()
	engine := c.engine
	curTrack := c.state.CurrentTrack
	nextIdx := c.nextIndexLocked()
	if engine == nil || nextIdx < 0 || nextIdx >= len(c.state.Queue) {
		c.mu.RUnlock()
		return
	}
	nextTrack := c.state.Queue[nextIdx]
	mode := c.state.Transition
	var fs transition.FlowSettings
	if c.flowSettings != nil {
		fs = c.flowSettings()
	} else {
		fs = transition.DefaultFlowSettings()
	}
	analyzer := c.analysisProvider
	c.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var plan transition.TransitionPlan
	switch mode {
	case TransitionGapless:
		plan = transition.TransitionPlan{
			Strategy:     transition.StrategyGapless,
			DurationMs:   300,
			OutgoingGain: 1.0,
			IncomingGain: 1.0,
			Reason:       "Gapless transition",
		}
	case TransitionFlow:
		if analyzer != nil && curTrack != nil {
			outA := analyzer(ctx, *curTrack)
			inA := analyzer(ctx, nextTrack)
			plan = transition.NewPlanner().Plan(outA, inA, fs)
		} else {
			plan = transition.TransitionPlan{
				Strategy:     transition.StrategyCrossfade,
				DurationMs:   fs.TransitionDurationMs,
				OutgoingGain: 1.0,
				IncomingGain: 1.0,
				Reason:       "Flow fallback crossfade",
			}
		}
	default:
		plan = transition.TransitionPlan{
			Strategy:     transition.StrategyCrossfade,
			DurationMs:   fs.TransitionDurationMs,
			OutgoingGain: 1.0,
			IncomingGain: 1.0,
			Reason:       "Equal-power crossfade",
		}
	}

	if err := engine.TransitionToStandby(ctx, plan); err != nil {
		return
	}

	c.mu.Lock()
	if nextIdx >= 0 && nextIdx < len(c.state.Queue) {
		c.setCurrentIndexLocked(nextIdx)
		c.state.Status = StatusPlaying
		c.state.FlowStatus = plan.Reason
		c.preloadedID = ""
	}
	snap := c.snapshotLocked()
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.notify(snap)
}

func (c *Controller) handleEOF() {
	if c.transitioning.Load() {
		return
	}
	c.mu.RLock()
	rep := c.state.Repeat
	cur := c.state.CurrentTrack
	engine := c.engine
	resolver := c.resolver
	c.mu.RUnlock()

	if rep == RepeatOne && cur != nil {
		c.startEngineAsync(engine, resolver, *cur, 0, false)
		return
	}
	c.Next()
}

func (c *Controller) handleEngineError(err error) {
	c.mu.Lock()
	cur := c.state.CurrentTrack
	c.state.LastError = err.Error()
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	c.mu.Unlock()

	c.notify(snap)

	// Attempt one forced stream refresh recovery if remote track failed.
	if cur != nil && cur.SourceType == "youtube" && resolver != nil {
		c.startEngineAsync(engine, resolver, *cur, time.Duration(snap.PositionMs)*time.Millisecond, true)
	}
}

func (c *Controller) startEngineAsync(
	engine *Engine,
	resolver StreamResolver,
	track catalog.Track,
	startAt time.Duration,
	forceRefresh bool,
) {
	if engine == nil || resolver == nil {
		return
	}
	seq := c.playSeq.Add(1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		stream, err := resolver(ctx, track, forceRefresh)
		if c.playSeq.Load() != seq {
			return // Stale skip/play request; ignore.
		}
		if err != nil || stream.URL == "" {
			c.mu.Lock()
			if err != nil {
				c.state.LastError = err.Error()
			}
			snap := c.snapshotLocked()
			c.mu.Unlock()
			c.notify(snap)
			return
		}
		if err := engine.PlaySourceWithHeaders(ctx, stream.URL, stream.Headers, startAt); err != nil {
			c.mu.Lock()
			c.state.LastError = err.Error()
			snap := c.snapshotLocked()
			c.mu.Unlock()
			c.notify(snap)
		}
	}()
}

func (c *Controller) nextIndexLocked() int {
	n := len(c.state.Queue)
	if n == 0 {
		return -1
	}
	if c.state.Shuffle && n > 1 {
		for {
			cand := rand.Intn(n)
			if cand != c.state.QueueIndex {
				return cand
			}
		}
	}
	nextIdx := c.state.QueueIndex + 1
	if nextIdx >= n {
		if c.state.Repeat == RepeatAll {
			return 0
		}
		return -1
	}
	return nextIdx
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

func findTrackIndex(queue []catalog.Track, trackID string) int {
	for i, t := range queue {
		if t.ID == trackID {
			return i
		}
	}
	return -1
}
