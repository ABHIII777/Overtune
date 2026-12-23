use crate::audio::mixer::{AudioMixer, DeckId};
use crate::error::{MediaError, MediaErrorKind, Result};
use crate::flow::analyzer::TrackAnalysis;
use serde::{Deserialize, Serialize};
use std::f32::consts::FRAC_PI_2;
use std::sync::atomic::{AtomicBool, Ordering};
use std::thread;
use std::time::{Duration, Instant};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum TransitionStrategy {
    Off,
    Gapless,
    Crossfade,
    FlowBeat,
    FlowHarmonic,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TransitionPlan {
    pub strategy: TransitionStrategy,
    pub duration_ms: i64,
    pub incoming_offset_ms: i64,
    pub tempo_ratio: f64,
    pub reason: String,
}

pub fn plan_transition(
    outgoing: &TrackAnalysis,
    incoming: &TrackAnalysis,
    default_duration_ms: i64,
) -> TransitionPlan {
    let bpm_diff = (outgoing.bpm - incoming.bpm).abs();
    let tempo_ratio = if incoming.bpm > 0.0 && bpm_diff <= 8.0 {
        (outgoing.bpm / incoming.bpm).clamp(0.94, 1.06)
    } else {
        1.0
    };

    let harmonic = outgoing.camelot_key == incoming.camelot_key;
    let strategy = if harmonic && bpm_diff <= 8.0 {
        TransitionStrategy::FlowHarmonic
    } else if bpm_diff <= 8.0 {
        TransitionStrategy::FlowBeat
    } else {
        TransitionStrategy::Crossfade
    };

    TransitionPlan {
        strategy,
        duration_ms: default_duration_ms.clamp(500, 15_000),
        incoming_offset_ms: incoming.intro_silence_ms,
        tempo_ratio,
        reason: format!("{:?} (BPM {:.1} -> {:.1})", strategy, outgoing.bpm, incoming.bpm),
    }
}

pub fn execute_equal_power_crossfade(
    mixer: &AudioMixer,
    outgoing: DeckId,
    incoming: DeckId,
    plan: &TransitionPlan,
    cancelled: &AtomicBool,
) -> Result<()> {
    let dur_ms = plan.duration_ms.max(0);
    if dur_ms <= 0 || plan.strategy == TransitionStrategy::Off {
        mixer.set_deck_active(incoming, true);
        mixer.set_deck_gain(incoming, 1.0);
        mixer.set_deck_gain(outgoing, 0.0);
        mixer.set_deck_active(outgoing, false);
        return Ok(());
    }

    mixer.set_deck_active(outgoing, true);
    mixer.set_deck_active(incoming, true);

    let steps = (dur_ms / 25).max(1) as usize;
    let step_dur = Duration::from_millis((dur_ms as u64 / steps as u64).max(1));
    let start = Instant::now();

    for i in 1..=steps {
        if cancelled.load(Ordering::Relaxed) {
            mixer.set_deck_gain(outgoing, 1.0);
            mixer.set_deck_gain(incoming, 0.0);
            mixer.set_deck_active(incoming, false);
            return Err(MediaError::new(
                MediaErrorKind::Cancelled,
                "crossfade cancelled",
                false,
            ));
        }
        let progress = (i as f32 / steps as f32).clamp(0.0, 1.0);
        let angle = progress * FRAC_PI_2;
        mixer.set_deck_gain(outgoing, angle.cos());
        mixer.set_deck_gain(incoming, angle.sin());

        let target = step_dur * (i as u32);
        let elapsed = start.elapsed();
        if target > elapsed {
            thread::sleep(target - elapsed);
        }
    }

    mixer.set_deck_gain(incoming, 1.0);
    mixer.set_deck_gain(outgoing, 0.0);
    mixer.set_deck_active(outgoing, false);
    Ok(())
}
