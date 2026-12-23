use crate::cache::manager::CacheManager;
use std::collections::HashSet;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};

#[derive(Debug, Clone)]
pub struct QueuedTrack {
    pub track_id: String,
    pub is_local: bool,
    pub cache_permitted: bool,
}

/// Queue-aware prefetch scheduler that coordinates upcoming track prioritization,
/// bounded prefetch counts, and cancellation on queue mutations.
pub struct PrefetchScheduler {
    cache: Arc<CacheManager>,
    cancelled: Arc<AtomicBool>,
    pending_ids: Mutex<Vec<String>>,
    in_flight: Mutex<HashSet<String>>,
}

impl PrefetchScheduler {
    pub fn new(cache: Arc<CacheManager>) -> Self {
        Self {
            cache,
            cancelled: Arc::new(AtomicBool::new(false)),
            pending_ids: Mutex::new(Vec::new()),
            in_flight: Mutex::new(HashSet::new()),
        }
    }

    /// Updates upcoming queue context, cancels obsolete prefetch work,
    /// and selects up to `max_prefetch_tracks` eligible upcoming tracks.
    pub fn on_queue_updated(
        &self,
        playing_id: Option<String>,
        upcoming: &[QueuedTrack],
    ) -> Vec<String> {
        self.cancelled.store(true, Ordering::SeqCst);
        self.cancelled.store(false, Ordering::SeqCst);

        let upcoming_ids: Vec<String> = upcoming.iter().map(|t| t.track_id.clone()).collect();
        self.cache.set_queue_context(playing_id, &upcoming_ids);

        let max_prefetch = self.cache.config().max_prefetch_tracks;
        let mut selected = Vec::new();
        let in_flight = self.in_flight.lock().unwrap();

        for item in upcoming.iter() {
            if selected.len() >= max_prefetch {
                break;
            }
            if item.is_local || !item.cache_permitted {
                continue;
            }
            if in_flight.contains(&item.track_id) {
                continue;
            }
            if self.cache.is_eligible(&item.track_id).unwrap_or(false) {
                selected.push(item.track_id.clone());
            }
        }

        *self.pending_ids.lock().unwrap() = selected.clone();
        selected
    }

    pub fn pending(&self) -> Vec<String> {
        self.pending_ids.lock().unwrap().clone()
    }
}
