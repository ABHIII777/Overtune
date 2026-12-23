use crate::config::CacheConfig;

/// Determines whether a playback session counts as a qualifying play.
/// Threshold: at least `min_qualifying_play_ms` (default 30s) or `min_qualifying_fraction` (default 50%)
/// of the track duration, whichever is lower. Short tracks (<1s) require full/non-zero play.
pub fn is_qualifying_play(played_ms: i64, duration_ms: i64, cfg: &CacheConfig) -> bool {
    if played_ms <= 0 {
        return false;
    }
    if duration_ms <= 0 {
        return played_ms >= cfg.min_qualifying_play_ms;
    }
    let frac_ms = ((duration_ms as f64) * cfg.min_qualifying_fraction).round() as i64;
    let threshold = cfg.min_qualifying_play_ms.min(frac_ms.max(1_000));
    played_ms >= threshold
}

/// Evaluates whether a track has crossed the rolling 24h play threshold (>5 plays -> 6th play).
pub fn is_cache_eligible(play_count_24h: u32, cfg: &CacheConfig) -> bool {
    play_count_24h >= cfg.eligibility_threshold
}

#[derive(Debug, Clone, Copy)]
pub struct PriorityInput {
    pub play_count_24h: u32,
    pub last_played_at: i64,
    pub now: i64,
    pub queue_distance: Option<usize>, // Some(0) = next track, None = not in upcoming queue
    pub file_size_bytes: u64,
    pub is_playing: bool,
}

/// Computes normalized eviction/retention priority:
/// Priority = (FrequencyScore * RecencyScore * QueueRelevance) / SizeFactor
/// Higher score = more valuable to retain in cache.
pub fn compute_priority(input: PriorityInput) -> f64 {
    let freq_score = (1.0 + input.play_count_24h as f64).ln().max(0.1).min(5.0);

    let age_secs = (input.now - input.last_played_at).max(0) as f64;
    let age_hours = age_secs / 3600.0;
    let recency_score = (1.0 / (1.0 + age_hours / 6.0)).clamp(0.05, 1.0);

    let queue_relevance = match input.queue_distance {
        Some(0) => 2.0,
        Some(1) => 1.5,
        Some(2..=5) => 1.2,
        _ => 1.0,
    };

    let playing_boost = if input.is_playing { 10.0 } else { 1.0 };

    // Size in MB clamped to [0.5, 50.0] so tiny corrupt files or huge FLACs don't skew infinitely.
    let size_mb = ((input.file_size_bytes as f64) / (1024.0 * 1024.0)).clamp(0.5, 50.0);

    (freq_score * recency_score * queue_relevance * playing_boost) / size_mb
}
