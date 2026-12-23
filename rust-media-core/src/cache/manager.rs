use crate::cache::eviction::run_two_stage_eviction;
use crate::cache::metadata::{CacheMetadataStore, CacheStatus, DownloadJobStatus, TrackCacheRecord};
use crate::cache::policy::{compute_priority, is_cache_eligible, is_qualifying_play, PriorityInput};
use crate::cache::storage::CacheStorage;
use crate::config::CacheConfig;
use crate::error::{MediaError, MediaErrorKind, Result};
use serde::{Deserialize, Serialize};
use std::collections::{HashMap, HashSet};
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex};
use std::time::{SystemTime, UNIX_EPOCH};

pub trait Clock: Send + Sync {
    fn now_unix(&self) -> i64;
}

pub struct SystemClock;

impl Clock for SystemClock {
    fn now_unix(&self) -> i64 {
        SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_secs() as i64)
            .unwrap_or(0)
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct CacheStatsSnapshot {
    pub total_bytes: u64,
    pub temp_bytes: u64,
    pub max_bytes: u64,
    pub entry_count: usize,
    pub utilization: f64,
    pub hits: u64,
    pub misses: u64,
    pub hit_ratio: f64,
    pub evictions: u64,
    pub expired_removed: u64,
    pub download_success: u64,
    pub download_failures: u64,
    pub verification_failures: u64,
}

struct ManagerState {
    active_readers: HashMap<String, usize>,
    deferred_deletes: HashSet<String>,
    in_flight: HashSet<String>,
    queue_positions: HashMap<String, usize>,
    playing_track_id: Option<String>,
    hits: u64,
    misses: u64,
    evictions: u64,
    expired_removed: u64,
    download_success: u64,
    download_failures: u64,
    verification_failures: u64,
}

pub struct ActiveReaderGuard {
    track_id: String,
    manager: Arc<CacheManager>,
}

impl Drop for ActiveReaderGuard {
    fn drop(&mut self) {
        self.manager.release_reader(&self.track_id);
    }
}

pub struct CacheManager {
    store: CacheMetadataStore,
    storage: CacheStorage,
    cfg: Mutex<CacheConfig>,
    clock: Arc<dyn Clock>,
    state: Mutex<ManagerState>,
    seq: AtomicU64,
}

impl CacheManager {
    pub fn open(cache_dir: PathBuf, db_path: PathBuf, cfg: CacheConfig) -> Result<Arc<Self>> {
        Self::open_with_clock(cache_dir, db_path, cfg, Arc::new(SystemClock))
    }

    pub fn open_with_clock(
        cache_dir: PathBuf,
        db_path: PathBuf,
        cfg: CacheConfig,
        clock: Arc<dyn Clock>,
    ) -> Result<Arc<Self>> {
        let store = CacheMetadataStore::open(&db_path)?;
        let storage = CacheStorage::new(cache_dir)?;
        storage.cleanup_orphaned_temps();

        let mgr = Arc::new(Self {
            store,
            storage,
            cfg: Mutex::new(cfg),
            clock,
            state: Mutex::new(ManagerState {
                active_readers: HashMap::new(),
                deferred_deletes: HashSet::new(),
                in_flight: HashSet::new(),
                queue_positions: HashMap::new(),
                playing_track_id: None,
                hits: 0,
                misses: 0,
                evictions: 0,
                expired_removed: 0,
                download_success: 0,
                download_failures: 0,
                verification_failures: 0,
            }),
            seq: AtomicU64::new(1),
        });

        let _ = mgr.run_maintenance();
        Ok(mgr)
    }

    pub fn configure(&self, cfg: CacheConfig) {
        *self.cfg.lock().unwrap() = cfg;
    }

    pub fn config(&self) -> CacheConfig {
        self.cfg.lock().unwrap().clone()
    }

    pub fn set_queue_context(&self, playing: Option<String>, upcoming_ids: &[String]) {
        let mut st = self.state.lock().unwrap();
        st.playing_track_id = playing;
        st.queue_positions.clear();
        for (idx, id) in upcoming_ids.iter().enumerate() {
            st.queue_positions.entry(id.clone()).or_insert(idx);
        }
    }

    /// Records a playback session progress; if it meets the qualifying threshold
    /// (30s or 50% of duration), appends a play event and evaluates >5 plays/24h eligibility.
    /// Returns `true` if the track is now eligible for caching.
    pub fn record_play_progress(
        &self,
        track_id: &str,
        played_ms: i64,
        duration_ms: i64,
    ) -> Result<bool> {
        let cfg = self.config();
        if !is_qualifying_play(played_ms, duration_ms, &cfg) {
            return Ok(false);
        }

        let now = self.clock.now_unix();
        let count = self.store.record_play_event(
            track_id,
            now,
            played_ms,
            cfg.eligibility_window_secs,
        )?;
        let eligible = is_cache_eligible(count, &cfg);

        if let Some(mut rec) = self.store.get_record(track_id)? {
            rec.play_count_24h = count;
            rec.last_played_at = now;
            if rec.cache_status == CacheStatus::Ready && rec.cache_expires_at > now {
                rec.cache_expires_at = now + cfg.expiration_secs;
            } else if eligible && rec.cache_status != CacheStatus::Ready {
                rec.cache_status = CacheStatus::Eligible;
            }
            self.store.upsert_record(&rec)?;
        } else if eligible {
            self.store.upsert_record(&TrackCacheRecord {
                track_id: track_id.to_string(),
                file_path: String::new(),
                file_size: 0,
                play_count_24h: count,
                last_played_at: now,
                cache_expires_at: 0,
                cache_status: CacheStatus::Eligible,
                priority_score: 1.0,
                last_accessed_at: now,
                created_at: now,
                content_hash: String::new(),
                source_identifier: String::new(),
                format: String::new(),
                duration_ms,
            })?;
        }

        Ok(eligible)
    }

    pub fn is_eligible(&self, track_id: &str) -> Result<bool> {
        let cfg = self.config();
        let now = self.clock.now_unix();
        let count = self
            .store
            .count_recent_plays(track_id, now - cfg.eligibility_window_secs)?;
        Ok(is_cache_eligible(count, &cfg))
    }

    /// Checks whether a valid, non-expired, integrity-verified cached file exists.
    /// On hit: increments hit count, refreshes sliding 24h expiration, and acquires an ActiveReaderGuard.
    pub fn acquire_cached_reader(
        self: &Arc<Self>,
        track_id: &str,
    ) -> Result<Option<(PathBuf, ActiveReaderGuard)>> {
        let cfg = self.config();
        let now = self.clock.now_unix();
        let Some(rec) = self.store.get_record(track_id)? else {
            self.state.lock().unwrap().misses += 1;
            return Ok(None);
        };

        if rec.cache_status != CacheStatus::Ready || rec.cache_expires_at <= now {
            if rec.cache_status == CacheStatus::Ready && rec.cache_expires_at <= now {
                let _ = self.run_maintenance();
            }
            self.state.lock().unwrap().misses += 1;
            return Ok(None);
        }

        let path = PathBuf::from(&rec.file_path);
        if !self.storage.verify_file(&path, rec.file_size, &rec.content_hash) {
            self.storage.remove_file_quiet(&path);
            let _ = self.store.mark_status(track_id, CacheStatus::Corrupted);
            let mut st = self.state.lock().unwrap();
            st.verification_failures += 1;
            st.misses += 1;
            return Ok(None);
        }

        // Sliding 24-hour expiration reset on qualifying cached playback.
        self.store
            .refresh_expiration(track_id, now, now + cfg.expiration_secs)?;

        let mut st = self.state.lock().unwrap();
        st.hits += 1;
        *st.active_readers.entry(track_id.to_string()).or_insert(0) += 1;

        Ok(Some((
            path,
            ActiveReaderGuard {
                track_id: track_id.to_string(),
                manager: Arc::clone(self),
            },
        )))
    }

    /// Marks an in-flight download to prevent duplicate concurrent downloads for the same track.
    pub fn try_begin_download(&self, track_id: &str) -> bool {
        let mut st = self.state.lock().unwrap();
        if st.in_flight.len() >= self.config().max_concurrent_downloads {
            return false;
        }
        st.in_flight.insert(track_id.to_string())
    }

    pub fn end_download(&self, track_id: &str) {
        self.state.lock().unwrap().in_flight.remove(track_id);
    }

    /// Stores a completed download atomically, enforcing disk reserve and storage limits.
    pub fn commit_download(
        &self,
        track_id: &str,
        format: &str,
        source_identifier: &str,
        duration_ms: i64,
        data: &[u8],
        expected_size: Option<u64>,
    ) -> Result<TrackCacheRecord> {
        let cfg = self.config();
        let now = self.clock.now_unix();
        let payload_len = data.len() as u64;

        // Enforce minimum free disk reserve (e.g. 2 GB) before writing.
        let avail = self.storage.available_disk_bytes();
        if avail.saturating_sub(payload_len) < cfg.min_free_disk_bytes {
            self.state.lock().unwrap().download_failures += 1;
            return Err(MediaError::new(
                MediaErrorKind::DiskFull,
                "insufficient free disk space below minimum reserve",
                false,
            ));
        }

        if payload_len > cfg.max_cache_bytes {
            self.state.lock().unwrap().download_failures += 1;
            return Err(MediaError::new(
                MediaErrorKind::DiskFull,
                "track exceeds maximum cache budget",
                false,
            ));
        }

        let seq = self.seq.fetch_add(1, Ordering::Relaxed);
        let (final_path, file_size, hash) = match self
            .storage
            .write_atomic_verified(track_id, format, data, expected_size, seq)
        {
            Ok(res) => res,
            Err(e) => {
                let mut st = self.state.lock().unwrap();
                st.download_failures += 1;
                if e.kind == MediaErrorKind::CorruptedCache {
                    st.verification_failures += 1;
                }
                let _ = self.store.record_download_job(
                    track_id,
                    DownloadJobStatus::Failed,
                    0,
                    now,
                    now,
                    &e.message,
                );
                return Err(e);
            }
        };

        let count = self
            .store
            .count_recent_plays(track_id, now - cfg.eligibility_window_secs)?;
        let st_guard = self.state.lock().unwrap();
        let qdist = st_guard.queue_positions.get(track_id).copied();
        let is_playing = st_guard.playing_track_id.as_deref() == Some(track_id);
        drop(st_guard);

        let priority = compute_priority(PriorityInput {
            play_count_24h: count,
            last_played_at: now,
            now,
            queue_distance: qdist,
            file_size_bytes: file_size,
            is_playing,
        });

        let rec = TrackCacheRecord {
            track_id: track_id.to_string(),
            file_path: final_path.to_string_lossy().into_owned(),
            file_size,
            play_count_24h: count,
            last_played_at: now,
            cache_expires_at: now + cfg.expiration_secs,
            cache_status: CacheStatus::Ready,
            priority_score: priority,
            last_accessed_at: now,
            created_at: now,
            content_hash: hash,
            source_identifier: source_identifier.to_string(),
            format: format.to_string(),
            duration_ms,
        };
        self.store.upsert_record(&rec)?;
        self.store.record_download_job(
            track_id,
            DownloadJobStatus::Completed,
            0,
            now,
            now,
            "",
        )?;
        self.state.lock().unwrap().download_success += 1;

        let _ = self.run_maintenance();
        Ok(rec)
    }

    pub fn run_maintenance(&self) -> Result<()> {
        let cfg = self.config();
        let now = self.clock.now_unix();
        let mut st = self.state.lock().unwrap();
        let active = st.active_readers.clone();
        let queue = st.queue_positions.clone();
        let playing = st.playing_track_id.clone();
        let mut deferred = std::mem::take(&mut st.deferred_deletes);
        drop(st);

        let report = run_two_stage_eviction(
            &self.store,
            &self.storage,
            &cfg,
            now,
            &active,
            &mut deferred,
            &queue,
            playing.as_deref(),
        )?;

        let _ = self
            .store
            .prune_old_play_events(now - cfg.eligibility_window_secs * 2);

        let mut st = self.state.lock().unwrap();
        st.deferred_deletes.extend(deferred);
        st.expired_removed += report.expired_removed;
        st.evictions += report.capacity_evicted;
        Ok(())
    }

    fn release_reader(&self, track_id: &str) {
        let mut should_delete = false;
        {
            let mut st = self.state.lock().unwrap();
            if let Some(cnt) = st.active_readers.get_mut(track_id) {
                *cnt = cnt.saturating_sub(1);
                if *cnt == 0 {
                    st.active_readers.remove(track_id);
                    if st.deferred_deletes.remove(track_id) {
                        should_delete = true;
                    }
                }
            }
        }
        if should_delete {
            if let Ok(Some(rec)) = self.store.get_record(track_id) {
                self.storage.remove_file_quiet(Path::new(&rec.file_path));
                let _ = self.store.mark_status(track_id, CacheStatus::Expired);
                self.state.lock().unwrap().expired_removed += 1;
            }
        }
    }

    pub fn clear_all(&self) -> Result<()> {
        let paths = self.store.clear_all_ready()?;
        for p in paths {
            self.storage.remove_file_quiet(Path::new(&p));
        }
        Ok(())
    }

    pub fn stats(&self) -> Result<CacheStatsSnapshot> {
        let cfg = self.config();
        let ready = self.store.list_ready_records()?;
        let total_bytes: u64 = ready.iter().map(|r| r.file_size).sum();
        let temp_bytes = self.storage.temp_bytes_used();
        let st = self.state.lock().unwrap();
        let total_reqs = st.hits + st.misses;
        let hit_ratio = if total_reqs > 0 {
            st.hits as f64 / total_reqs as f64
        } else {
            0.0
        };
        let utilization = if cfg.max_cache_bytes > 0 {
            (total_bytes + temp_bytes) as f64 / cfg.max_cache_bytes as f64
        } else {
            0.0
        };
        Ok(CacheStatsSnapshot {
            total_bytes,
            temp_bytes,
            max_bytes: cfg.max_cache_bytes,
            entry_count: ready.len(),
            utilization,
            hits: st.hits,
            misses: st.misses,
            hit_ratio,
            evictions: st.evictions,
            expired_removed: st.expired_removed,
            download_success: st.download_success,
            download_failures: st.download_failures,
            verification_failures: st.verification_failures,
        })
    }
}
