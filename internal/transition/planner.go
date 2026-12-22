package transition

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Planner computes a TransitionPlan between two consecutive tracks.
type Planner struct{}

func NewPlanner() *Planner {
	return &Planner{}
}

// Plan evaluates musical compatibility, loudness, and silence metadata to produce
// a safe TransitionPlan, falling back to conventional crossfade or gapless if needed.
func (p *Planner) Plan(outgoing, incoming TrackAnalysis, settings FlowSettings) TransitionPlan {
	if !settings.Enabled {
		return TransitionPlan{
			Strategy:     StrategyOff,
			DurationMs:   0,
			TempoRatio:   1.0,
			OutgoingGain: 1.0,
			IncomingGain: 1.0,
			Reason:       "Flow disabled",
		}
	}

	durMs := settings.TransitionDurationMs
	if durMs <= 0 {
		durMs = 4000
	}

	outGain := float32(1.0)
	inGain := float32(1.0)
	if settings.LoudnessNormalization && outgoing.Status == StatusReady && incoming.Status == StatusReady {
		inGain = normalizationGain(incoming.LoudnessLUFS)
	}

	// Fallback if analysis is missing or low confidence.
	if outgoing.Status != StatusReady || incoming.Status != StatusReady ||
		outgoing.Confidence < 0.4 || incoming.Confidence < 0.4 ||
		outgoing.BPM <= 0 || incoming.BPM <= 0 {
		return TransitionPlan{
			Strategy:         StrategyCrossfade,
			DurationMs:       minInt(durMs, 4000),
			IncomingOffsetMs: incoming.IntroSilenceMs,
			TempoRatio:       1.0,
			OutgoingGain:     outGain,
			IncomingGain:     inGain,
			Reason:           "Fallback to equal-power crossfade (analysis unavailable or low confidence)",
		}
	}

	bpmRatio := incoming.BPM / outgoing.BPM
	// Handle half/double-time equivalence.
	if bpmRatio > 1.8 {
		bpmRatio /= 2.0
	} else if bpmRatio < 0.55 {
		bpmRatio *= 2.0
	}

	tempoDiff := math.Abs(1.0 - bpmRatio)
	harmonic := settings.HarmonicMixing && AreKeysCompatible(outgoing.MusicalKey, incoming.MusicalKey)

	if settings.BeatMatching && tempoDiff <= 0.06 {
		ratio := 1.0
		if settings.TempoAdjustment {
			ratio = math.Round(bpmRatio*1000) / 1000
		}
		strategy := StrategyFlowBeat
		reason := fmt.Sprintf("Beat-matched transition (%.0f -> %.0f BPM)", outgoing.BPM, incoming.BPM)
		if harmonic {
			strategy = StrategyFlowHarm
			reason = fmt.Sprintf("Harmonic + beat-matched transition (%s -> %s, %.0f -> %.0f BPM)",
				outgoing.MusicalKey, incoming.MusicalKey, outgoing.BPM, incoming.BPM)
		}
		return TransitionPlan{
			Strategy:         strategy,
			DurationMs:       durMs,
			IncomingOffsetMs: incoming.IntroSilenceMs,
			TempoRatio:       ratio,
			OutgoingGain:     outGain,
			IncomingGain:     inGain,
			Reason:           reason,
		}
	}

	// Large tempo mismatch: use shorter crossfade or gapless to avoid rhythmic clash.
	if tempoDiff > 0.15 {
		return TransitionPlan{
			Strategy:         StrategyGapless,
			DurationMs:       500,
			IncomingOffsetMs: incoming.IntroSilenceMs,
			TempoRatio:       1.0,
			OutgoingGain:     outGain,
			IncomingGain:     inGain,
			Reason:           "Large BPM difference; using clean gapless handoff",
		}
	}

	return TransitionPlan{
		Strategy:         StrategyCrossfade,
		DurationMs:       minInt(durMs, 4000),
		IncomingOffsetMs: incoming.IntroSilenceMs,
		TempoRatio:       1.0,
		OutgoingGain:     outGain,
		IncomingGain:     inGain,
		Reason:           "Moderate tempo difference; using smooth equal-power crossfade",
	}
}

// AreKeysCompatible checks Camelot wheel compatibility (same key, +/-1 step, or relative A/B).
func AreKeysCompatible(keyA, keyB string) bool {
	numA, letterA, okA := parseCamelot(keyA)
	numB, letterB, okB := parseCamelot(keyB)
	if !okA || !okB {
		return false
	}
	if numA == numB && letterA == letterB {
		return true
	}
	if numA == numB && letterA != letterB {
		return true
	}
	if letterA == letterB {
		diff := (numA - numB + 12) % 12
		return diff == 1 || diff == 11
	}
	return false
}

func parseCamelot(k string) (int, byte, bool) {
	k = strings.TrimSpace(strings.ToUpper(k))
	if len(k) < 2 {
		return 0, 0, false
	}
	letter := k[len(k)-1]
	if letter != 'A' && letter != 'B' {
		return 0, 0, false
	}
	num, err := strconv.Atoi(k[:len(k)-1])
	if err != nil || num < 1 || num > 12 {
		return 0, 0, false
	}
	return num, letter, true
}

func normalizationGain(lufs float64) float32 {
	const targetLUFS = -14.0
	deltaDB := targetLUFS - lufs
	if deltaDB > 6.0 {
		deltaDB = 6.0
	} else if deltaDB < -12.0 {
		deltaDB = -12.0
	}
	return float32(math.Pow(10.0, deltaDB/20.0))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
