package playback

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"overtune/internal/audio"
	"overtune/internal/catalog"
	"overtune/internal/transition"
)

// StateListener is invoked whenever playback state mutates.
type StateListener func(State)

// ResolvedStream holds a playable file path or remote HTTP stream with optional headers.
type ResolvedStream struct {
	URL            string
	Headers        map[string]string
	DurationMs     int64
	MimeType       string
	BitrateBps     int
	LoudnessDB     float64
	FallbackOpener func(ctx context.Context) (io.ReadCloser, error)
}

// StreamResolver resolves a logical Track into a playable ResolvedStream.
// forceRefresh=true bypasses any cached expiring URL.
type StreamResolver func(ctx context.Context, track catalog.Track, forceRefresh bool) (ResolvedStream, error)

// QueuePersister persists queue state whenever it changes.
type QueuePersister func(queue []catalog.Track, queueIndex int)

// AnalysisProvider supplies TrackAnalysis for Flow transition planning.
type AnalysisProvider func(ctx context.Context, track catalog.Track) transition.TrackAnalysis

// HistoryRecorder records that a track started playing.
type HistoryRecorder func(ctx context.Context, track catalog.Track)

// AutoplayTriggerFunc asynchronously replenishes the upcoming queue when exhausted.
type AutoplayTriggerFunc func(current catalog.Track, queue []catalog.Track, queueIndex int, positionMs int64, gen uint64)

// AutoplayFillSyncFunc synchronously replenishes the upcoming queue when Next() hits the end.
type AutoplayFillSyncFunc func(ctx context.Context, current catalog.Track, queue []catalog.Track, queueIndex int, positionMs int64, gen uint64) ([]catalog.Track, []QueueItemMeta)

// FeedbackRecorder persists behavioral signals (play, complete, skip).
type FeedbackRecorder func(ctx context.Context, track catalog.Track, event string, positionMs, durationMs int64)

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
	historyRecorder  HistoryRecorder
	autoplayTrigger  AutoplayTriggerFunc
	autoplayFillSync AutoplayFillSyncFunc
	feedbackRecorder FeedbackRecorder

	shuffleOrder []int
	shufflePos   int

	playSeq       atomic.Uint64
	queueGen      atomic.Uint64
	streamRetries atomic.Int32
	tickerStop    chan struct{}
	transitioning atomic.Bool
	preloadedID   string
	preloadedGen  uint64
	preloadOffset int64
}

// NewController creates a playback Controller with an optional state change listener.
func NewController(listener StateListener) *Controller {
	return &Controller{
		state:    DefaultState(),
		listener: listener,
	}
}

func (c *Controller) SetQueuePersister(fn QueuePersister) {
	c.mu.Lock()
	c.queueSaver = fn
	c.mu.Unlock()
}

func (c *Controller) SetFlowSettingsProvider(fn func() transition.FlowSettings) {
	c.mu.Lock()
	c.flowSettings = fn
	c.mu.Unlock()
}

func (c *Controller) SetAnalysisProvider(fn AnalysisProvider) {
	c.mu.Lock()
	c.analysisProvider = fn
	c.mu.Unlock()
}

func (c *Controller) SetHistoryRecorder(fn HistoryRecorder) {
	c.mu.Lock()
	c.historyRecorder = fn
	c.mu.Unlock()
}

// SetAutoplayHooks registers Smart Queue trigger and synchronous fill callbacks.
func (c *Controller) SetAutoplayHooks(trigger AutoplayTriggerFunc, fillSync AutoplayFillSyncFunc) {
	c.mu.Lock()
	c.autoplayTrigger = trigger
	c.autoplayFillSync = fillSync
	c.mu.Unlock()
}

// SetFeedbackRecorder registers a behavioral feedback callback.
func (c *Controller) SetFeedbackRecorder(fn FeedbackRecorder) {
	c.mu.Lock()
	c.feedbackRecorder = fn
	c.mu.Unlock()
}

// SetAutoplayEnabled toggles Smart Queue autoplay.
func (c *Controller) SetAutoplayEnabled(enabled bool) State {
	c.mu.Lock()
	c.state.AutoplayEnabled = enabled
	if !enabled {
		c.state.AutoplayStatus = "disabled"
	} else if c.state.AutoplayStatus == "disabled" || c.state.AutoplayStatus == "" {
		c.state.AutoplayStatus = "idle"
	}
	snap := c.snapshotLocked()
	c.mu.Unlock()
	c.notify(snap)
	return snap
}

// SetAutoplayStatus updates the Smart Queue status string and notifies listeners.
func (c *Controller) SetAutoplayStatus(status string) {
	c.mu.Lock()
	if c.state.AutoplayStatus == status {
		c.mu.Unlock()
		return
	}
	c.state.AutoplayStatus = status
	snap := c.snapshotLocked()
	c.mu.Unlock()
	c.notify(snap)
}

// AppendSmartQueue appends Smart Queue recommendations only if autoplay is still enabled
// and the queue generation matches expectedGen (so manual edits always take precedence).
func (c *Controller) AppendSmartQueue(tracks []catalog.Track, meta []QueueItemMeta, expectedGen uint64) (State, bool) {
	if len(tracks) == 0 {
		return State{}, false
	}
	c.mu.Lock()
	if !c.state.AutoplayEnabled || c.queueGen.Load() != expectedGen {
		c.mu.Unlock()
		return State{}, false
	}

	existing := make(map[string]bool, len(c.state.Queue)+1)
	if c.state.CurrentTrack != nil && c.state.CurrentTrack.ID != "" {
		existing[c.state.CurrentTrack.ID] = true
	}
	for _, qt := range c.state.Queue {
		if qt.ID != "" {
			existing[qt.ID] = true
		}
	}

	c.syncQueueMetaLocked("manual")
	added := 0
	for i, t := range tracks {
		if t.ID == "" || existing[t.ID] {
			continue
		}
		existing[t.ID] = true
		c.state.Queue = append(c.state.Queue, t)
		m := QueueItemMeta{Source: "smart_queue", Reason: "Recommended for your queue"}
		if i < len(meta) && meta[i].Source != "" {
			m = meta[i]
		}
		c.state.QueueMeta = append(c.state.QueueMeta, m)
		added++
	}
	if added == 0 {
		c.mu.Unlock()
		return State{}, false
	}

	if c.state.CurrentTrack == nil {
		c.setCurrentIndexLocked(0)
	}
	c.invalidatePreloadLocked()
	c.rebuildShuffleOrderLocked()
	snap := c.snapshotLocked()
	saver := c.queueSaver
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	c.notify(snap)
	return snap, true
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

// RestoreQueue restores a persisted queue and index on startup (paused, engine not yet started).
func (c *Controller) RestoreQueue(queue []catalog.Track, index int) State {
	c.mu.Lock()
	c.state.Queue = append([]catalog.Track(nil), queue...)
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	if len(c.state.Queue) > 0 && index >= 0 && index < len(c.state.Queue) {
		c.setCurrentIndexLocked(index)
		c.state.Status = StatusPaused
	} else {
		c.state.QueueIndex = -1
		c.state.CurrentTrack = nil
		c.state.Status = StatusStopped
	}
	c.rebuildShuffleOrderLocked()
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
		c.state.QueueMeta = make([]QueueItemMeta, len(c.state.Queue))
		for i := range c.state.QueueMeta {
			c.state.QueueMeta[i] = QueueItemMeta{Source: "manual"}
		}
		c.state.QueueIndex = findTrackIndex(c.state.Queue, track.ID)
		if c.state.QueueIndex == -1 {
			c.state.Queue = append([]catalog.Track{track}, c.state.Queue...)
			c.state.QueueMeta = append([]QueueItemMeta{{Source: "manual"}}, c.state.QueueMeta...)
			c.state.QueueIndex = 0
		}
	} else {
		idx := findTrackIndex(c.state.Queue, track.ID)
		if idx == -1 {
			c.state.Queue = []catalog.Track{track}
			c.state.QueueMeta = []QueueItemMeta{{Source: "manual"}}
			c.state.QueueIndex = 0
		} else {
			c.syncQueueMetaLocked("manual")
			c.state.QueueIndex = idx
		}
	}

	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.streamRetries.Store(0)
	c.rebuildShuffleOrderLocked()

	t := track
	c.state.CurrentTrack = &t
	c.state.PositionMs = 0
	c.state.DurationMs = track.DurationMs
	c.state.Status = StatusPlaying
	c.state.Buffering = c.engine != nil && c.resolver != nil
	c.state.LastError = ""
	c.state.FlowStatus = ""
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	rec := c.historyRecorder
	fb := c.feedbackRecorder
	var smartTrigger AutoplayTriggerFunc
	var smartGen uint64
	var smartQueueCopy []catalog.Track
	var smartQueueIdx int
	if c.state.AutoplayEnabled && c.state.Repeat != RepeatOne && c.nextIndexLocked(false) == -1 && c.autoplayTrigger != nil {
		smartTrigger = c.autoplayTrigger
		smartGen = c.queueGen.Load()
		smartQueueCopy = append([]catalog.Track(nil), c.state.Queue...)
		smartQueueIdx = c.state.QueueIndex
	}
	c.mu.Unlock()

	if engine != nil {
		_ = engine.Stop()
	}
	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if rec != nil {
		go rec(context.Background(), t)
	}
	if fb != nil {
		go fb(context.Background(), t, "play", 0, t.DurationMs)
	}
	if smartTrigger != nil {
		smartTrigger(t, smartQueueCopy, smartQueueIdx, 0, smartGen)
	}
	c.startEngineAsync(engine, resolver, t, 0, false, false)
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
	c.syncShufflePosLocked(index)
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.streamRetries.Store(0)
	c.state.Status = StatusPlaying
	c.state.LastError = ""
	c.state.FlowStatus = ""
	track := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	rec := c.historyRecorder
	c.mu.Unlock()

	if engine != nil {
		_ = engine.Stop()
	}
	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if rec != nil {
		go rec(context.Background(), track)
	}
	c.startEngineAsync(engine, resolver, track, 0, false, false)
	c.notify(snap)
	return snap
}

// PlayNext inserts a track immediately after the current queue index.
func (c *Controller) PlayNext(track catalog.Track) State {
	c.mu.Lock()
	c.syncQueueMetaLocked("manual")
	if len(c.state.Queue) == 0 || c.state.CurrentTrack == nil {
		c.state.Queue = []catalog.Track{track}
		c.state.QueueMeta = []QueueItemMeta{{Source: "manual"}}
		c.setCurrentIndexLocked(0)
	} else {
		insertAt := c.state.QueueIndex + 1
		c.state.Queue = append(c.state.Queue, catalog.Track{})
		copy(c.state.Queue[insertAt+1:], c.state.Queue[insertAt:])
		c.state.Queue[insertAt] = track

		c.state.QueueMeta = append(c.state.QueueMeta, QueueItemMeta{})
		copy(c.state.QueueMeta[insertAt+1:], c.state.QueueMeta[insertAt:])
		c.state.QueueMeta[insertAt] = QueueItemMeta{Source: "manual"}
	}
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.rebuildShuffleOrderLocked()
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

	c.syncQueueMetaLocked("manual")
	item := c.state.Queue[fromIndex]
	c.state.Queue = append(c.state.Queue[:fromIndex], c.state.Queue[fromIndex+1:]...)
	c.state.Queue = append(c.state.Queue, catalog.Track{})
	copy(c.state.Queue[toIndex+1:], c.state.Queue[toIndex:])
	c.state.Queue[toIndex] = item

	metaItem := c.state.QueueMeta[fromIndex]
	c.state.QueueMeta = append(c.state.QueueMeta[:fromIndex], c.state.QueueMeta[fromIndex+1:]...)
	c.state.QueueMeta = append(c.state.QueueMeta, QueueItemMeta{})
	copy(c.state.QueueMeta[toIndex+1:], c.state.QueueMeta[toIndex:])
	c.state.QueueMeta[toIndex] = metaItem

	if c.state.QueueIndex == fromIndex {
		c.state.QueueIndex = toIndex
	} else if fromIndex < c.state.QueueIndex && toIndex >= c.state.QueueIndex {
		c.state.QueueIndex--
	} else if fromIndex > c.state.QueueIndex && toIndex <= c.state.QueueIndex {
		c.state.QueueIndex++
	}

	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.rebuildShuffleOrderLocked()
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
// If the engine has not started the current source (e.g. after RestoreQueue or Stop),
// it starts decoding from PositionMs instead of calling Resume() on an unstarted engine.
func (c *Controller) TogglePlayPause() State {
	c.mu.Lock()
	var becamePlaying *bool
	var trackCopy *catalog.Track
	var posMs int64
	if c.state.CurrentTrack != nil {
		if c.state.Status == StatusPlaying {
			c.state.Status = StatusPaused
			c.state.Buffering = false
			v := false
			becamePlaying = &v
		} else {
			c.state.Status = StatusPlaying
			c.state.LastError = ""
			v := true
			becamePlaying = &v
			t := *c.state.CurrentTrack
			trackCopy = &t
			posMs = c.state.PositionMs
		}
	}
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	c.mu.Unlock()

	if engine != nil && becamePlaying != nil {
		if *becamePlaying {
			if engine.IsStarted() {
				if err := engine.Resume(); err != nil && trackCopy != nil {
					c.startEngineAsync(engine, resolver, *trackCopy, time.Duration(posMs)*time.Millisecond, true, false)
				}
			} else if trackCopy != nil {
				c.startEngineAsync(engine, resolver, *trackCopy, time.Duration(posMs)*time.Millisecond, false, false)
			}
		} else {
			_ = engine.Pause()
		}
	}
	c.notify(snap)
	return snap
}

// Next advances to the next track in the queue respecting repeat, shuffle, and Smart Queue autoplay.
func (c *Controller) Next() State {
	c.mu.Lock()
	if len(c.state.Queue) == 0 {
		snap := c.snapshotLocked()
		c.mu.Unlock()
		return snap
	}

	var skippedTrack *catalog.Track
	skippedPos := c.state.PositionMs
	skippedDur := c.state.DurationMs
	if c.state.CurrentTrack != nil && c.state.Status == StatusPlaying {
		t := *c.state.CurrentTrack
		skippedTrack = &t
	}
	fb := c.feedbackRecorder

	nextIdx := c.nextIndexLocked(true)
	if nextIdx == -1 {
		autoplayOn := c.state.AutoplayEnabled
		fillSync := c.autoplayFillSync
		cur := c.state.CurrentTrack
		curGen := c.queueGen.Load()
		qCopy := append([]catalog.Track(nil), c.state.Queue...)
		qIdx := c.state.QueueIndex
		posMs := c.state.PositionMs

		if autoplayOn && fillSync != nil && cur != nil {
			seed := *cur
			c.mu.Unlock()

			fillCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			recs, metas := fillSync(fillCtx, seed, qCopy, qIdx, posMs, curGen)
			cancel()
			if len(recs) > 0 {
				_, _ = c.AppendSmartQueue(recs, metas, curGen)
			}

			c.mu.Lock()
			nextIdx = c.nextIndexLocked(true)
		}
	}

	if nextIdx == -1 {
		c.state.Status = StatusStopped
		c.state.PositionMs = 0
		c.invalidatePreloadLocked()
		snap := c.snapshotLocked()
		engine := c.engine
		c.mu.Unlock()
		if engine != nil {
			_ = engine.Stop()
		}
		if skippedTrack != nil && fb != nil {
			go fb(context.Background(), *skippedTrack, "skip", skippedPos, skippedDur)
		}
		c.notify(snap)
		return snap
	}

	c.setCurrentIndexLocked(nextIdx)
	c.syncShufflePosLocked(nextIdx)
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.streamRetries.Store(0)
	c.state.Status = StatusPlaying
	c.state.LastError = ""
	c.state.FlowStatus = ""
	track := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	rec := c.historyRecorder
	c.mu.Unlock()

	if engine != nil {
		_ = engine.Stop()
	}
	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if skippedTrack != nil && fb != nil {
		go fb(context.Background(), *skippedTrack, "skip", skippedPos, skippedDur)
	}
	if rec != nil {
		go rec(context.Background(), track)
	}
	if fb != nil {
		go fb(context.Background(), track, "play", 0, track.DurationMs)
	}
	c.startEngineAsync(engine, resolver, track, 0, false, false)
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
		c.queueGen.Add(1)
		c.invalidatePreloadLocked()
		track := *c.state.CurrentTrack
		startPaused := c.state.Status != StatusPlaying
		snap := c.snapshotLocked()
		engine := c.engine
		resolver := c.resolver
		c.mu.Unlock()
		c.startEngineAsync(engine, resolver, track, 0, false, startPaused)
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
	c.syncShufflePosLocked(prevIdx)
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.streamRetries.Store(0)
	c.state.Status = StatusPlaying
	c.state.LastError = ""
	c.state.FlowStatus = ""
	track := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	saver := c.queueSaver
	rec := c.historyRecorder
	c.mu.Unlock()

	if engine != nil {
		_ = engine.Stop()
	}
	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if rec != nil {
		go rec(context.Background(), track)
	}
	c.startEngineAsync(engine, resolver, track, 0, false, false)
	c.notify(snap)
	return snap
}

// SeekTo updates the current playback position clamped to [0, DurationMs].
// Preserves the current playing/paused state.
func (c *Controller) SeekTo(positionMs int64) State {
	c.mu.Lock()
	var trackCopy *catalog.Track
	startPaused := c.state.Status != StatusPlaying
	if c.state.CurrentTrack != nil {
		if positionMs < 0 {
			positionMs = 0
		}
		if c.state.DurationMs > 0 && positionMs > c.state.DurationMs {
			positionMs = c.state.DurationMs
		}
		c.state.PositionMs = positionMs
		c.queueGen.Add(1)
		c.invalidatePreloadLocked()
		t := *c.state.CurrentTrack
		trackCopy = &t
	}
	snap := c.snapshotLocked()
	engine := c.engine
	resolver := c.resolver
	c.mu.Unlock()

	if trackCopy != nil {
		c.startEngineAsync(engine, resolver, *trackCopy, time.Duration(positionMs)*time.Millisecond, false, startPaused)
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

// ToggleShuffle toggles deterministic shuffle mode.
func (c *Controller) ToggleShuffle() State {
	c.mu.Lock()
	c.state.Shuffle = !c.state.Shuffle
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.rebuildShuffleOrderLocked()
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
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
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
	c.syncQueueMetaLocked("manual")
	c.state.Queue = append(c.state.Queue, track)
	c.state.QueueMeta = append(c.state.QueueMeta, QueueItemMeta{Source: "manual"})
	if c.state.CurrentTrack == nil {
		c.setCurrentIndexLocked(0)
	}
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.rebuildShuffleOrderLocked()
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
	c.syncQueueMetaLocked("manual")
	removedCurrent := false
	if index >= 0 && index < len(c.state.Queue) {
		c.state.Queue = append(c.state.Queue[:index], c.state.Queue[index+1:]...)
		c.state.QueueMeta = append(c.state.QueueMeta[:index], c.state.QueueMeta[index+1:]...)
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
		c.queueGen.Add(1)
		c.invalidatePreloadLocked()
		c.rebuildShuffleOrderLocked()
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
		if engine != nil {
			_ = engine.Stop()
		}
		if snap.CurrentTrack != nil && snap.Status == StatusPlaying {
			c.startEngineAsync(engine, resolver, *snap.CurrentTrack, 0, false, false)
		}
	}
	c.notify(snap)
	return snap
}

// ClearQueue empties the queue and resets playback to stopped.
func (c *Controller) ClearQueue() State {
	c.mu.Lock()
	c.state.Queue = []catalog.Track{}
	c.state.QueueMeta = []QueueItemMeta{}
	c.state.QueueIndex = -1
	c.state.CurrentTrack = nil
	c.state.Status = StatusStopped
	c.state.PositionMs = 0
	c.state.DurationMs = 0
	c.state.LastError = ""
	c.state.FlowStatus = ""
	c.queueGen.Add(1)
	c.invalidatePreloadLocked()
	c.shuffleOrder = nil
	c.shufflePos = 0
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
	// Read FlowSettings outside c.mu so SQLite I/O never blocks controller mutations.
	c.mu.RLock()
	fsFn := c.flowSettings
	c.mu.RUnlock()

	fs := transition.DefaultFlowSettings()
	if fsFn != nil {
		fs = fsFn()
	}

	c.mu.Lock()
	if c.engine == nil || c.state.Status != StatusPlaying || c.state.CurrentTrack == nil {
		c.mu.Unlock()
		return
	}

	prevPos := c.state.PositionMs
	prevBuffering := c.state.Buffering
	posMs := prevPos
	if c.engine.IsStarted() {
		posMs = c.engine.Position().Milliseconds()
		if c.state.DurationMs > 0 && posMs > c.state.DurationMs {
			posMs = c.state.DurationMs
		}
		c.state.PositionMs = posMs
		c.state.Buffering = c.engine.IsBuffering()
	} else {
		c.state.Buffering = true
	}
	posChanged := posMs != prevPos
	bufferingChanged := c.state.Buffering != prevBuffering

	// Do not preload or auto-transition to another track when RepeatOne is active.
	var preloadTrack *catalog.Track
	var preloadGen uint64
	var triggerTransition bool
	var smartTrigger AutoplayTriggerFunc
	var smartGen uint64
	var smartQueueCopy []catalog.Track
	var smartQueueIdx int

	if c.state.Repeat != RepeatOne {
		nextIdx := c.nextIndexLocked(false)
		curGen := c.queueGen.Load()

		if nextIdx == -1 && c.state.AutoplayEnabled && c.autoplayTrigger != nil {
			smartTrigger = c.autoplayTrigger
			smartGen = curGen
			smartQueueCopy = append([]catalog.Track(nil), c.state.Queue...)
			smartQueueIdx = c.state.QueueIndex
		}

		preloadLeadMs := int64(25000)
		if c.state.DurationMs > 12000 && c.state.DurationMs/3 < preloadLeadMs {
			preloadLeadMs = c.state.DurationMs / 3
		}
		if nextIdx >= 0 && c.state.DurationMs > 12000 && posMs >= c.state.DurationMs-preloadLeadMs {
			cand := c.state.Queue[nextIdx]
			if cand.ID != c.preloadedID || c.preloadedGen != curGen {
				c.preloadedID = cand.ID
				c.preloadedGen = curGen
				c.preloadOffset = 0
				preloadTrack = &cand
				preloadGen = curGen
			}
		}

		// Only Flow and Crossfade overlap before EOF; Gapless switches sample-accurately at handleEOF().
		if nextIdx >= 0 && c.state.Transition != TransitionOff && c.state.Transition != TransitionGapless && c.state.DurationMs > 8000 {
			if c.state.Transition == TransitionFlow && !fs.Enabled {
				// Flow explicitly disabled in settings: skip auto-crossfade.
			} else {
				windowMs := int64(4000)
				if fs.TransitionDurationMs > 0 {
					windowMs = int64(fs.TransitionDurationMs)
				}
				if posMs >= c.state.DurationMs-windowMs &&
					c.preloadedID == c.state.Queue[nextIdx].ID &&
					c.preloadedGen == curGen &&
					c.engine.StandbyReady() &&
					!c.transitioning.Swap(true) {
					triggerTransition = true
				}
			}
		}
	}

	engine := c.engine
	resolver := c.resolver
	analyzer := c.analysisProvider
	curTrack := *c.state.CurrentTrack
	snap := c.snapshotLocked()
	c.mu.Unlock()

	if posChanged || bufferingChanged {
		c.notify(snap)
	}

	if smartTrigger != nil {
		smartTrigger(curTrack, smartQueueCopy, smartQueueIdx, posMs, smartGen)
	}

	if preloadTrack != nil && resolver != nil {
		go func(tr catalog.Track, outTr catalog.Track, gen uint64) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if c.queueGen.Load() != gen {
				return
			}
			var offsetMs int64
			tempoRatio := 1.0
			if analyzer != nil && fs.Enabled {
				inA := analyzer(ctx, tr)
				outA := analyzer(ctx, outTr)
				plan := transition.NewPlanner().Plan(outA, inA, fs)
				offsetMs = plan.IncomingOffsetMs
				if plan.TempoRatio >= 0.94 && plan.TempoRatio <= 1.06 {
					tempoRatio = plan.TempoRatio
				}
			}
			if stream, err := resolver(ctx, tr, false); err == nil && stream.URL != "" {
				if c.queueGen.Load() == gen {
					cacheKey := ""
					if tr.ID != "" && tr.SourceType != "local" {
						cacheKey = tr.ID
					}
					engine.PreloadStandbyFull(
						stream.URL,
						stream.Headers,
						time.Duration(offsetMs)*time.Millisecond,
						tempoRatio,
						stream.FallbackOpener,
						nil,
						cacheKey,
					)
				}
			}
		}(*preloadTrack, curTrack, preloadGen)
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
	nextIdx := c.nextIndexLocked(false)
	curGen := c.queueGen.Load()
	if engine == nil || nextIdx < 0 || nextIdx >= len(c.state.Queue) || c.state.Repeat == RepeatOne {
		c.mu.RUnlock()
		return
	}
	nextTrack := c.state.Queue[nextIdx]
	if c.preloadedID != nextTrack.ID || c.preloadedGen != curGen {
		c.mu.RUnlock()
		return
	}
	mode := c.state.Transition
	fsFn := c.flowSettings
	analyzer := c.analysisProvider
	c.mu.RUnlock()

	fs := transition.DefaultFlowSettings()
	if fsFn != nil {
		fs = fsFn()
	}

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
			aCtx, aCancel := context.WithTimeout(context.Background(), 5*time.Second)
			outA := analyzer(aCtx, *curTrack)
			inA := analyzer(aCtx, nextTrack)
			aCancel()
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

	fadeCtx, fadeCancel := context.WithTimeout(context.Background(), time.Duration(plan.DurationMs+5000)*time.Millisecond)
	defer fadeCancel()
	if err := engine.TransitionToStandby(fadeCtx, plan); err != nil {
		return
	}

	c.mu.Lock()
	if c.queueGen.Load() == curGen && nextIdx >= 0 && nextIdx < len(c.state.Queue) {
		c.setCurrentIndexLocked(nextIdx)
		c.syncShufflePosLocked(nextIdx)
		c.state.PositionMs = engine.Position().Milliseconds()
		c.state.Status = StatusPlaying
		c.state.FlowStatus = plan.Reason
		c.invalidatePreloadLocked()
		c.streamRetries.Store(0)
	}
	snap := c.snapshotLocked()
	saver := c.queueSaver
	rec := c.historyRecorder
	c.mu.Unlock()

	if saver != nil {
		saver(snap.Queue, snap.QueueIndex)
	}
	if rec != nil && snap.CurrentTrack != nil {
		go rec(context.Background(), *snap.CurrentTrack)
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
	fb := c.feedbackRecorder
	nextIdx := c.nextIndexLocked(false)
	curGen := c.queueGen.Load()
	canStandbySwitch := rep != RepeatOne &&
		engine != nil &&
		nextIdx >= 0 &&
		nextIdx < len(c.state.Queue) &&
		c.preloadedID == c.state.Queue[nextIdx].ID &&
		c.preloadedGen == curGen &&
		engine.StandbyReady()
	c.mu.RUnlock()

	if cur != nil && fb != nil {
		go fb(context.Background(), *cur, "complete", cur.DurationMs, cur.DurationMs)
	}
	if rep == RepeatOne && cur != nil {
		c.startEngineAsync(engine, resolver, *cur, 0, false, false)
		return
	}
	if canStandbySwitch && !c.transitioning.Swap(true) {
		defer c.transitioning.Store(false)
		plan := transition.TransitionPlan{
			Strategy:     transition.StrategyGapless,
			DurationMs:   0,
			OutgoingGain: 1.0,
			IncomingGain: 1.0,
			Reason:       "Gapless transition",
		}
		if err := engine.TransitionToStandby(context.Background(), plan); err == nil {
			c.mu.Lock()
			if c.queueGen.Load() == curGen && nextIdx >= 0 && nextIdx < len(c.state.Queue) {
				c.setCurrentIndexLocked(nextIdx)
				c.syncShufflePosLocked(nextIdx)
				c.state.PositionMs = engine.Position().Milliseconds()
				c.state.Status = StatusPlaying
				c.state.FlowStatus = plan.Reason
				c.invalidatePreloadLocked()
				c.streamRetries.Store(0)
			}
			snap := c.snapshotLocked()
			saver := c.queueSaver
			rec := c.historyRecorder
			c.mu.Unlock()
			if saver != nil {
				saver(snap.Queue, snap.QueueIndex)
			}
			if rec != nil && snap.CurrentTrack != nil {
				go rec(context.Background(), *snap.CurrentTrack)
			}
			c.notify(snap)
			return
		}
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

	// Bounded recovery: attempt at most 1 forced stream refresh per track play.
	if cur != nil && cur.SourceType == "youtube" && resolver != nil {
		if c.streamRetries.Add(1) <= 1 {
			c.startEngineAsync(engine, resolver, *cur, time.Duration(snap.PositionMs)*time.Millisecond, true, false)
			return
		}
	}

	c.mu.Lock()
	c.state.Status = StatusStopped
	stopSnap := c.snapshotLocked()
	c.mu.Unlock()
	if engine != nil {
		_ = engine.Stop()
	}
	c.notify(stopSnap)
}

func (c *Controller) startEngineAsync(
	engine *Engine,
	resolver StreamResolver,
	track catalog.Track,
	startAt time.Duration,
	forceRefresh bool,
	startPaused bool,
) {
	if engine == nil || resolver == nil {
		return
	}
	seq := c.playSeq.Add(1)
	if tracker := engine.TelemetryTracker(); tracker != nil {
		tracker.MarkPlayRequested(0)
	}
	if !startPaused {
		c.mu.Lock()
		if c.playSeq.Load() == seq && !c.state.Buffering {
			c.state.Buffering = true
			snap := c.snapshotLocked()
			c.mu.Unlock()
			c.notify(snap)
		} else {
			c.mu.Unlock()
		}
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resolveStart := time.Now()
		fmt.Fprintf(os.Stderr, "[overtune:playback] seq=%d resolve_start track=%s title=%q\n", seq, track.ID, track.Title)
		stream, err := resolver(ctx, track, forceRefresh)
		if tracker := engine.TelemetryTracker(); tracker != nil && err == nil && stream.URL != "" {
			tracker.RecordStreamResolution(time.Since(resolveStart), stream.MimeType, stream.BitrateBps, false)
		}
		if c.playSeq.Load() != seq {
			fmt.Fprintf(os.Stderr, "[overtune:playback] seq=%d stale_after_resolve track=%s current_seq=%d\n", seq, track.ID, c.playSeq.Load())
			return
		}
		if err != nil || stream.URL == "" {
			fmt.Fprintf(os.Stderr, "[overtune:playback] seq=%d resolve_failed track=%s err=%v\n", seq, track.ID, err)
			c.mu.Lock()
			if c.playSeq.Load() == seq {
				if err != nil {
					c.state.LastError = err.Error()
				}
				c.state.Buffering = false
				c.state.Status = StatusStopped
				snap := c.snapshotLocked()
				c.mu.Unlock()
				c.notify(snap)
			} else {
				c.mu.Unlock()
			}
			return
		}
		if stream.DurationMs > 0 {
			c.mu.Lock()
			if c.playSeq.Load() == seq && (c.state.DurationMs == 0 || stream.DurationMs > c.state.DurationMs) {
				c.state.DurationMs = stream.DurationMs
				if c.state.CurrentTrack != nil {
					c.state.CurrentTrack.DurationMs = stream.DurationMs
				}
				if c.state.QueueIndex >= 0 && c.state.QueueIndex < len(c.state.Queue) {
					c.state.Queue[c.state.QueueIndex].DurationMs = stream.DurationMs
				}
				snap := c.snapshotLocked()
				c.mu.Unlock()
				c.notify(snap)
			} else {
				c.mu.Unlock()
			}
		}
		cacheKey := ""
		var refresher audio.SourceRefresher
		if track.ID != "" && track.SourceType != "local" {
			cacheKey = track.ID + "|" + stream.MimeType
			refresher = func(rCtx context.Context) (string, map[string]string, error) {
				st, rErr := resolver(rCtx, track, true)
				if rErr != nil {
					return "", nil, rErr
				}
				return st.URL, st.Headers, nil
			}
		}
		if err := engine.PlaySourceWithCacheKey(
			ctx,
			stream.URL,
			stream.Headers,
			cacheKey,
			refresher,
			stream.FallbackOpener,
			startAt,
			startPaused,
			seq,
			func() uint64 { return c.playSeq.Load() },
		); err != nil && !errors.Is(err, ErrStaleSequence) {
			c.mu.Lock()
			c.state.LastError = err.Error()
			c.state.Buffering = false
			c.state.Status = StatusStopped
			snap := c.snapshotLocked()
			c.mu.Unlock()
			c.notify(snap)
		} else if err == nil {
			c.mu.Lock()
			if c.playSeq.Load() == seq {
				c.state.Buffering = engine.IsBuffering()
				snap := c.snapshotLocked()
				c.mu.Unlock()
				c.notify(snap)
			} else {
				c.mu.Unlock()
			}
		}
	}()
}

func (c *Controller) nextIndexLocked(advance bool) int {
	n := len(c.state.Queue)
	if n == 0 {
		return -1
	}
	if c.state.Shuffle {
		if len(c.shuffleOrder) != n {
			c.rebuildShuffleOrderLocked()
		}
		nextPos := c.shufflePos + 1
		if nextPos >= n {
			if c.state.Repeat == RepeatAll {
				nextPos = 0
			} else {
				return -1
			}
		}
		if advance {
			c.shufflePos = nextPos
		}
		return c.shuffleOrder[nextPos]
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

func (c *Controller) rebuildShuffleOrderLocked() {
	n := len(c.state.Queue)
	if n == 0 {
		c.shuffleOrder = nil
		c.shufflePos = 0
		return
	}
	order := make([]int, 0, n)
	if c.state.QueueIndex >= 0 && c.state.QueueIndex < n {
		order = append(order, c.state.QueueIndex)
	}
	rest := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if i != c.state.QueueIndex {
			rest = append(rest, i)
		}
	}
	rand.Shuffle(len(rest), func(i, j int) {
		rest[i], rest[j] = rest[j], rest[i]
	})
	c.shuffleOrder = append(order, rest...)
	c.shufflePos = 0
}

func (c *Controller) syncShufflePosLocked(queueIdx int) {
	for i, idx := range c.shuffleOrder {
		if idx == queueIdx {
			c.shufflePos = i
			return
		}
	}
}

func (c *Controller) invalidatePreloadLocked() {
	if c.preloadedID != "" && c.engine != nil {
		eng := c.engine
		go eng.CancelStandby()
	}
	c.preloadedID = ""
	c.preloadedGen = 0
	c.preloadOffset = 0
}

func (c *Controller) setCurrentIndexLocked(idx int) {
	c.state.QueueIndex = idx
	t := c.state.Queue[idx]
	c.state.CurrentTrack = &t
	c.state.PositionMs = 0
	c.state.DurationMs = t.DurationMs
}

func (c *Controller) syncQueueMetaLocked(defaultSource string) {
	if len(c.state.QueueMeta) == len(c.state.Queue) {
		return
	}
	next := make([]QueueItemMeta, len(c.state.Queue))
	copy(next, c.state.QueueMeta)
	for i := len(c.state.QueueMeta); i < len(next); i++ {
		next[i] = QueueItemMeta{Source: defaultSource}
	}
	c.state.QueueMeta = next
}

func (c *Controller) snapshotLocked() State {
	snap := c.state
	if len(c.state.Queue) == 0 {
		snap.Queue = []catalog.Track{}
	} else {
		snap.Queue = make([]catalog.Track, len(c.state.Queue))
		copy(snap.Queue, c.state.Queue)
	}
	if len(c.state.QueueMeta) == 0 {
		snap.QueueMeta = []QueueItemMeta{}
	} else {
		snap.QueueMeta = make([]QueueItemMeta, len(c.state.QueueMeta))
		copy(snap.QueueMeta, c.state.QueueMeta)
	}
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
