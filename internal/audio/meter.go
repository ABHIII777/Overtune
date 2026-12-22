package audio

import (
	"math"
	"sync/atomic"
)

const meterWindowSize = 512

var meterBandFreqs = [12]float64{
	60, 110, 200, 350, 600, 1000, 1600, 2500, 4000, 6300, 9000, 12500,
}

// AudioLevels holds normalized stereo RMS/peak levels and 12-band spectrum energy [0.0, 1.0].
type AudioLevels struct {
	LeftRMS  float64   `json:"leftRms"`
	RightRMS float64   `json:"rightRms"`
	Peak     float64   `json:"peak"`
	Bands    []float64 `json:"bands"`
}

// LevelMeter captures real-time PCM levels with zero heap allocations and zero
// mutex locks on the audio thread.
type LevelMeter struct {
	leftRMS  atomic.Uint32 // math.Float32bits
	rightRMS atomic.Uint32
	peak     atomic.Uint32

	writing atomic.Bool
	window  [meterWindowSize]float32
}

func NewLevelMeter() *LevelMeter {
	return &LevelMeter{}
}

// Observe computes stereo RMS/peak and updates the spectrum window.
// Safe to call from real-time audio callbacks (zero allocations, zero blocking).
func (m *LevelMeter) Observe(interleaved []float32) {
	if len(interleaved) < 2 {
		return
	}
	var sumL, sumR float64
	var pk float32
	frames := len(interleaved) / 2
	for i := 0; i < frames; i++ {
		l := interleaved[i*2]
		r := interleaved[i*2+1]
		sumL += float64(l * l)
		sumR += float64(r * r)
		if l < 0 {
			l = -l
		}
		if r < 0 {
			r = -r
		}
		if l > pk {
			pk = l
		}
		if r > pk {
			pk = r
		}
	}

	m.leftRMS.Store(math.Float32bits(float32(math.Sqrt(sumL / float64(frames)))))
	m.rightRMS.Store(math.Float32bits(float32(math.Sqrt(sumR / float64(frames)))))
	m.peak.Store(math.Float32bits(pk))

	if m.writing.CompareAndSwap(false, true) {
		count := frames
		if count > meterWindowSize {
			count = meterWindowSize
		}
		for i := 0; i < count; i++ {
			m.window[i] = 0.5 * (interleaved[i*2] + interleaved[i*2+1])
		}
		for i := count; i < meterWindowSize; i++ {
			m.window[i] = 0
		}
		m.writing.Store(false)
	}
}

// Snapshot computes the 12-band spectrum outside the audio thread.
func (m *LevelMeter) Snapshot(sampleRate int) AudioLevels {
	bands := make([]float64, len(meterBandFreqs))
	var local [meterWindowSize]float32
	if m.writing.CompareAndSwap(false, true) {
		local = m.window
		m.writing.Store(false)
	}

	if sampleRate > 0 {
		for b, freq := range meterBandFreqs {
			if freq >= float64(sampleRate)/2.0 {
				continue
			}
			coeff := 2.0 * math.Cos(2.0*math.Pi*freq/float64(sampleRate))
			var s1, s2 float64
			for i := 0; i < meterWindowSize; i++ {
				// Apply Hann window to reduce spectral leakage.
				w := 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(meterWindowSize-1)))
				x := float64(local[i]) * w
				s0 := x + coeff*s1 - s2
				s2 = s1
				s1 = s0
			}
			mag := math.Sqrt(math.Max(0, s1*s1+s2*s2-coeff*s1*s2)) / float64(meterWindowSize/2)
			bands[b] = math.Min(1.0, mag*2.8)
		}
	}

	return AudioLevels{
		LeftRMS:  float64(math.Float32frombits(m.leftRMS.Load())),
		RightRMS: float64(math.Float32frombits(m.rightRMS.Load())),
		Peak:     float64(math.Float32frombits(m.peak.Load())),
		Bands:    bands,
	}
}
