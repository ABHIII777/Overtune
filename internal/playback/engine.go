package playback

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"overtune/internal/audio"
)

// Engine coordinates decoding, bounded PCM buffering, dual-deck mixing, and native audio output.
type Engine struct {
	mu      sync.Mutex
	decoder audio.Decoder
	mixer   *audio.Mixer
	output  audio.OutputDevice
	format  audio.PCMFormat
	bufA    *audio.RingBuffer

	decodeCancel context.CancelFunc
	started      bool
	paused       bool
	posSamples   atomic.Int64
	eofSignaled  atomic.Bool

	onEOF func()
	onErr func(error)
}

// NewEngine creates an audio Engine with the given decoder and output device.
func NewEngine(decoder audio.Decoder, output audio.OutputDevice) *Engine {
	fmt := audio.DefaultFormat()
	// 12 seconds of stereo 48kHz float32 PCM (~4.6 MB).
	bufA := audio.NewRingBuffer(fmt.SamplesForDuration(12 * time.Second))
	mixer := audio.NewMixer(16384)
	mixer.AttachDeck(audio.DeckA, bufA, 1.0, true)

	return &Engine{
		decoder: decoder,
		mixer:   mixer,
		output:  output,
		format:  fmt,
		bufA:    bufA,
	}
}

// SetCallbacks registers asynchronous EOF and decode error handlers.
func (e *Engine) SetCallbacks(onEOF func(), onErr func(error)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onEOF = onEOF
	e.onErr = onErr
}

// PlaySource starts decoding source from startAt and begins audio output.
func (e *Engine) PlaySource(ctx context.Context, source string, startAt time.Duration) error {
	e.mu.Lock()
	if e.decodeCancel != nil {
		e.decodeCancel()
		e.decodeCancel = nil
	}

	e.bufA.Reset()
	e.eofSignaled.Store(false)
	e.posSamples.Store(int64(e.format.SamplesForDuration(startAt)))
	e.paused = false

	decodeCtx, cancel := context.WithCancel(context.Background())
	e.decodeCancel = cancel

	if !e.started {
		if err := e.output.Start(e.renderAudio); err != nil {
			cancel()
			e.decodeCancel = nil
			e.mu.Unlock()
			return err
		}
		e.started = true
	} else {
		_ = e.output.Resume()
	}

	onErr := e.onErr
	e.mu.Unlock()

	go func() {
		err := e.decoder.DecodeToBuffer(decodeCtx, source, startAt, e.bufA)
		if err != nil && decodeCtx.Err() == nil && onErr != nil {
			onErr(err)
		}
	}()

	return nil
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
	if e.decodeCancel != nil {
		e.decodeCancel()
		e.decodeCancel = nil
	}
	e.bufA.Reset()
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
	if e.bufA.IsEOF() && !e.eofSignaled.Swap(true) {
		e.mu.Lock()
		cb := e.onEOF
		e.mu.Unlock()
		if cb != nil {
			go cb()
		}
	}
	return n
}
