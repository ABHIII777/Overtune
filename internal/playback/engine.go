package playback

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"overtune/internal/audio"
	"overtune/internal/transition"
)

var (
	ErrStandbyNotReady = errors.New("standby deck not ready")
	ErrStaleSequence   = errors.New("stale play sequence")
)

// Engine coordinates decoding, bounded PCM buffering, dual-deck mixing,
// Flow transitions, and native audio output.
type Engine struct {
	mu       sync.Mutex
	decoder    audio.Decoder
	mixer      *audio.Mixer
	meter      *audio.LevelMeter
	telemetry  *audio.TelemetryTracker
	audioCache *audio.EncodedAudioCache
	executor   *transition.Executor
	output     audio.OutputDevice
	native     nativeAudioBackend
	format     audio.PCMFormat

	bufs          [2]*audio.RingBuffer
	cancels       [2]context.CancelFunc
	doneChs       [2]chan struct{}
	activeDeck    atomic.Int32
	standbyActive atomic.Bool

	started           bool
	paused            bool
	posSamples        atomic.Int64
	standbyPosSamples atomic.Int64
	eofSignaled       atomic.Bool

	eofCh     chan struct{}
	closeOnce sync.Once
	closeCh   chan struct{}

	onEOFPtr atomic.Pointer[func()]
	onErrPtr atomic.Pointer[func(error)]
}

// NewEngine creates a dual-deck audio Engine with the given decoder and output device.
func NewEngine(decoder audio.Decoder, output audio.OutputDevice) *Engine {
	fmt := audio.DefaultFormat()
	// 12 seconds per deck (~4.6 MB each).
	bufA := audio.NewRingBuffer(fmt.SamplesForDuration(12 * time.Second))
	bufB := audio.NewRingBuffer(fmt.SamplesForDuration(12 * time.Second))

	mixer := audio.NewMixer(16384)
	mixer.AttachDeck(audio.DeckA, bufA, 1.0, true)
	mixer.AttachDeck(audio.DeckB, bufB, 0.0, false)

	eng := &Engine{
		decoder:    decoder,
		mixer:      mixer,
		meter:      audio.NewLevelMeter(),
		telemetry:  audio.NewTelemetryTracker(),
		audioCache: audio.NewEncodedAudioCache(64 * 1024 * 1024),
		executor: transition.NewExecutor(
			mixer,
		),
		output:  output,
		native:  newNativeAudioBackend(),
		format:  fmt,
		bufs:    [2]*audio.RingBuffer{bufA, bufB},
		eofCh:   make(chan struct{}, 1),
		closeCh: make(chan struct{}),
	}
	eng.activeDeck.Store(int32(audio.DeckA))
	go eng.eofLoop()
	return eng
}

func (e *Engine) eofLoop() {
	for {
		select {
		case <-e.closeCh:
			return
		case <-e.eofCh:
			if ptr := e.onEOFPtr.Load(); ptr != nil && *ptr != nil {
				(*ptr)()
			}
		}
	}
}

// SetCallbacks registers asynchronous EOF and decode error handlers.
func (e *Engine) SetCallbacks(onEOF func(), onErr func(error)) {
	if onEOF != nil {
		e.onEOFPtr.Store(&onEOF)
	} else {
		e.onEOFPtr.Store(nil)
	}
	if onErr != nil {
		e.onErrPtr.Store(&onErr)
	} else {
		e.onErrPtr.Store(nil)
	}
	if e.native != nil {
		e.native.SetCallbacks(onEOF, onErr)
	}
}

// IsStarted returns true if the audio output has been started for a source.
func (e *Engine) IsStarted() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.started
}

// IsBuffering returns true when the engine is actively playing (not paused)
// and the active deck's PCM ring buffer is currently empty awaiting decoded audio.
func (e *Engine) IsBuffering() bool {
	e.mu.Lock()
	started := e.started
	paused := e.paused
	e.mu.Unlock()
	if !started || paused {
		return false
	}
	if e.native != nil {
		return e.native.IsBuffering()
	}
	active := audio.DeckID(e.activeDeck.Load())
	return e.bufs[active].Available() == 0 && !e.bufs[active].IsEOF()
}

// PlaySource starts decoding source on the active deck from startAt and begins audio output.
func (e *Engine) PlaySource(ctx context.Context, source string, startAt time.Duration) error {
	return e.PlaySourceWithOptions(ctx, source, nil, startAt, false, 0, nil)
}

// PlaySourceWithHeaders starts decoding source with optional HTTP headers on the active deck.
func (e *Engine) PlaySourceWithHeaders(
	ctx context.Context,
	source string,
	headers map[string]string,
	startAt time.Duration,
) error {
	return e.PlaySourceWithOptions(ctx, source, headers, startAt, false, 0, nil)
}

// PlaySourceWithOptions starts decoding source with pause control and sequence verification.
func (e *Engine) PlaySourceWithOptions(
	_ context.Context,
	source string,
	headers map[string]string,
	startAt time.Duration,
	startPaused bool,
	expectedSeq uint64,
	seqFn func() uint64,
) error {
	e.mu.Lock()
	if seqFn != nil && seqFn() != expectedSeq {
		e.mu.Unlock()
		return ErrStaleSequence
	}

	if e.native != nil {
		e.started = true
		e.paused = startPaused
		e.mu.Unlock()
		return e.native.Play(source, headers, startAt, startPaused)
	}

	e.cancelAndWaitAllLocked()
	for i := range e.bufs {
		e.bufs[i].Reset()
	}

	active := audio.DeckID(e.activeDeck.Load())
	standby := standbyDeck(active)
	e.mixer.SetDeckGain(active, 1.0)
	e.mixer.SetDeckActive(active, true)
	e.mixer.SetDeckGain(standby, 0.0)
	e.mixer.SetDeckActive(standby, false)
	e.standbyActive.Store(false)

	e.eofSignaled.Store(false)
	e.posSamples.Store(int64(e.format.SamplesForDuration(startAt)))
	e.paused = startPaused

	decodeCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.cancels[active] = cancel
	e.doneChs[active] = done

	if !e.started {
		if err := e.output.Start(e.renderAudio); err != nil {
			cancel()
			e.cancels[active] = nil
			e.mu.Unlock()
			return err
		}
		e.started = true
		if startPaused {
			_ = e.output.Pause()
		}
	} else {
		if startPaused {
			_ = e.output.Pause()
		} else {
			_ = e.output.Resume()
		}
	}

	buf := e.bufs[active]
	e.mu.Unlock()

	go func() {
		defer close(done)
		err := e.decoder.DecodeWithOptions(decodeCtx, source, audio.DecodeOptions{
			StartAt:   startAt,
			Headers:   headers,
			Telemetry: e.telemetry,
			Cache:     e.audioCache,
		}, buf)
		if err != nil && decodeCtx.Err() == nil {
			if ptr := e.onErrPtr.Load(); ptr != nil && *ptr != nil {
				(*ptr)(err)
			}
		}
	}()

	return nil
}

// PlaySourceWithCacheKey starts decoding source with an optional logical cache key,
// pause control, and sequence verification.
func (e *Engine) PlaySourceWithCacheKey(
	ctx context.Context,
	source string,
	headers map[string]string,
	cacheKey string,
	refresher audio.SourceRefresher,
	streamOpener func(ctx context.Context) (io.ReadCloser, error),
	startAt time.Duration,
	startPaused bool,
	expectedSeq uint64,
	seqFn func() uint64,
) error {
	e.mu.Lock()
	if seqFn != nil && seqFn() != expectedSeq {
		e.mu.Unlock()
		return ErrStaleSequence
	}

	if e.native != nil {
		e.started = true
		e.paused = startPaused
		e.mu.Unlock()
		return e.native.Play(source, headers, startAt, startPaused)
	}

	e.cancelAndWaitAllLocked()
	for i := range e.bufs {
		e.bufs[i].Reset()
	}

	active := audio.DeckID(e.activeDeck.Load())
	standby := standbyDeck(active)
	e.mixer.SetDeckGain(active, 1.0)
	e.mixer.SetDeckActive(active, true)
	e.mixer.SetDeckGain(standby, 0.0)
	e.mixer.SetDeckActive(standby, false)
	e.standbyActive.Store(false)

	e.eofSignaled.Store(false)
	e.posSamples.Store(int64(e.format.SamplesForDuration(startAt)))
	e.paused = startPaused

	decodeCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.cancels[active] = cancel
	e.doneChs[active] = done

	if !e.started {
		if err := e.output.Start(e.renderAudio); err != nil {
			cancel()
			e.cancels[active] = nil
			e.mu.Unlock()
			return err
		}
		e.started = true
		if startPaused {
			_ = e.output.Pause()
		}
	} else {
		if startPaused {
			_ = e.output.Pause()
		} else {
			_ = e.output.Resume()
		}
	}

	buf := e.bufs[active]
	e.mu.Unlock()

	go func() {
		defer close(done)
		err := e.decoder.DecodeWithOptions(decodeCtx, source, audio.DecodeOptions{
			StartAt:      startAt,
			Headers:      headers,
			Refresher:    refresher,
			StreamOpener: streamOpener,
			Telemetry:    e.telemetry,
			Cache:        e.audioCache,
			CacheKey:     cacheKey,
		}, buf)
		if err != nil && decodeCtx.Err() == nil {
			if ptr := e.onErrPtr.Load(); ptr != nil && *ptr != nil {
				(*ptr)(err)
			}
		}
	}()

	return nil
}

// CancelStandby immediately cancels any in-flight standby preload and resets its buffer.
func (e *Engine) CancelStandby() {
	e.mu.Lock()
	defer e.mu.Unlock()
	standby := standbyDeck(audio.DeckID(e.activeDeck.Load()))
	e.cancelAndWaitDeckLocked(standby)
	e.bufs[standby].Reset()
	e.mixer.SetDeckActive(standby, false)
	e.mixer.SetDeckGain(standby, 0.0)
	e.standbyActive.Store(false)
	e.standbyPosSamples.Store(0)
}

// TelemetryTracker returns the engine's telemetry tracker.
func (e *Engine) TelemetryTracker() *audio.TelemetryTracker {
	return e.telemetry
}

// Telemetry returns a live snapshot of streaming, decoding, and buffer telemetry.
func (e *Engine) Telemetry() audio.StreamingTelemetry {
	active := audio.DeckID(e.activeDeck.Load())
	buf := e.bufs[active]
	return e.telemetry.Snapshot(buf.Available(), buf.Capacity(), buf.Underruns())
}

// PreloadStandby decodes the next track into the standby deck's buffer without interrupting playback.
func (e *Engine) PreloadStandby(source string, headers map[string]string, startAt time.Duration) {
	e.PreloadStandbyWithTempo(source, headers, startAt, 1.0)
}

// PreloadStandbyWithTempo decodes the next track into the standby deck with optional pitch-preserving tempo matching.
func (e *Engine) PreloadStandbyWithTempo(source string, headers map[string]string, startAt time.Duration, tempoRatio float64) {
	e.PreloadStandbyFull(source, headers, startAt, tempoRatio, nil, nil, "")
}

// PreloadStandbyFull decodes the next track into the standby deck with fallback opener,
// stream refresher, and cache key so standby preloading never fails silently on 403/expiry.
func (e *Engine) PreloadStandbyFull(
	source string,
	headers map[string]string,
	startAt time.Duration,
	tempoRatio float64,
	streamOpener func(context.Context) (io.ReadCloser, error),
	refresher audio.SourceRefresher,
	cacheKey string,
) {
	if e.native != nil {
		return
	}
	e.mu.Lock()
	standby := standbyDeck(audio.DeckID(e.activeDeck.Load()))
	e.cancelAndWaitDeckLocked(standby)
	e.bufs[standby].Reset()
	e.mixer.SetDeckActive(standby, false)
	e.mixer.SetDeckGain(standby, 0.0)
	e.standbyActive.Store(false)
	e.standbyPosSamples.Store(int64(e.format.SamplesForDuration(startAt)))

	decodeCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.cancels[standby] = cancel
	e.doneChs[standby] = done
	buf := e.bufs[standby]
	e.mu.Unlock()

	go func() {
		defer close(done)
		_ = e.decoder.DecodeWithOptions(decodeCtx, source, audio.DecodeOptions{
			StartAt:      startAt,
			Headers:      headers,
			TempoRatio:   tempoRatio,
			Refresher:    refresher,
			StreamOpener: streamOpener,
			Cache:        e.audioCache,
			CacheKey:     cacheKey,
		}, buf)
	}()
}

// TransitionToStandby executes a TransitionPlan from the active deck to the preloaded standby deck.
func (e *Engine) TransitionToStandby(ctx context.Context, plan transition.TransitionPlan) error {
	e.mu.Lock()
	outgoing := audio.DeckID(e.activeDeck.Load())
	incoming := standbyDeck(outgoing)
	if e.bufs[incoming].Available() == 0 {
		e.mu.Unlock()
		return ErrStandbyNotReady
	}
	e.standbyActive.Store(true)
	e.mu.Unlock()

	err := e.executor.ExecuteCrossfade(ctx, outgoing, incoming, plan)
	e.standbyActive.Store(false)
	if err != nil {
		return err
	}

	e.mu.Lock()
	e.cancelAndWaitDeckLocked(outgoing)
	e.bufs[outgoing].Reset()
	e.activeDeck.Store(int32(incoming))
	e.eofSignaled.Store(false)
	e.posSamples.Store(e.standbyPosSamples.Load())
	e.standbyPosSamples.Store(0)
	e.mu.Unlock()
	return nil
}

// StandbyReady returns true if the standby deck has buffered PCM ready for transition.
func (e *Engine) StandbyReady() bool {
	standby := standbyDeck(audio.DeckID(e.activeDeck.Load()))
	return e.bufs[standby].Available() > 0
}

// HandleSystemWake marks the audio output to recreate its hardware queue on next resume.
func (e *Engine) HandleSystemWake() {
	if m, ok := e.output.(interface{ MarkNeedsRecreate() }); ok {
		m.MarkNeedsRecreate()
	}
}

// Pause pauses hardware audio output.
func (e *Engine) Pause() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.started || e.paused {
		return nil
	}
	e.paused = true
	if e.native != nil {
		return e.native.Pause()
	}
	return e.output.Pause()
}

// Resume resumes hardware audio output.
func (e *Engine) Resume() error {
	e.mu.Lock()
	if !e.started || !e.paused {
		e.mu.Unlock()
		return nil
	}
	if e.native != nil {
		e.paused = false
		e.mu.Unlock()
		return e.native.Resume()
	}
	active := audio.DeckID(e.activeDeck.Load())
	done := e.doneChs[active]
	if done != nil {
		select {
		case <-done:
			if e.bufs[active].Available() == 0 {
				e.mu.Unlock()
				return errors.New("decoder stopped while paused")
			}
		default:
		}
	}
	e.paused = false
	e.mu.Unlock()
	return e.output.Resume()
}

// Stop halts decoding and audio output.
func (e *Engine) Stop() error {
	if e.native != nil {
		e.mu.Lock()
		e.paused = false
		e.started = false
		e.mu.Unlock()
		return e.native.Stop()
	}
	e.mu.Lock()
	e.cancelAndWaitAllLocked()
	for i := range e.bufs {
		e.bufs[i].Reset()
	}
	e.standbyActive.Store(false)
	e.posSamples.Store(0)
	e.standbyPosSamples.Store(0)
	e.paused = false
	started := e.started
	e.started = false
	e.mu.Unlock()

	if started {
		return e.output.Stop()
	}
	return nil
}

// SetVolume updates master output volume [0.0, 1.0].
func (e *Engine) SetVolume(v float64) {
	if e.native != nil {
		e.native.SetVolume(v)
		return
	}
	e.mixer.SetMasterVolume(float32(v))
}

// SetMuted updates master mute state.
func (e *Engine) SetMuted(muted bool) {
	if e.native != nil {
		e.native.SetMuted(muted)
		return
	}
	e.mixer.SetMuted(muted)
}

// Position returns the current sample-accurate playback position.
func (e *Engine) Position() time.Duration {
	if e.native != nil {
		return e.native.Position()
	}
	return e.format.DurationForSamples(int(e.posSamples.Load()))
}

// Levels returns the current real-time stereo RMS/peak levels and 12-band spectrum.
func (e *Engine) Levels() audio.AudioLevels {
	if e.meter == nil {
		return audio.AudioLevels{Bands: make([]float64, 12)}
	}
	return e.meter.Snapshot(e.format.SampleRate)
}

// Close stops playback, closes the EOF loop, and releases the output device.
func (e *Engine) Close() error {
	e.closeOnce.Do(func() {
		close(e.closeCh)
	})
	_ = e.Stop()
	if e.native != nil {
		_ = e.native.Close()
	}
	return e.output.Close()
}

// renderAudio runs on the real-time audio output thread. Zero allocations and zero mutex locks.
func (e *Engine) renderAudio(out []float32) int {
	n := e.mixer.RenderInto(out)
	if n > 0 {
		if e.telemetry != nil {
			e.telemetry.RecordFirstAudible()
		}
		if e.meter != nil {
			e.meter.Observe(out)
		}
		e.posSamples.Add(int64(n))
		if e.standbyActive.Load() {
			e.standbyPosSamples.Add(int64(n))
		}
	}
	active := audio.DeckID(e.activeDeck.Load())
	if e.bufs[active].IsEOF() && !e.eofSignaled.Swap(true) {
		select {
		case e.eofCh <- struct{}{}:
		default:
		}
	}
	return n
}

func (e *Engine) cancelAndWaitDeckLocked(d audio.DeckID) {
	cancel := e.cancels[d]
	done := e.doneChs[d]
	e.cancels[d] = nil
	e.doneChs[d] = nil
	if cancel != nil {
		cancel()
	}
	if done != nil {
		e.mu.Unlock()
		<-done
		e.mu.Lock()
	}
}

func (e *Engine) cancelAndWaitAllLocked() {
	e.cancelAndWaitDeckLocked(audio.DeckA)
	e.cancelAndWaitDeckLocked(audio.DeckB)
}

func standbyDeck(d audio.DeckID) audio.DeckID {
	if d == audio.DeckA {
		return audio.DeckB
	}
	return audio.DeckA
}
