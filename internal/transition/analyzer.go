package transition

import (
	"math"
)

// AnalyzePCM extracts BPM, loudness, energy, intro/outro silence, and beat grid
// from interleaved float32 PCM samples.
func AnalyzePCM(trackID string, samples []float32, sampleRate, channels int) TrackAnalysis {
	if len(samples) == 0 || sampleRate <= 0 || channels <= 0 {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}
	}

	totalFrames := len(samples) / channels
	if totalFrames == 0 {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}
	}

	// Compute overall RMS and loudness estimate.
	var sumSq float64
	for _, s := range samples {
		v := float64(s)
		sumSq += v * v
	}
	rms := math.Sqrt(sumSq / float64(len(samples)))
	lufs := -70.0
	if rms > 1e-6 {
		lufs = 20.0*math.Log10(rms) - 0.691
	}
	energy := math.Min(1.0, math.Max(0.0, rms*2.2))

	// Measure intro/outro silence using 20ms windows at -50 dBFS threshold.
	winFrames := sampleRate / 50 // 20ms
	if winFrames < 1 {
		winFrames = 1
	}
	const silenceThresh = 0.00316 // ~ -50 dBFS

	introFrames := 0
	for f := 0; f+winFrames <= totalFrames; f += winFrames {
		if windowPeak(samples, f, winFrames, channels) >= silenceThresh {
			break
		}
		introFrames += winFrames
	}

	outroFrames := 0
	for f := totalFrames - winFrames; f >= 0; f -= winFrames {
		if windowPeak(samples, f, winFrames, channels) >= silenceThresh {
			break
		}
		outroFrames += winFrames
	}

	// Estimate BPM via 10ms energy envelope autocorrelation across 70-170 BPM.
	bpm, confidence := estimateBPM(samples, sampleRate, channels)
	beatGrid := buildBeatGrid(bpm, float64(totalFrames)/float64(sampleRate), float64(introFrames)/float64(sampleRate))

	return TrackAnalysis{
		TrackID:        trackID,
		BPM:            bpm,
		LoudnessLUFS:   math.Round(lufs*100) / 100,
		Energy:         math.Round(energy*1000) / 1000,
		IntroSilenceMs: int64(introFrames) * 1000 / int64(sampleRate),
		OutroSilenceMs: int64(outroFrames) * 1000 / int64(sampleRate),
		BeatGrid:       beatGrid,
		Confidence:     confidence,
		Status:         StatusReady,
	}
}

func windowPeak(samples []float32, startFrame, frames, channels int) float64 {
	startIdx := startFrame * channels
	endIdx := startIdx + frames*channels
	if endIdx > len(samples) {
		endIdx = len(samples)
	}
	var peak float64
	for i := startIdx; i < endIdx; i++ {
		v := math.Abs(float64(samples[i]))
		if v > peak {
			peak = v
		}
	}
	return peak
}

func estimateBPM(samples []float32, sampleRate, channels int) (float64, float64) {
	hopFrames := sampleRate / 100 // 10ms -> 100 Hz envelope
	if hopFrames < 1 {
		return 0, 0
	}
	totalFrames := len(samples) / channels
	numHops := totalFrames / hopFrames
	if numHops < 200 { // < 2 seconds: insufficient for reliable BPM
		return 0, 0.2
	}

	env := make([]float64, numHops)
	for h := 0; h < numHops; h++ {
		var e float64
		base := h * hopFrames * channels
		for i := 0; i < hopFrames*channels; i++ {
			v := float64(samples[base+i])
			e += v * v
		}
		env[h] = math.Sqrt(e / float64(hopFrames*channels))
	}

	// Half-wave rectified onset difference.
	onset := make([]float64, numHops)
	for i := 1; i < numHops; i++ {
		d := env[i] - env[i-1]
		if d > 0 {
			onset[i] = d
		}
	}

	bestBPM := 120.0
	bestScore := -1.0
	var sumScore float64
	count := 0

	for bpm := 70.0; bpm <= 170.0; bpm += 1.0 {
		lag := int(math.Round(6000.0 / bpm)) // in 10ms hops
		if lag <= 0 || lag >= numHops {
			continue
		}
		var score float64
		for i := lag; i < numHops; i++ {
			score += onset[i] * onset[i-lag]
		}
		sumScore += score
		count++
		if score > bestScore {
			bestScore = score
			bestBPM = bpm
		}
	}

	if count == 0 || sumScore <= 0 {
		return 0, 0.2
	}
	avg := sumScore / float64(count)
	ratio := bestScore / avg
	conf := math.Min(0.95, math.Max(0.25, (ratio-1.0)/2.0))
	return bestBPM, math.Round(conf*100) / 100
}

func buildBeatGrid(bpm, durationSec, offsetSec float64) []float64 {
	if bpm <= 0 || durationSec <= 0 {
		return nil
	}
	interval := 60.0 / bpm
	var grid []float64
	for t := offsetSec; t < durationSec && len(grid) < 512; t += interval {
		grid = append(grid, math.Round(t*1000)/1000)
	}
	return grid
}
