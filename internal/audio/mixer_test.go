package audio

import "testing"

func TestMixerDualDeckSummingAndClipping(t *testing.T) {
	mixer := NewMixer(64)
	bufA := NewRingBuffer(16)
	bufB := NewRingBuffer(16)

	bufA.Write([]float32{0.8, -0.8, 0.5, -0.5})
	bufB.Write([]float32{0.8, -0.8, 0.2, 0.2})

	mixer.AttachDeck(DeckA, bufA, 1.0, true)
	mixer.AttachDeck(DeckB, bufB, 1.0, true)
	mixer.SetMasterVolume(1.0)

	out := make([]float32, 4)
	n := mixer.RenderInto(out)
	if n != 4 {
		t.Fatalf("expected 4 samples read, got %d", n)
	}

	// 0.8 + 0.8 = 1.6 -> clamped to 1.0; -0.8 + -0.8 = -1.6 -> clamped to -1.0
	if out[0] != 1.0 || out[1] != -1.0 {
		t.Fatalf("expected clipping protection [-1, 1], got %v", out)
	}
	if out[2] < 0.69 || out[2] > 0.71 {
		t.Fatalf("expected ~0.7 at index 2, got %f", out[2])
	}

	// Muted output must zero out samples.
	bufA.Write([]float32{0.5, 0.5})
	mixer.SetMuted(true)
	mutedOut := make([]float32, 2)
	mixer.RenderInto(mutedOut)
	if mutedOut[0] != 0 || mutedOut[1] != 0 {
		t.Fatalf("expected zeroed output when muted, got %v", mutedOut)
	}
}
