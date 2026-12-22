package audio

import (
	"math"
	"testing"
)

func TestLevelMeterObserveAndSpectrum(t *testing.T) {
	meter := NewLevelMeter()
	pcm := make([]float32, 1024) // 512 stereo frames at 48kHz
	for f := 0; f < 512; f++ {
		val := float32(0.5 * math.Sin(2*math.Pi*1000*float64(f)/48000.0))
		pcm[f*2] = val
		pcm[f*2+1] = val
	}

	meter.Observe(pcm)
	levels := meter.Snapshot(48000)
	if levels.LeftRMS <= 0.2 || levels.Peak < 0.45 {
		t.Fatalf("unexpected RMS/Peak levels: %+v", levels)
	}
	if len(levels.Bands) != 12 {
		t.Fatalf("expected 12 spectrum bands, got %d", len(levels.Bands))
	}
	// Band 5 is 1000 Hz, should have strong energy.
	if levels.Bands[5] <= 0.2 {
		t.Fatalf("expected strong 1000Hz band energy, got %v", levels.Bands)
	}
}
