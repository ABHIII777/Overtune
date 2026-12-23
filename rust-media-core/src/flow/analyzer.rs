use serde::{Deserialize, Serialize};
use std::f32::consts::PI;

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TrackAnalysis {
    pub bpm: f64,
    pub camelot_key: String,
    pub loudness_lufs: f64,
    pub energy: f64,
    pub intro_silence_ms: i64,
    pub outro_silence_ms: i64,
    pub duration_ms: i64,
    pub beat_grid_ms: Vec<i64>,
}

/// Analyzes stereo 48 kHz float32 PCM samples for loudness, energy, intro/outro silence,
/// BPM via onset energy autocorrelation, and Camelot wheel key via Goertzel pitch-class energy.
pub fn analyze_pcm(samples: &[f32], sample_rate: u32, channels: u16) -> TrackAnalysis {
    let ch = (channels as usize).max(1);
    let frames = samples.len() / ch;
    let duration_ms = ((frames as u64 * 1000) / sample_rate.max(1) as u64) as i64;
    if frames < sample_rate as usize / 2 {
        return TrackAnalysis {
            bpm: 120.0,
            camelot_key: "8A".to_string(),
            loudness_lufs: -14.0,
            energy: 0.5,
            intro_silence_ms: 0,
            outro_silence_ms: 0,
            duration_ms,
            beat_grid_ms: Vec::new(),
        };
    }

    let mut sum_sq = 0.0f64;
    for s in samples {
        let v = *s as f64;
        sum_sq += v * v;
    }
    let rms = (sum_sq / samples.len() as f64).sqrt();
    let loudness_lufs = if rms > 1e-9 {
        20.0 * rms.log10() - 0.691
    } else {
        -60.0
    };
    let energy = (rms * 3.0).clamp(0.0, 1.0);

    // Silence detection in 50ms windows.
    let win_frames = (sample_rate as usize / 20).max(1);
    let mut intro_silence_ms = 0i64;
    let mut outro_silence_ms = 0i64;
    let num_wins = frames / win_frames;
    let mut first_loud = num_wins;
    let mut last_loud = 0usize;
    for w in 0..num_wins {
        let start = w * win_frames * ch;
        let end = start + win_frames * ch;
        let mut w_sq = 0.0f64;
        for &s in &samples[start..end] {
            w_sq += (s as f64) * (s as f64);
        }
        let w_rms = (w_sq / (win_frames * ch) as f64).sqrt();
        if w_rms > 0.008 {
            if first_loud == num_wins {
                first_loud = w;
            }
            last_loud = w;
        }
    }
    if first_loud < num_wins {
        intro_silence_ms = (first_loud as i64) * 50;
        outro_silence_ms = ((num_wins - 1 - last_loud) as i64) * 50;
    }

    let bpm = estimate_bpm(samples, sample_rate, ch);
    let beat_period_ms = (60_000.0 / bpm).round() as i64;
    let mut beat_grid_ms = Vec::new();
    let mut t = intro_silence_ms;
    while t < duration_ms && beat_period_ms > 0 {
        beat_grid_ms.push(t);
        t += beat_period_ms;
    }

    let camelot_key = estimate_camelot_key(samples, sample_rate, ch);

    TrackAnalysis {
        bpm,
        camelot_key,
        loudness_lufs,
        energy,
        intro_silence_ms,
        outro_silence_ms,
        duration_ms,
        beat_grid_ms,
    }
}

fn estimate_bpm(samples: &[f32], sample_rate: u32, ch: usize) -> f64 {
    let hop = (sample_rate as usize / 100).max(1); // 10ms
    let frames = samples.len() / ch;
    let n_hops = frames / hop;
    if n_hops < 200 {
        return 120.0;
    }
    let mut env = Vec::with_capacity(n_hops);
    for h in 0..n_hops {
        let s0 = h * hop * ch;
        let s1 = s0 + hop * ch;
        let mut e = 0.0f64;
        for &v in &samples[s0..s1] {
            e += (v as f64).abs();
        }
        env.push(e / (hop * ch) as f64);
    }

    // Autocorrelation over [65..175] BPM -> lag in 10ms hops [34..92].
    let mut best_lag = 50usize; // 120 BPM
    let mut best_score = -1.0f64;
    for lag in 34..=92 {
        if lag >= env.len() {
            break;
        }
        let mut corr = 0.0f64;
        for i in 0..(env.len() - lag) {
            corr += env[i] * env[i + lag];
        }
        if corr > best_score {
            best_score = corr;
            best_lag = lag;
        }
    }
    6000.0 / best_lag as f64
}

fn estimate_camelot_key(samples: &[f32], sample_rate: u32, ch: usize) -> String {
    const CAMELOT_MINOR: [&str; 12] = [
        "5A", "12A", "7A", "2A", "9A", "4A", "11A", "6A", "1A", "8A", "3A", "10A",
    ];
    let n = (samples.len() / ch).min(sample_rate as usize * 8);
    if n < 2048 {
        return "8A".to_string();
    }
    let mut best_pc = 9usize;
    let mut best_mag = -1.0f32;
    for pc in 0..12 {
        let freq = 261.63 * 2.0f32.powf(pc as f32 / 12.0);
        let omega = 2.0 * PI * freq / sample_rate as f32;
        let coeff = 2.0 * omega.cos();
        let (mut q1, mut q2) = (0.0f32, 0.0f32);
        for i in 0..n {
            let q0 = coeff * q1 - q2 + samples[i * ch];
            q2 = q1;
            q1 = q0;
        }
        let mag = q1 * q1 + q2 * q2 - coeff * q1 * q2;
        if mag > best_mag {
            best_mag = mag;
            best_pc = pc;
        }
    }
    CAMELOT_MINOR[best_pc].to_string()
}
