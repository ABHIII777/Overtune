package audio

import "sync"

// DeckID identifies one of the two simultaneous playback decks in the mixer.
type DeckID int

const (
	DeckA DeckID = 0
	DeckB DeckID = 1
)

type deckState struct {
	buffer *RingBuffer
	gain   float32
	active bool
}

// Mixer combines up to two audio decks into a single stereo PCM output stream
// with per-deck gain, master volume, mute, and hard-clipping protection.
// RenderInto uses preallocated scratch space so it performs zero allocations on the audio thread.
type Mixer struct {
	mu      sync.RWMutex
	decks   [2]deckState
	scratch []float32
	volume  float32
	muted   bool
}

// NewMixer creates a dual-deck Mixer with a preallocated scratch buffer.
func NewMixer(maxRenderSamples int) *Mixer {
	if maxRenderSamples < 4096 {
		maxRenderSamples = 4096
	}
	return &Mixer{
		scratch: make([]float32, maxRenderSamples),
		volume:  0.82,
	}
}

// AttachDeck binds a RingBuffer to the specified deck and sets its initial gain and active state.
func (m *Mixer) AttachDeck(id DeckID, buf *RingBuffer, gain float32, active bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decks[id] = deckState{
		buffer: buf,
		gain:   clamp01(gain),
		active: active,
	}
}

// SetDeckGain updates the gain [0.0, 1.0] for a deck.
func (m *Mixer) SetDeckGain(id DeckID, gain float32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decks[id].gain = clamp01(gain)
}

// SetDeckActive enables or disables a deck in the mix.
func (m *Mixer) SetDeckActive(id DeckID, active bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decks[id].active = active
}

// SetMasterVolume sets the master output volume [0.0, 1.0].
func (m *Mixer) SetMasterVolume(v float32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.volume = clamp01(v)
}

// SetMuted sets the master mute state.
func (m *Mixer) SetMuted(muted bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.muted = muted
}

// RenderInto mixes active decks into out without heap allocations (when len(out) <= len(scratch)).
// Returns the maximum number of samples read from any active deck.
func (m *Mixer) RenderInto(out []float32) int {
	clear(out)

	m.mu.RLock()
	decks := m.decks
	vol := m.volume
	if m.muted {
		vol = 0
	}
	scratch := m.scratch
	m.mu.RUnlock()

	if len(out) > len(scratch) {
		scratch = make([]float32, len(out))
	} else {
		scratch = scratch[:len(out)]
	}

	maxRead := 0
	for i := range decks {
		d := decks[i]
		if !d.active || d.buffer == nil {
			continue
		}
		n := d.buffer.ReadInto(scratch)
		if n > maxRead {
			maxRead = n
		}
		gain := d.gain * vol
		if gain == 0 {
			continue
		}
		for j := 0; j < len(out); j++ {
			out[j] += scratch[j] * gain
		}
	}

	// Prevent digital clipping on summed/hot signals.
	for i := range out {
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
