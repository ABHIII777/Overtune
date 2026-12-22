package audio

import (
	"math"
	"sync/atomic"
)

// DeckID identifies one of the two simultaneous playback decks in the mixer.
type DeckID int

const (
	DeckA DeckID = 0
	DeckB DeckID = 1
)

type deckState struct {
	buffer atomic.Pointer[RingBuffer]
	gain   atomic.Uint32 // math.Float32bits
	active atomic.Bool
}

// Mixer combines up to two audio decks into a single stereo PCM output stream
// with per-deck gain, master volume, mute, and hard-clipping protection.
// RenderInto uses atomics and preallocated scratch space so it performs zero
// allocations and zero mutex locks on the real-time audio thread.
type Mixer struct {
	decks   [2]deckState
	scratch []float32
	volume  atomic.Uint32 // math.Float32bits
	muted   atomic.Bool
}

// NewMixer creates a dual-deck Mixer with a preallocated scratch buffer.
func NewMixer(maxRenderSamples int) *Mixer {
	if maxRenderSamples < 16384 {
		maxRenderSamples = 16384
	}
	m := &Mixer{
		scratch: make([]float32, maxRenderSamples),
	}
	m.volume.Store(math.Float32bits(0.82))
	return m
}

// AttachDeck binds a RingBuffer to the specified deck and sets its initial gain and active state.
func (m *Mixer) AttachDeck(id DeckID, buf *RingBuffer, gain float32, active bool) {
	m.decks[id].buffer.Store(buf)
	m.decks[id].gain.Store(math.Float32bits(clamp01(gain)))
	m.decks[id].active.Store(active)
}

// SetDeckGain updates the gain [0.0, 1.0] for a deck.
func (m *Mixer) SetDeckGain(id DeckID, gain float32) {
	m.decks[id].gain.Store(math.Float32bits(clamp01(gain)))
}

// SetDeckActive enables or disables a deck in the mix.
func (m *Mixer) SetDeckActive(id DeckID, active bool) {
	m.decks[id].active.Store(active)
}

// SetMasterVolume sets the master output volume [0.0, 1.0].
func (m *Mixer) SetMasterVolume(v float32) {
	m.volume.Store(math.Float32bits(clamp01(v)))
}

// SetMuted sets the master mute state.
func (m *Mixer) SetMuted(muted bool) {
	m.muted.Store(muted)
}

// RenderInto mixes active decks into out without heap allocations or mutex locks.
// If len(out) exceeds the preallocated scratch capacity, rendering is capped to len(scratch).
func (m *Mixer) RenderInto(out []float32) int {
	clear(out)

	n := len(out)
	if n > len(m.scratch) {
		n = len(m.scratch)
	}
	if n == 0 {
		return 0
	}

	vol := math.Float32frombits(m.volume.Load())
	if m.muted.Load() {
		vol = 0
	}

	scratch := m.scratch[:n]
	maxRead := 0
	for i := range m.decks {
		if !m.decks[i].active.Load() {
			continue
		}
		buf := m.decks[i].buffer.Load()
		if buf == nil {
			continue
		}
		readCount := buf.ReadInto(scratch)
		if readCount > maxRead {
			maxRead = readCount
		}
		gain := math.Float32frombits(m.decks[i].gain.Load()) * vol
		if gain == 0 {
			continue
		}
		for j := 0; j < n; j++ {
			out[j] += scratch[j] * gain
		}
	}

	// Prevent digital clipping on summed/hot signals.
	for i := 0; i < n; i++ {
		if out[i] > 1.0 {
			out[i] = 1.0
		} else if out[i] < -1.0 {
			out[i] = -1.0
		}
	}

	return maxRead
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
