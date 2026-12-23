use crate::telemetry::TelemetryCollector;
use reqwest::blocking::Client;
use reqwest::header::{HeaderMap, HeaderName, HeaderValue, RANGE};
use reqwest::StatusCode;
use std::collections::{HashMap, VecDeque};
use std::io::{self, Read};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Condvar, Mutex, OnceLock};
use std::thread::{self, JoinHandle};
use std::time::{Duration, Instant};

const ENCODED_RING_CAP: usize = 2 * 1024 * 1024; // 2 MB bounded buffer
const INITIAL_CHUNK_BYTES: usize = 128 * 1024;
const MIN_CHUNK_BYTES: usize = 64 * 1024;
const MAX_CHUNK_BYTES: usize = 1024 * 1024;

fn shared_http_client() -> &'static Client {
    static CLIENT: OnceLock<Client> = OnceLock::new();
    CLIENT.get_or_init(|| {
        Client::builder()
            .pool_max_idle_per_host(8)
            .pool_idle_timeout(Duration::from_secs(90))
            .connect_timeout(Duration::from_secs(5))
            .tcp_keepalive(Duration::from_secs(30))
            .build()
            .expect("reqwest blocking client")
    })
}

struct RingState {
    buf: VecDeque<u8>,
    eof: bool,
    err: Option<String>,
}

pub struct ProgressiveHttpReader {
    shared: Arc<(Mutex<RingState>, Condvar)>,
    cancelled: Arc<AtomicBool>,
    handle: Option<JoinHandle<()>>,
}

impl ProgressiveHttpReader {
    pub fn new(
        url: String,
        headers: HashMap<String, String>,
        telemetry: Option<Arc<TelemetryCollector>>,
        tee_cache_limit: Option<usize>,
        on_tee_complete: Option<Box<dyn FnOnce(Vec<u8>) + Send>>,
    ) -> Self {
        let shared = Arc::new((
            Mutex::new(RingState {
                buf: VecDeque::with_capacity(INITIAL_CHUNK_BYTES),
                eof: false,
                err: None,
            }),
            Condvar::new(),
        ));
        let cancelled = Arc::new(AtomicBool::new(false));

        let s2 = Arc::clone(&shared);
        let c2 = Arc::clone(&cancelled);
        let handle = thread::Builder::new()
            .name("overtune-net-prefetch".into())
            .spawn(move || {
                prefetch_loop(
                    url,
                    headers,
                    s2,
                    c2,
                    telemetry,
                    tee_cache_limit,
                    on_tee_complete,
                );
            })
            .ok();

        Self {
            shared,
            cancelled,
            handle,
        }
    }

    pub fn cancel(&self) {
        self.cancelled.store(true, Ordering::SeqCst);
        self.shared.1.notify_all();
    }

    pub fn read(&mut self, out: &mut [u8]) -> io::Result<usize> {
        if out.is_empty() {
            return Ok(0);
        }
        let (lock, cv) = &*self.shared;
        let mut st = lock.lock().unwrap();
        while st.buf.is_empty() && !st.eof && st.err.is_none() && !self.cancelled.load(Ordering::Relaxed) {
            st = cv.wait(st).unwrap();
        }
        if !st.buf.is_empty() {
            let n = out.len().min(st.buf.len());
            for (dst, src) in out[..n].iter_mut().zip(st.buf.drain(..n)) {
                *dst = src;
            }
            cv.notify_all();
            return Ok(n);
        }
        if let Some(ref e) = st.err {
            return Err(io::Error::new(io::ErrorKind::Other, e.clone()));
        }
        Ok(0)
    }
}

impl Drop for ProgressiveHttpReader {
    fn drop(&mut self) {
        self.cancel();
        if let Some(h) = self.handle.take() {
            let _ = h.join();
        }
    }
}

fn push_bytes(
    shared: &(Mutex<RingState>, Condvar),
    cancelled: &AtomicBool,
    telemetry: Option<&TelemetryCollector>,
    data: &[u8],
) -> bool {
    let (lock, cv) = shared;
    let mut offset = 0;
    while offset < data.len() {
        let mut st = lock.lock().unwrap();
        while st.buf.len() >= ENCODED_RING_CAP && !cancelled.load(Ordering::Relaxed) {
            st = cv.wait(st).unwrap();
        }
        if cancelled.load(Ordering::Relaxed) {
            return false;
        }
        let free = ENCODED_RING_CAP - st.buf.len();
        let n = free.min(data.len() - offset);
        st.buf.extend(&data[offset..offset + n]);
        if let Some(t) = telemetry {
            t.record_encoded_buffer(st.buf.len(), ENCODED_RING_CAP);
        }
        cv.notify_all();
        offset += n;
    }
    true
}

fn prefetch_loop(
    url: String,
    headers: HashMap<String, String>,
    shared: Arc<(Mutex<RingState>, Condvar)>,
    cancelled: Arc<AtomicBool>,
    telemetry: Option<Arc<TelemetryCollector>>,
    tee_cache_limit: Option<usize>,
    on_tee_complete: Option<Box<dyn FnOnce(Vec<u8>) + Send>>,
) {
    let client = shared_http_client();
    let mut hdr_map = HeaderMap::new();
    for (k, v) in &headers {
        if let (Ok(name), Ok(val)) = (
            HeaderName::from_bytes(k.as_bytes()),
            HeaderValue::from_str(v),
        ) {
            hdr_map.insert(name, val);
        }
    }

    let mut offset: u64 = 0;
    let mut total_size: Option<u64> = None;
    let mut chunk_size: usize = INITIAL_CHUNK_BYTES;
    let mut no_range = false;
    let mut scratch = vec![0u8; 64 * 1024];
    let mut tee_buf: Option<Vec<u8>> = tee_cache_limit.map(|_| Vec::new());
    let mut tee_overflow = false;

    loop {
        if cancelled.load(Ordering::Relaxed) {
            break;
        }
        if let Some(tot) = total_size {
            if offset >= tot {
                break;
            }
        }

        // Wait until ring buffer has at least MIN_CHUNK_BYTES free.
        {
            let (lock, cv) = &*shared;
            let mut st = lock.lock().unwrap();
            while ENCODED_RING_CAP.saturating_sub(st.buf.len()) < MIN_CHUNK_BYTES
                && !cancelled.load(Ordering::Relaxed)
            {
                st = cv.wait(st).unwrap();
            }
            if cancelled.load(Ordering::Relaxed) {
                break;
            }
        }

        let mut succeeded = false;
        let mut last_err = String::new();
        for attempt in 0..3u32 {
            if cancelled.load(Ordering::Relaxed) {
                break;
            }
            let req_start = Instant::now();
            let mut req = client.get(&url).headers(hdr_map.clone());
            if !no_range {
                let end = match total_size {
                    Some(tot) => (offset + chunk_size as u64 - 1).min(tot.saturating_sub(1)),
                    None => offset + chunk_size as u64 - 1,
                };
                req = req.header(RANGE, format!("bytes={offset}-{end}"));
            }

            match req.send() {
                Ok(mut resp) => {
                    let ttfb_ms = req_start.elapsed().as_secs_f64() * 1000.0;
                    let status = resp.status();
                    if status == StatusCode::RANGE_NOT_SATISFIABLE {
                        succeeded = true;
                        total_size = Some(offset);
                        break;
                    }
                    if status == StatusCode::FORBIDDEN && !no_range {
                        no_range = true;
                        continue;
                    }
                    if status == StatusCode::OK {
                        // Progressive HTTP without Range: read sequentially into bounded ring.
                        let mut skipped = 0u64;
                        let mut stream_bytes = 0u64;
                        let mut stream_err = None;
                        loop {
                            if cancelled.load(Ordering::Relaxed) {
                                break;
                            }
                            match resp.read(&mut scratch) {
                                Ok(0) => break,
                                Ok(n) => {
                                    let mut slice = &scratch[..n];
                                    if skipped < offset {
                                        let need = (offset - skipped) as usize;
                                        if n <= need {
                                            skipped += n as u64;
                                            continue;
                                        }
                                        slice = &slice[need..];
                                        skipped = offset;
                                    }
                                    stream_bytes += slice.len() as u64;
                                    if let (Some(limit), Some(ref mut tb)) = (tee_cache_limit, tee_buf.as_mut()) {
                                        if !tee_overflow {
                                            if tb.len() + slice.len() <= limit {
                                                tb.extend_from_slice(slice);
                                            } else {
                                                tee_overflow = true;
                                                tb.clear();
                                            }
                                        }
                                    }
                                    if !push_bytes(&shared, &cancelled, telemetry.as_deref(), slice) {
                                        break;
                                    }
                                }
                                Err(e) => {
                                    stream_err = Some(e.to_string());
                                    break;
                                }
                            }
                        }
                        if let Some(err_str) = stream_err {
                            last_err = err_str;
                            offset += stream_bytes;
                            if let Some(ref t) = telemetry {
                                t.record_retry();
                            }
                            thread::sleep(Duration::from_millis(150 * (attempt as u64 + 1)));
                            continue;
                        }
                        let bps = stream_bytes as f64 / req_start.elapsed().as_secs_f64().max(0.001);
                        if let Some(ref t) = telemetry {
                            t.record_ttfb(ttfb_ms, bps);
                        }
                        offset += stream_bytes;
                        total_size = Some(offset);
                        succeeded = true;
                        break;
                    }
                    if status != StatusCode::PARTIAL_CONTENT {
                        last_err = format!("HTTP {} from media source", status.as_u16());
                        if status.is_server_error() || status == StatusCode::TOO_MANY_REQUESTS {
                            if let Some(ref t) = telemetry {
                                t.record_retry();
                            }
                            thread::sleep(Duration::from_millis(150 * (attempt as u64 + 1)));
                            continue;
                        }
                        break;
                    }

                    if let Some(cr) = resp.headers().get("content-range").and_then(|v| v.to_str().ok()) {
                        if let Some(tot_str) = cr.split('/').nth(1) {
                            if let Ok(tot) = tot_str.parse::<u64>() {
                                total_size = Some(tot);
                            }
                        }
                    }

                    let mut chunk_bytes = 0u64;
                    let mut read_failed = false;
                    loop {
                        if cancelled.load(Ordering::Relaxed) {
                            break;
                        }
                        match resp.read(&mut scratch) {
                            Ok(0) => break,
                            Ok(n) => {
                                chunk_bytes += n as u64;
                                if let (Some(limit), Some(ref mut tb)) = (tee_cache_limit, tee_buf.as_mut()) {
                                    if !tee_overflow {
                                        if tb.len() + n <= limit {
                                            tb.extend_from_slice(&scratch[..n]);
                                        } else {
                                            tee_overflow = true;
                                            tb.clear();
                                        }
                                    }
                                }
                                if !push_bytes(&shared, &cancelled, telemetry.as_deref(), &scratch[..n]) {
                                    break;
                                }
                            }
                            Err(e) => {
                                last_err = e.to_string();
                                read_failed = true;
                                break;
                            }
                        }
                    }
                    if read_failed {
                        chunk_size = MIN_CHUNK_BYTES;
                        if let Some(ref t) = telemetry {
                            t.record_retry();
                        }
                        continue;
                    }

                    let bps = chunk_bytes as f64 / req_start.elapsed().as_secs_f64().max(0.001);
                    if let Some(ref t) = telemetry {
                        t.record_ttfb(ttfb_ms, bps);
                    }
                    if bps >= 2.0 * 1024.0 * 1024.0 && chunk_size < MAX_CHUNK_BYTES {
                        chunk_size = (chunk_size * 2).min(MAX_CHUNK_BYTES);
                    } else if bps > 0.0 && bps < 256.0 * 1024.0 && chunk_size > MIN_CHUNK_BYTES {
                        chunk_size = (chunk_size / 2).max(MIN_CHUNK_BYTES);
                    }
                    if chunk_bytes == 0 {
                        total_size = Some(offset);
                    } else {
                        offset += chunk_bytes;
                    }
                    succeeded = true;
                    break;
                }
                Err(e) => {
                    last_err = e.to_string();
                    chunk_size = MIN_CHUNK_BYTES;
                    if let Some(ref t) = telemetry {
                        t.record_retry();
                    }
                    thread::sleep(Duration::from_millis(150 * (attempt as u64 + 1)));
                }
            }
        }

        if !succeeded {
            let mut st = shared.0.lock().unwrap();
            st.err = Some(if last_err.is_empty() {
                "stream prefetch failed".to_string()
            } else {
                last_err
            });
            shared.1.notify_all();
            return;
        }
    }

    if !cancelled.load(Ordering::Relaxed) && !tee_overflow {
        if let (Some(cb), Some(data)) = (on_tee_complete, tee_buf) {
            if !data.is_empty() {
                cb(data);
            }
        }
    }
    let mut st = shared.0.lock().unwrap();
    st.eof = true;
    shared.1.notify_all();
}
