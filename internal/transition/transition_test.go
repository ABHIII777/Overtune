package transition

import (
	"context"
	"math"
	"testing"
	"time"

	"overtune/internal/audio"
)

func TestAnalyzePCMGeneratesValidMetrics(t *testing.T) {
	const sr = 48000
	const ch = 2
	const durSec = 3
	samples := make([]float32, sr*ch*durSec)

	// 0.2s silence intro, then pulsed 120 BPM (2 Hz) 440Hz tone.
	for f := sr / 5; f < sr*durSec; f++ {
		beatPhase := float64((f-sr/5)%24000) / 24000.0
		env := 0.0
		if beatPhase < 0.25 {
			env = 0.5
		}
		val := float32(env * math.Sin(2*math.Pi*440*float64(f)/float64(sr)))
		samples[f*2] = val
		samples[f*2+1] = val
	}

	a := AnalyzePCM("trk-pulse", samples, sr, ch)
	if a.Status != StatusReady {
		t.Fatalf("expected StatusReady, got %s", a.Status)
	}
	if a.IntroSilenceMs < 150 || a.IntroSilenceMs > 250 {
		t.Fatalf("expected ~200ms intro silence, got %dms", a.IntroSilenceMs)
	}
	if a.BPM < 115 || a.BPM > 125 {
		t.Fatalf("expected ~120 BPM, got %.1f", a.BPM)
	}
	if len(a.BeatGrid) == 0 {
		t.Fatal("expected non-empty beat grid")
	}
}

func TestPlannerStrategiesAndFallbacks(t *testing.T) {
	planner := NewPlanner()
	settings := DefaultFlowSettings()

	a1 := TrackAnalysis{TrackID: "1", BPM: 120, MusicalKey: "8A", LoudnessLUFS: -14, Confidence: 0.9, Status: StatusReady}
	a2 := TrackAnalysis{TrackID: "2", BPM: 122, MusicalKey: "9A", LoudnessLUFS: -14, Confidence: 0.9, Status: StatusReady}

	plan := planner.Plan(a1, a2, settings)
	if plan.Strategy != StrategyFlowHarm {
		t.Fatalf("expected StrategyFlowHarm, got %s (%s)", plan.Strategy, plan.Reason)
	}

	// Low confidence falls back safely to crossfade.
	lowConf := TrackAnalysis{TrackID: "3", Status: StatusReady, Confidence: 0.1}
	fallback := planner.Plan(a1, lowConf, settings)
	if fallback.Strategy != StrategyCrossfade {
		t.Fatalf("expected crossfade fallback, got %s", fallback.Strategy)
	}

	// Large BPM mismatch uses clean gapless handoff.
	fast := TrackAnalysis{TrackID: "4", BPM: 165, MusicalKey: "8A", Confidence: 0.9, Status: StatusReady}
	gapless := planner.Plan(a1, fast, settings)
	if gapless.Strategy != StrategyGapless {
		t.Fatalf("expected gapless for large BPM mismatch, got %s", gapless.Strategy)
	}
}

func TestEqualPowerAndExecutor(t *testing.T) {
	out0, in0 := EqualPowerGains(0)
	if out0 != 1 || in0 != 0 {
		t.Fatalf("unexpected start gains: %f, %f", out0, in0)
	}
	outMid, inMid := EqualPowerGains(0.5)
	if math.Abs(float64(outMid*outMid+inMid*inMid)-1.0) > 0.01 {
		t.Fatalf("expected constant power at midpoint, got %f, %f", outMid, inMid)
	}

	mixer := audio.NewMixer(64)
	exec := NewExecutor(mixer)
	plan := TransitionPlan{DurationMs: 60, OutgoingGain: 1.0, IncomingGain: 1.0}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := exec.ExecuteCrossfade(ctx, audio.DeckA, audio.DeckB, plan); err != nil {
		t.Fatalf("ExecuteCrossfade failed: %v", err)
	}
}
