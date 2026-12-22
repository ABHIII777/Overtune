package transition

import (
	"context"
	"math"
	"time"

	"overtune/internal/audio"
)

// EqualPowerGains returns outgoing and incoming gains for progress p in [0.0, 1.0]
// preserving constant perceived power across the crossfade.
func EqualPowerGains(progress float64) (outGain, inGain float32) {
	if progress <= 0 {
		return 1.0, 0.0
	}
	if progress >= 1 {
		return 0.0, 1.0
	}
	angle := progress * (math.Pi / 2.0)
	return float32(math.Cos(angle)), float32(math.Sin(angle))
}

// Executor automates dual-deck gain curves on an audio.Mixer according to a TransitionPlan.
type Executor struct {
	mixer *audio.Mixer
}

func NewExecutor(mixer *audio.Mixer) *Executor {
	return &Executor{mixer: mixer}
}

// ExecuteCrossfade runs equal-power gain automation between outgoingDeck and incomingDeck.
// On cancellation, it restores outgoingDeck gain to 1.0 and deactivates incomingDeck so
// neither deck is left stuck mid-fade.
func (e *Executor) ExecuteCrossfade(
	ctx context.Context,
	outgoingDeck audio.DeckID,
	incomingDeck audio.DeckID,
	plan TransitionPlan,
) error {
	if plan.DurationMs <= 0 {
		e.mixer.SetDeckGain(outgoingDeck, 0)
		e.mixer.SetDeckActive(outgoingDeck, false)
		e.mixer.SetDeckGain(incomingDeck, plan.IncomingGain)
		e.mixer.SetDeckActive(incomingDeck, true)
		return nil
	}

	e.mixer.SetDeckActive(outgoingDeck, true)
	e.mixer.SetDeckActive(incomingDeck, true)

	const step = 25 * time.Millisecond
	total := time.Duration(plan.DurationMs) * time.Millisecond
	start := time.Now()
	ticker := time.NewTicker(step)
	defer ticker.Stop()

	for {
		elapsed := time.Since(start)
		progress := float64(elapsed) / float64(total)
		if progress >= 1.0 {
			e.mixer.SetDeckGain(outgoingDeck, 0)
			e.mixer.SetDeckActive(outgoingDeck, false)
			e.mixer.SetDeckGain(incomingDeck, plan.IncomingGain)
			return nil
		}

		outCurve, inCurve := EqualPowerGains(progress)
		e.mixer.SetDeckGain(outgoingDeck, outCurve*plan.OutgoingGain)
		e.mixer.SetDeckGain(incomingDeck, inCurve*plan.IncomingGain)

		select {
		case <-ctx.Done():
			e.mixer.SetDeckGain(outgoingDeck, 1.0)
			e.mixer.SetDeckActive(outgoingDeck, true)
			e.mixer.SetDeckGain(incomingDeck, 0.0)
			e.mixer.SetDeckActive(incomingDeck, false)
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
