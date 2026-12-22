package playback

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"overtune/internal/audio"
	"overtune/internal/transition"
)

// Engine coordinates decoding, bounded PCM buffering, dual-deck mixing,
// Flow transitions, and native audio output.
type Engine struct {
	mu       sync.Mutex
	decoder  audio.Decoder
	mixer    *audio.Mixer
	executor *transition.Executor
	output   audio.OutputDevice
	format   audio.PCMFormat

	bufs       [2]*audio.RingBuffer
	cancels    [2]context.CancelFunc
	activeDeck audio.DeckID

	started     bool
	paused      bool
	posSamples  atomic.Int64
	eofSignaled atomic.Bool

	onEOF func()
	onErr func(error)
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

	return &Engine{
		decoder:    decoder,
		mixer:      mixer,
		executor:   transition.NewExecutor(mixer),
		output:     output,
		format:     fmt,
		bufs:       [2]*audio.RingBuffer{bufA, bufB},
		activeDeck: audio.DeckA,
	}
}

// SetCallbacks registers asynchronous EOF and decode error handlers.
func (e *Engine) SetCallbacks(onEOF func(), onErr func(error)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onEOF = onEOF
	e.onErr = onErr
}

// PlaySource starts decoding source on the active deck from startAt and begins audio output.
func (e *Engine) PlaySource(ctx context.Context, source string, startAt time.Duration) error {
	return e.PlaySourceWithHeaders(ctx, source, nil, startAt)
}

// PlaySourceWithHeaders starts decoding source with optional HTTP headers on the active deck.
func (e *Engine) PlaySourceWithHeaders(
	_ context.Context,
	source string,
	headers map[string]string,
	startAt time.Duration,
) error {
	e.mu.Lock()
	for i := range e.cancels {
		if e.cancels[i] != nil {
			e.cancels[i]()
			e.cancels[i] = nil
		}
		e.bufs[i].Reset()
	}

	active := e.activeDeck
	standby := standbyDeck(active)
	e.mixer.SetDeckGain(active, 1.0)
	e.mixer.SetDeckActive(active, true)
	e.mixer.SetDeckGain(standby, 0.0)
	e.mixer.SetDeckActive(standby, false)

	e.eofSignaled.Store(false)
	e.posSamples.Store(int64(e.format.SamplesForDuration(startAt)))
	e.paused = false

	decodeCtx, cancel := context.WithCancel(context.Background())
	e.cancels[active] = cancel

	if !e.started {
		if err := e.output.Start(e.renderAudio); err != nil {
			cancel()
			e.cancels[active] = nil
			e.mu.Unlock()
			return err
		}
		e.started = true
	} else {
		_ = e.output.Resume()
	}

	onErr := e.onErr
	buf := e.bufs[active]
	e.mu.Unlock()

	go func() {
		err := e.decoder.DecodeWithHeaders(decodeCtx, source, startAt, headers, buf)
		if err != nil && decodeCtx.Err() == nil && onErr != nil {
			onErr(err)
		}
	}()

	return nil
}

// PreloadStandby decodes the next track into the standby deck's buffer without interrupting playback.
func (e *Engine) PreloadStandby(source string, headers map[string]string, startAt time.Duration) {
	e.mu.Lock()
	standby := standbyDeck(e.activeDeck)
	if e.cancels[standby] != nil {
		e.cancels[standby]()
		e.cancels[standby] = nil
	}
	e.bufs[standby].Reset()
	e.mixer.SetDeckActive(standby, false)
	e.mixer.SetDeckGain(standby, 0.0)

	decodeCtx, cancel := context.WithCancel(context.Background())
	e.cancels[standby] = cancel
	buf := e.bufs[standby]
	e.mu.Unlock()

	go func() {
		_ = e.decoder.DecodeWithHeaders(decodeCtx, source, startAt, headers, buf)
	}()
}

// TransitionToStandby executes a TransitionPlan from the active deck to the preloaded standby deck.
func (e *Engine) TransitionToStandby(ctx context.Context, plan transition.TransitionPlan) error {
	e.mu.Lock()
	outgoing := e.activeDeck
	incoming := standbyDeck(outgoing)
	if e.bufs[incoming].Available() == 0 {
		e.mu.Unlock()
		return nil
	}
	e.mu.Unlock()

	if err := e.executor.ExecuteCrossfade(ctx, outgoing, incoming, plan); err != nil {
		return err
	}

	e.mu.Lock()
	if e.cancels[outgoing] != nil {
		e.cancels[outgoing]()
		e.cancels[outgoing] = nil
	}
	e.bufs[outgoing].Reset()
	e.activeDeck = incoming
	e.eofSignaled.Store(false)
	e.posSamples.Store(0)
	e.mu.Unlock()
	return nil
}

// StandbyReady returns true if the standby deck has buffered PCM ready for transition.
func (e *Engine) StandbyReady() bool {
	e.mu.Lock()
	standby := standbyDeck(e.activeDeck)
	avail := e.bufs[standby].Available()
	e.mu.Unlock()
	return avail > 0
}

// Pause pauses hardware audio output.
func (e *Engine) Pause() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.started || e.paused {
		return nil
	}
	e.paused = true
	return e.output.Pause()
}

// Resume resumes hardware audio output.
func (e *Engine) Resume() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.started || !e.paused {
		return nil
	}
	e.paused = false
	return e.output.Resume()
}

// Stop halts decoding and audio output.
func (e *Engine) Stop() error {
	e.mu.Lock()
	for i := range e.cancels {
		if e.cancels[i] != nil {
			e.cancels[i]()
			e.cancels[i] = nil
		}
		e.bufs[i].Reset()
	}
	e.posSamples.Store(0)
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
	e.mixer.SetMasterVolume(float32(v))
}

// SetMuted updates master mute state.
func (e *Engine) SetMuted(muted bool) {
	e.mixer.SetMuted(muted)
}

// Position returns the current sample-accurate playback position.
func (e *Engine) Position() time.Duration {
	return e.format.DurationForSamples(int(e.posSamples.Load()))
}

// Close stops playback and releases the output device.
func (e *Engine) Close() error {
	_ = e.Stop()
	return e.output.Close()
}

// renderAudio runs on the real-time audio output thread. It performs zero allocations.
func (e *Engine) renderAudio(out []float32) int {
	n := e.mixer.RenderInto(out)
	if n > 0 {
		e.posSamples.Add(int64(n))
	}
	active := e.activeDeck
	if e.bufs[active].IsEOF() && !e.eofSignaled.Swap(true) {
		e.mu.Lock()
		cb := e.onEOF
		e.mu.Unlock()
		if cb != nil {
			go cb()
		}
	}
	return n
}

func standbyDeck(d audio.DeckID) audio.DeckID {
	if d == audio.DeckA {
		return audio.DeckB
	}
	return audio.DeckA
}
