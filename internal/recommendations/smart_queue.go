package recommendations

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"overtune/internal/catalog"
)

// SmartQueueCallbacks connects the SmartQueue state machine to playback.Controller.
type SmartQueueCallbacks struct {
	OnStateChange func(state AutoplayState)
	OnFillQueue   func(recs []ScoredRecommendation, expectedGen uint64) bool
}

// SmartQueue manages the Autoplay state machine, single-flight job cancellation,
// and asynchronous queue replenishment.
type SmartQueue struct {
	mu        sync.Mutex
	engine    *Engine
	cfg       Config
	state     AutoplayState
	enabled   bool
	callbacks SmartQueueCallbacks

	activeCancel context.CancelFunc
	activeGen    uint64
	sessionID    string
	jobSeq       atomic.Uint64
}

// NewSmartQueue creates a SmartQueue manager.
func NewSmartQueue(engine *Engine, cfg Config, sessionID string, callbacks SmartQueueCallbacks) *SmartQueue {
	initial := StateIdle
	if !cfg.Enabled {
		initial = StateDisabled
	}
	return &SmartQueue{
		engine:    engine,
		cfg:       cfg,
		state:     initial,
		enabled:   cfg.Enabled,
		callbacks: callbacks,
		sessionID: sessionID,
	}
}

// State returns the current AutoplayState.
func (sq *SmartQueue) State() AutoplayState {
	sq.mu.Lock()
	defer sq.mu.Unlock()
	return sq.state
}

// Enabled returns whether Smart Queue autoplay is enabled.
func (sq *SmartQueue) Enabled() bool {
	sq.mu.Lock()
	defer sq.mu.Unlock()
	return sq.enabled
}

// SetEnabled enables or disables Smart Queue and cancels any active job when disabled.
func (sq *SmartQueue) SetEnabled(enabled bool) {
	sq.mu.Lock()
	sq.enabled = enabled
	if !enabled {
		if sq.activeCancel != nil {
			sq.activeCancel()
			sq.activeCancel = nil
		}
		sq.setStateLocked(StateDisabled)
	} else {
		sq.setStateLocked(StateIdle)
	}
	sq.mu.Unlock()
}

// CancelInFlight cancels any running recommendation job (e.g., on manual queue edit or shutdown).
func (sq *SmartQueue) CancelInFlight() {
	sq.mu.Lock()
	if sq.activeCancel != nil {
		sq.activeCancel()
		sq.activeCancel = nil
	}
	if sq.enabled && sq.state != StateIdle {
		sq.setStateLocked(StateIdle)
	}
	sq.mu.Unlock()
}

// TriggerAsync starts a non-blocking Smart Queue generation job for (current, gen)
// unless an identical generation is already running or Smart Queue is disabled.
func (sq *SmartQueue) TriggerAsync(
	current catalog.Track,
	queue []catalog.Track,
	queueIndex int,
	positionMs int64,
	gen uint64,
) {
	sq.mu.Lock()
	if !sq.enabled || sq.engine == nil {
		sq.mu.Unlock()
		return
	}
	if sq.activeCancel != nil && sq.activeGen == gen {
		sq.mu.Unlock()
		return
	}
	if sq.activeCancel != nil {
		sq.activeCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	sq.activeCancel = cancel
	sq.activeGen = gen
	seq := sq.jobSeq.Add(1)
	sq.mu.Unlock()

	go func() {
		defer cancel()
		_ = sq.run(ctx, seq, current, queue, queueIndex, positionMs, gen)
	}()
}

// FillSync runs Smart Queue synchronously (bounded by DiscoveryTimeout) when the user
// reaches the end of the queue before background pre-fill completed.
func (sq *SmartQueue) FillSync(
	ctx context.Context,
	current catalog.Track,
	queue []catalog.Track,
	queueIndex int,
	positionMs int64,
	gen uint64,
) []ScoredRecommendation {
	sq.mu.Lock()
	if !sq.enabled || sq.engine == nil {
		sq.mu.Unlock()
		return nil
	}
	if sq.activeCancel != nil {
		sq.activeCancel()
	}
	runCtx, cancel := context.WithCancel(ctx)
	sq.activeCancel = cancel
	sq.activeGen = gen
	seq := sq.jobSeq.Add(1)
	sq.mu.Unlock()
	defer cancel()

	return sq.run(runCtx, seq, current, queue, queueIndex, positionMs, gen)
}

func (sq *SmartQueue) run(
	ctx context.Context,
	seq uint64,
	current catalog.Track,
	queue []catalog.Track,
	queueIndex int,
	positionMs int64,
	gen uint64,
) []ScoredRecommendation {
	defer func() {
		sq.mu.Lock()
		if sq.jobSeq.Load() == seq {
			sq.activeCancel = nil
			if sq.enabled {
				sq.setStateLocked(StateIdle)
			} else {
				sq.setStateLocked(StateDisabled)
			}
		}
		sq.mu.Unlock()
	}()

	if ctx.Err() != nil {
		return nil
	}

	sq.transition(seq, StateCollectingContext)
	recCtx := sq.engine.BuildContext(ctx, &current, queue, queueIndex, positionMs, sq.sessionID)
	if ctx.Err() != nil {
		return nil
	}

	sq.transition(seq, StateGeneratingCandidates)
	recs := sq.engine.Recommend(ctx, recCtx)
	if ctx.Err() != nil {
		return nil
	}

	if len(recs) == 0 {
		sq.transition(seq, StateRecoveringFromFailure)
		return nil
	}

	sq.transition(seq, StateRankingCandidates)
	sq.transition(seq, StateFillingQueue)

	if sq.callbacks.OnFillQueue != nil {
		applied := sq.callbacks.OnFillQueue(recs, gen)
		if !applied {
			return nil
		}
	}
	return recs
}

func (sq *SmartQueue) transition(seq uint64, next AutoplayState) {
	sq.mu.Lock()
	defer sq.mu.Unlock()
	if sq.jobSeq.Load() != seq || !sq.enabled {
		return
	}
	sq.setStateLocked(next)
}

func (sq *SmartQueue) setStateLocked(next AutoplayState) {
	if sq.state == next {
		return
	}
	sq.state = next
	if sq.callbacks.OnStateChange != nil {
		sq.callbacks.OnStateChange(next)
	}
}

// FormatReason returns a concise user-facing reason string for a recommendation.
func FormatReason(rec ScoredRecommendation) string {
	if rec.Reason != "" {
		return rec.Reason
	}
	return fmt.Sprintf("Recommended (%s)", rec.Source)
}
