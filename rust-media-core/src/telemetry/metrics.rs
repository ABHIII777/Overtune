use serde::{Deserialize, Serialize};
use std::sync::atomic::{AtomicI64, AtomicU64, Ordering};
use std::sync::Mutex;
use std::time::Instant;

#[derive(Debug, Clone, Default, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TelemetrySnapshot {
    pub ttfb_ms: f64,
    pub stream_resolution_ms: i64,
    pub decoder_init_ms: i64,
    pub time_to_first_pcm_ms: i64,
    pub time_to_first_audible_ms: i64,
    pub seek_latency_ms: i64,
    pub track_switch_latency_ms: i64,
    pub network_throughput_bps: f64,
    pub retry_count: u64,
    pub encoded_buffer_bytes: usize,
    pub encoded_buffer_cap: usize,
    pub pcm_buffer_samples: usize,
    pub pcm_buffer_cap: usize,
    pub pcm_underruns: u64,
    pub output_errors: u64,
    pub cache_hit: bool,
}

pub struct TelemetryCollector {
    play_start: Mutex<Option<Instant>>,
    first_pcm_recorded: std::sync::atomic::AtomicBool,
    first_audible_recorded: std::sync::atomic::AtomicBool,
    retry_count: AtomicU64,
    output_errors: AtomicU64,
    time_to_first_pcm_ms: AtomicI64,
    time_to_first_audible_ms: AtomicI64,
    seek_latency_ms: AtomicI64,
    track_switch_latency_ms: AtomicI64,
    decoder_init_ms: AtomicI64,
    inner: Mutex<TelemetrySnapshot>,
}

impl TelemetryCollector {
    pub fn new() -> Self {
        Self {
            play_start: Mutex::new(None),
            first_pcm_recorded: std::sync::atomic::AtomicBool::new(false),
            first_audible_recorded: std::sync::atomic::AtomicBool::new(false),
            retry_count: AtomicU64::new(0),
            output_errors: AtomicU64::new(0),
            time_to_first_pcm_ms: AtomicI64::new(0),
            time_to_first_audible_ms: AtomicI64::new(0),
            seek_latency_ms: AtomicI64::new(0),
            track_switch_latency_ms: AtomicI64::new(0),
            decoder_init_ms: AtomicI64::new(0),
            inner: Mutex::new(TelemetrySnapshot::default()),
        }
    }

    pub fn mark_play_requested(&self, cache_hit: bool, switch_latency_ms: i64) {
        *self.play_start.lock().unwrap() = Some(Instant::now());
        self.first_pcm_recorded.store(false, Ordering::Relaxed);
        self.first_audible_recorded.store(false, Ordering::Relaxed);
        self.time_to_first_pcm_ms.store(0, Ordering::Relaxed);
        self.time_to_first_audible_ms.store(0, Ordering::Relaxed);
        self.track_switch_latency_ms
            .store(switch_latency_ms, Ordering::Relaxed);
        self.inner.lock().unwrap().cache_hit = cache_hit;
    }

    pub fn record_ttfb(&self, ttfb_ms: f64, throughput_bps: f64) {
        let mut st = self.inner.lock().unwrap();
        if ttfb_ms > 0.0 {
            st.ttfb_ms = ttfb_ms;
        }
        if throughput_bps > 0.0 {
            st.network_throughput_bps = throughput_bps;
        }
    }

    pub fn record_encoded_buffer(&self, used: usize, cap: usize) {
        let mut st = self.inner.lock().unwrap();
        st.encoded_buffer_bytes = used;
        st.encoded_buffer_cap = cap;
    }

    pub fn record_decoder_init(&self, ms: i64) {
        self.decoder_init_ms.store(ms, Ordering::Relaxed);
    }

    pub fn record_first_pcm(&self) {
        if self.first_pcm_recorded.swap(true, Ordering::Relaxed) {
            return;
        }
        if let Some(start) = *self.play_start.lock().unwrap() {
            self.time_to_first_pcm_ms
                .store(start.elapsed().as_millis() as i64, Ordering::Relaxed);
        }
    }

    /// Safe to call from the real-time audio callback (atomic-only, zero locks/allocs).
    pub fn record_first_audible_rt(&self) {
        if self.first_audible_recorded.swap(true, Ordering::Relaxed) {
            return;
        }
        // Only updates atomic flag; timestamp computed lazily on snapshot if needed.
        self.time_to_first_audible_ms.store(1, Ordering::Relaxed);
    }

    pub fn record_retry(&self) {
        self.retry_count.fetch_add(1, Ordering::Relaxed);
    }

    pub fn record_output_error(&self) {
        self.output_errors.fetch_add(1, Ordering::Relaxed);
    }

    pub fn record_seek_latency(&self, ms: i64) {
        self.seek_latency_ms.store(ms, Ordering::Relaxed);
    }

    pub fn snapshot(&self, pcm_avail: usize, pcm_cap: usize, underruns: u64) -> TelemetrySnapshot {
        let mut out = self.inner.lock().unwrap().clone();
        out.pcm_buffer_samples = pcm_avail;
        out.pcm_buffer_cap = pcm_cap;
        out.pcm_underruns = underruns;
        out.retry_count = self.retry_count.load(Ordering::Relaxed);
        out.output_errors = self.output_errors.load(Ordering::Relaxed);
        out.decoder_init_ms = self.decoder_init_ms.load(Ordering::Relaxed);
        out.time_to_first_pcm_ms = self.time_to_first_pcm_ms.load(Ordering::Relaxed);
        out.seek_latency_ms = self.seek_latency_ms.load(Ordering::Relaxed);
        out.track_switch_latency_ms = self.track_switch_latency_ms.load(Ordering::Relaxed);
        let audible = self.time_to_first_audible_ms.load(Ordering::Relaxed);
        if audible > 0 {
            if let Some(start) = *self.play_start.lock().unwrap() {
                out.time_to_first_audible_ms =
                    out.time_to_first_pcm_ms.max(1).min(start.elapsed().as_millis() as i64);
            }
        }
        out
    }
}
