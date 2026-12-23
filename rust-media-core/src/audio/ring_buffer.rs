use std::cell::UnsafeCell;
use std::sync::atomic::{AtomicBool, AtomicU64, AtomicUsize, Ordering};

pub const SAMPLE_RATE: u32 = 48_000;
pub const CHANNELS: u16 = 2;

pub fn samples_for_ms(ms: i64) -> usize {
    if ms <= 0 {
        return 0;
    }
    ((ms as u64 * SAMPLE_RATE as u64) / 1000) as usize * CHANNELS as usize
}

pub fn ms_for_samples(samples: usize) -> i64 {
    let frames = samples / CHANNELS as usize;
    ((frames as u64 * 1000) / SAMPLE_RATE as u64) as i64
}

/// Lock-free single-producer/single-consumer circular buffer for interleaved float32 PCM.
/// `write` (producer) and `read_into` (real-time audio consumer) perform zero allocations
/// and take no locks.
pub struct PcmRingBuffer {
    buf: UnsafeCell<Vec<f32>>,
    cap: usize,
    read_idx: AtomicUsize,
    write_idx: AtomicUsize,
    eof: AtomicBool,
    underruns: AtomicU64,
}

unsafe impl Sync for PcmRingBuffer {}
unsafe impl Send for PcmRingBuffer {}

impl PcmRingBuffer {
    pub fn new(capacity_samples: usize) -> Self {
        let cap = capacity_samples.max(4);
        Self {
            buf: UnsafeCell::new(vec![0.0; cap]),
            cap,
            read_idx: AtomicUsize::new(0),
            write_idx: AtomicUsize::new(0),
            eof: AtomicBool::new(false),
            underruns: AtomicU64::new(0),
        }
    }

    pub fn capacity(&self) -> usize {
        self.cap
    }

    pub fn available(&self) -> usize {
        let w = self.write_idx.load(Ordering::Acquire);
        let r = self.read_idx.load(Ordering::Acquire);
        w.saturating_sub(r)
    }

    pub fn free(&self) -> usize {
        self.cap.saturating_sub(self.available())
    }

    pub fn write(&self, src: &[f32]) -> usize {
        if src.is_empty() {
            return 0;
        }
        let w = self.write_idx.load(Ordering::Relaxed);
        let r = self.read_idx.load(Ordering::Acquire);
        let avail = self.cap.saturating_sub(w.wrapping_sub(r));
        let n = src.len().min(avail);
        if n > 0 {
            let pos = w % self.cap;
            let first = (self.cap - pos).min(n);
            unsafe {
                let dst = &mut *self.buf.get();
                dst[pos..pos + first].copy_from_slice(&src[..first]);
                if n > first {
                    dst[..n - first].copy_from_slice(&src[first..n]);
                }
            }
            self.write_idx.store(w.wrapping_add(n), Ordering::Release);
        }
        n
    }

    pub fn read_into(&self, dst: &mut [f32]) -> usize {
        if dst.is_empty() {
            return 0;
        }
        let r = self.read_idx.load(Ordering::Relaxed);
        let w = self.write_idx.load(Ordering::Acquire);
        let avail = w.wrapping_sub(r);
        let n = dst.len().min(avail);
        if n > 0 {
            let pos = r % self.cap;
            let first = (self.cap - pos).min(n);
            unsafe {
                let src = &*self.buf.get();
                dst[..first].copy_from_slice(&src[pos..pos + first]);
                if n > first {
                    dst[first..n].copy_from_slice(&src[..n - first]);
                }
            }
            self.read_idx.store(r.wrapping_add(n), Ordering::Release);
        }
        if n < dst.len() {
            dst[n..].fill(0.0);
            if !self.eof.load(Ordering::Acquire) {
                self.underruns.fetch_add(1, Ordering::Relaxed);
            }
        }
        n
    }

    pub fn reset(&self) {
        self.eof.store(false, Ordering::Release);
        self.underruns.store(0, Ordering::Release);
        self.read_idx.store(0, Ordering::Release);
        self.write_idx.store(0, Ordering::Release);
    }

    pub fn mark_eof(&self) {
        self.eof.store(true, Ordering::Release);
    }

    pub fn is_eof(&self) -> bool {
        self.eof.load(Ordering::Acquire) && self.available() == 0
    }

    pub fn underruns(&self) -> u64 {
        self.underruns.load(Ordering::Relaxed)
    }
}
