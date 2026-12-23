use overtune_media_core::audio::mixer::{AudioMixer, DeckId};
use overtune_media_core::audio::ring_buffer::PcmRingBuffer;
use overtune_media_core::cache::manager::{CacheManager, Clock};
use overtune_media_core::cache::scheduler::{PrefetchScheduler, QueuedTrack};
use overtune_media_core::config::CacheConfig;
use overtune_media_core::flow::analyzer::analyze_pcm;
use overtune_media_core::flow::transition::{
    execute_equal_power_crossfade, plan_transition, TransitionStrategy,
};
use std::sync::atomic::{AtomicBool, AtomicI64, Ordering};
use std::sync::Arc;
use tempfile::TempDir;

struct MockClock {
    now: AtomicI64,
}

impl MockClock {
    fn new(start: i64) -> Arc<Self> {
        Arc::new(Self {
            now: AtomicI64::new(start),
        })
    }
    fn advance(&self, secs: i64) {
        self.now.fetch_add(secs, Ordering::SeqCst);
    }
}

impl Clock for MockClock {
    fn now_unix(&self) -> i64 {
        self.now.load(Ordering::SeqCst)
    }
}

#[test]
fn test_sixth_play_eligibility_and_sliding_24h_expiration() {
    let tmp = TempDir::new().unwrap();
    let clock = MockClock::new(1_700_000_000);
    let mgr = CacheManager::open_with_clock(
        tmp.path().join("cache"),
        tmp.path().join("cache.db"),
        CacheConfig::default(),
        clock.clone(),
    )
    .unwrap();

    // Accidental 5s skip does NOT count as a qualifying play.
    assert!(!mgr.record_play_progress("trk-1", 5_000, 180_000).unwrap());

    // Plays 1..5: qualifying (>=30s), still NOT eligible.
    for _ in 0..5 {
        clock.advance(60);
        assert!(!mgr.record_play_progress("trk-1", 35_000, 180_000).unwrap());
    }
    assert!(!mgr.is_eligible("trk-1").unwrap());

    // 6th qualifying play within rolling 24h -> eligible!
    clock.advance(60);
    assert!(mgr.record_play_progress("trk-1", 35_000, 180_000).unwrap());
    assert!(mgr.is_eligible("trk-1").unwrap());

    // Commit downloaded audio atomically.
    let payload = vec![0x42u8; 64 * 1024];
    let rec = mgr
        .commit_download("trk-1", "audio/webm", "yt:trk-1", 180_000, &payload, None)
        .unwrap();
    let initial_expiry = rec.cache_expires_at;

    // 12 hours later, playing from cache refreshes sliding 24h expiration.
    clock.advance(12 * 3600);
    let hit = mgr.acquire_cached_reader("trk-1").unwrap();
    assert!(hit.is_some());
    drop(hit);

    // 20 hours after that (32h total from initial, 20h from refresh): still valid!
    clock.advance(20 * 3600);
    let hit2 = mgr.acquire_cached_reader("trk-1").unwrap();
    assert!(hit2.is_some());
    assert!(initial_expiry < clock.now_unix()); // proved sliding refresh worked!
    drop(hit2);

    // 25 hours with no play -> expired!
    clock.advance(25 * 3600);
    let miss = mgr.acquire_cached_reader("trk-1").unwrap();
    assert!(miss.is_none());
}

#[test]
fn test_12_track_album_bounded_eviction_and_hysteresis() {
    let tmp = TempDir::new().unwrap();
    let clock = MockClock::new(1_700_000_000);
    let mut cfg = CacheConfig::default();
    cfg.max_cache_bytes = 500 * 1024; // 500 KB budget
    cfg.min_free_disk_bytes = 0; // allow test inside TempDir regardless of host disk
    cfg.eviction_high_water = 0.90;
    cfg.eviction_low_water = 0.75;

    let mgr = CacheManager::open_with_clock(
        tmp.path().join("cache"),
        tmp.path().join("cache.db"),
        cfg,
        clock.clone(),
    )
    .unwrap();

    // Simulate 12-track album where each track is 100 KB (>1.2 MB total > 500 KB cap).
    let chunk = vec![0x77u8; 100 * 1024];
    for i in 0..12 {
        let tid = format!("alb-trk-{i}");
        for _ in 0..6 {
            clock.advance(5);
            let _ = mgr.record_play_progress(&tid, 40_000, 180_000).unwrap();
        }
        mgr.commit_download(&tid, "audio/mp4", &tid, 180_000, &chunk, None)
            .unwrap();
    }

    let stats = mgr.stats().unwrap();
    assert!(
        stats.total_bytes <= 500 * 1024,
        "cache exceeded 500KB budget: {} bytes",
        stats.total_bytes
    );
    assert!(stats.evictions > 0, "expected capacity eviction on 12-track album");
}

#[test]
fn test_active_reader_protected_from_expiration_until_dropped() {
    let tmp = TempDir::new().unwrap();
    let clock = MockClock::new(1_700_000_000);
    let mut cfg = CacheConfig::default();
    cfg.min_free_disk_bytes = 0;
    let mgr = CacheManager::open_with_clock(
        tmp.path().join("cache"),
        tmp.path().join("cache.db"),
        cfg,
        clock.clone(),
    )
    .unwrap();

    let payload = vec![0x11u8; 32 * 1024];
    let rec = mgr
        .commit_download("active-1", "audio/webm", "yt", 120_000, &payload, None)
        .unwrap();
    let reader = mgr.acquire_cached_reader("active-1").unwrap().unwrap();
    assert!(std::path::Path::new(&reader.0).exists());

    // Advance past 24h while reader is still held open.
    clock.advance(25 * 3600);
    mgr.run_maintenance().unwrap();
    assert!(
        std::path::Path::new(&rec.file_path).exists(),
        "active reader file must not be deleted while open"
    );

    // Dropping reader triggers deferred deletion!
    drop(reader);
    assert!(
        !std::path::Path::new(&rec.file_path).exists(),
        "deferred delete should remove expired file on release"
    );
}

#[test]
fn test_corrupted_cache_file_is_rejected_and_duplicate_download_prevented() {
    let tmp = TempDir::new().unwrap();
    let clock = MockClock::new(1_700_000_000);
    let mut cfg = CacheConfig::default();
    cfg.min_free_disk_bytes = 0;
    let mgr = CacheManager::open_with_clock(
        tmp.path().join("cache"),
        tmp.path().join("cache.db"),
        cfg,
        clock,
    )
    .unwrap();

    assert!(mgr.try_begin_download("dup-1"));
    assert!(!mgr.try_begin_download("dup-1"), "duplicate download must be blocked");
    mgr.end_download("dup-1");

    let payload = vec![0x55u8; 16 * 1024];
    let rec = mgr
        .commit_download("corrupt-1", "audio/webm", "yt", 100_000, &payload, None)
        .unwrap();
    // Corrupt file on disk.
    std::fs::write(&rec.file_path, b"corrupted").unwrap();

    assert!(mgr.acquire_cached_reader("corrupt-1").unwrap().is_none());
    assert_eq!(mgr.stats().unwrap().verification_failures, 1);
}

#[test]
fn test_prefetch_scheduler_bounds_and_flow_mixer() {
    let tmp = TempDir::new().unwrap();
    let clock = MockClock::new(1_700_000_000);
    let mgr = CacheManager::open_with_clock(
        tmp.path().join("cache"),
        tmp.path().join("cache.db"),
        CacheConfig::default(),
        clock.clone(),
    )
    .unwrap();
    for tid in ["q1", "q2", "q3"] {
        for _ in 0..6 {
            clock.advance(5);
            let _ = mgr.record_play_progress(tid, 35_000, 180_000).unwrap();
        }
    }

    let sched = PrefetchScheduler::new(Arc::clone(&mgr));
    let selected = sched.on_queue_updated(
        Some("cur".into()),
        &[
            QueuedTrack { track_id: "q1".into(), is_local: false, cache_permitted: true },
            QueuedTrack { track_id: "q2".into(), is_local: false, cache_permitted: true },
            QueuedTrack { track_id: "q3".into(), is_local: false, cache_permitted: true },
        ],
    );
    assert_eq!(selected, vec!["q1", "q2"]);

    // Flow analysis + dual-deck equal-power crossfade.
    let pcm = vec![0.25f32; 48_000 * 2 * 2];
    let a1 = analyze_pcm(&pcm, 48_000, 2);
    let a2 = analyze_pcm(&pcm, 48_000, 2);
    let plan = plan_transition(&a1, &a2, 60);
    assert_eq!(plan.strategy, TransitionStrategy::FlowHarmonic);

    let r_a = Arc::new(PcmRingBuffer::new(4096));
    let r_b = Arc::new(PcmRingBuffer::new(4096));
    r_a.write(&vec![0.5f32; 2048]);
    r_b.write(&vec![0.5f32; 2048]);
    let mixer = AudioMixer::new(r_a, r_b, 2048);
    let cancelled = AtomicBool::new(false);
    execute_equal_power_crossfade(&mixer, DeckId::A, DeckId::B, &plan, &cancelled).unwrap();

    let mut out = vec![0.0f32; 512];
    let n = mixer.render_into(&mut out);
    assert_eq!(n, 512);
}
