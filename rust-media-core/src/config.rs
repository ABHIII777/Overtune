use serde::{Deserialize, Serialize};
use std::path::PathBuf;

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct CacheConfig {
    /// Maximum persistent audio cache budget in bytes (default: 1 GB).
    pub max_cache_bytes: u64,
    /// Minimum free disk reserve to preserve before caching (default: 2 GB).
    pub min_free_disk_bytes: u64,
    /// Sliding cache expiration window in seconds (default: 24 hours).
    pub expiration_secs: i64,
    /// Rolling window for eligibility play counting (default: 24 hours).
    pub eligibility_window_secs: i64,
    /// Minimum qualifying plays within rolling window to trigger caching (default: 6 = >5 plays).
    pub eligibility_threshold: u32,
    /// Minimum playback duration in ms to count as a qualifying play (default: 30_000 ms).
    pub min_qualifying_play_ms: i64,
    /// Minimum fraction of track duration for short tracks (default: 0.50).
    pub min_qualifying_fraction: f64,
    /// Hysteresis high-water mark to trigger capacity eviction (default: 0.90).
    pub eviction_high_water: f64,
    /// Hysteresis low-water mark to stop capacity eviction (default: 0.75).
    pub eviction_low_water: f64,
    /// Maximum concurrent background cache downloads (default: 2).
    pub max_concurrent_downloads: usize,
    /// Maximum upcoming tracks to prefetch (default: 2).
    pub max_prefetch_tracks: usize,
    /// Maximum concurrent FFmpeg decoder processes (default: 2).
    pub max_active_decoders: usize,
}

impl Default for CacheConfig {
    fn default() -> Self {
        Self {
            max_cache_bytes: 1024 * 1024 * 1024,        // 1 GB
            min_free_disk_bytes: 2 * 1024 * 1024 * 1024, // 2 GB
            expiration_secs: 24 * 60 * 60,               // 24 hours
            eligibility_window_secs: 24 * 60 * 60,       // 24 hours
            eligibility_threshold: 6,                    // > 5 plays
            min_qualifying_play_ms: 30_000,              // 30s
            min_qualifying_fraction: 0.50,               // 50% for short tracks
            eviction_high_water: 0.90,
            eviction_low_water: 0.75,
            max_concurrent_downloads: 2,
            max_prefetch_tracks: 2,
            max_active_decoders: 2,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct MediaCoreConfig {
    pub cache_dir: PathBuf,
    pub db_path: PathBuf,
    #[serde(default = "default_ffmpeg")]
    pub ffmpeg_path: String,
    #[serde(default)]
    pub cache: CacheConfig,
}

fn default_ffmpeg() -> String {
    "ffmpeg".to_string()
}
