use crate::cache::metadata::{CacheMetadataStore, CacheStatus};
use crate::cache::policy::{compute_priority, PriorityInput};
use crate::cache::storage::CacheStorage;
use crate::config::CacheConfig;
use crate::error::Result;
use std::collections::{HashMap, HashSet};
use std::path::Path;

#[derive(Debug, Default, Clone, Copy)]
pub struct EvictionReport {
    pub expired_removed: u64,
    pub capacity_evicted: u64,
    pub bytes_freed: u64,
}

/// Runs two-stage eviction:
/// Stage 1: Remove expired entries (skipping active readers, marking them deferred).
/// Stage 2: If utilization >= high-water (90%), evict lowest-priority non-active entries
/// until utilization <= low-water (75%).
pub fn run_two_stage_eviction(
    store: &CacheMetadataStore,
    storage: &CacheStorage,
    cfg: &CacheConfig,
    now: i64,
    active_readers: &HashMap<String, usize>,
    deferred_deletes: &mut HashSet<String>,
    queue_positions: &HashMap<String, usize>,
    playing_track_id: Option<&str>,
) -> Result<EvictionReport> {
    let mut report = EvictionReport::default();

    // Stage 1: Expiration cleanup.
    let expired = store.list_expired_ready(now)?;
    for rec in expired {
        if active_readers.get(&rec.track_id).copied().unwrap_or(0) > 0 {
            deferred_deletes.insert(rec.track_id);
            continue;
        }
        storage.remove_file_quiet(Path::new(&rec.file_path));
        store.mark_status(&rec.track_id, CacheStatus::Expired)?;
        report.expired_removed += 1;
        report.bytes_freed += rec.file_size;
    }

    // Stage 2: Hysteresis capacity cleanup.
    let ready = store.list_ready_records()?;
    let temp_bytes = storage.temp_bytes_used();
    let mut total_bytes: u64 = ready.iter().map(|r| r.file_size).sum::<u64>() + temp_bytes;
    let high_water = ((cfg.max_cache_bytes as f64) * cfg.eviction_high_water) as u64;
    let low_water = ((cfg.max_cache_bytes as f64) * cfg.eviction_low_water) as u64;

    if total_bytes < high_water {
        return Ok(report);
    }

    // Recompute priorities with current queue relevance & recency.
    let mut scored: Vec<(f64, crate::cache::metadata::TrackCacheRecord)> = ready
        .into_iter()
        .map(|rec| {
            let qdist = queue_positions.get(&rec.track_id).copied();
            let is_playing = playing_track_id == Some(rec.track_id.as_str());
            let p = compute_priority(PriorityInput {
                play_count_24h: rec.play_count_24h,
                last_played_at: rec.last_played_at,
                now,
                queue_distance: qdist,
                file_size_bytes: rec.file_size,
                is_playing,
            });
            let _ = store.update_priority(&rec.track_id, p);
            (p, rec)
        })
        .collect();

    // Sort ascending by priority (lowest value evicted first).
    scored.sort_by(|a, b| a.0.partial_cmp(&b.0).unwrap_or(std::cmp::Ordering::Equal));

    for (_score, rec) in scored {
        if total_bytes <= low_water {
            break;
        }
        if active_readers.get(&rec.track_id).copied().unwrap_or(0) > 0
            || playing_track_id == Some(rec.track_id.as_str())
        {
            continue;
        }
        storage.remove_file_quiet(Path::new(&rec.file_path));
        store.mark_status(&rec.track_id, CacheStatus::Evicted)?;
        total_bytes = total_bytes.saturating_sub(rec.file_size);
        report.capacity_evicted += 1;
        report.bytes_freed += rec.file_size;
    }

    Ok(report)
}
