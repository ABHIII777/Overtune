use crate::audio::ring_buffer::PcmRingBuffer;
use std::cell::UnsafeCell;
use std::sync::atomic::{AtomicBool, AtomicU32, Ordering};
use std::sync::Arc;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DeckId {
    A = 0,
    B = 1,
}

impl DeckId {
    pub fn other(self) -> Self {
        match self {
            Self::A => Self::B,
            Self::B => Self::A,
        }
    }
}

pub struct AudioMixer {
    decks: [Arc<PcmRingBuffer>; 2],
    deck_gain: [AtomicU32; 2],
    deck_active: [AtomicBool; 2],
    master_volume: AtomicU32,
    muted: AtomicBool,
    scratch: UnsafeCell<Vec<f32>>,
}

unsafe impl Sync for AudioMixer {}
unsafe impl Send for AudioMixer {}

impl AudioMixer {
    pub fn new(deck_a: Arc<PcmRingBuffer>, deck_b: Arc<PcmRingBuffer>, max_frames_samples: usize) -> Self {
        Self {
            decks: [deck_a, deck_b],
            deck_gain: [AtomicU32::new(1.0f32.to_bits()), AtomicU32::new(0.0f32.to_bits())],
            deck_active: [AtomicBool::new(true), AtomicBool::new(false)],
            master_volume: AtomicU32::new(0.82f32.to_bits()),
            muted: AtomicBool::new(false),
            scratch: UnsafeCell::new(vec![0.0; max_frames_samples.max(4096)]),
        }
    }

    pub fn set_master_volume(&self, vol: f32) {
        self.master_volume
            .store(vol.clamp(0.0, 1.0).to_bits(), Ordering::Relaxed);
    }

    pub fn set_muted(&self, muted: bool) {
        self.muted.store(muted, Ordering::Relaxed);
    }

    pub fn set_deck_gain(&self, deck: DeckId, gain: f32) {
        self.deck_gain[deck as usize].store(gain.clamp(0.0, 1.0).to_bits(), Ordering::Relaxed);
    }

    pub fn set_deck_active(&self, deck: DeckId, active: bool) {
        self.deck_active[deck as usize].store(active, Ordering::Release);
    }

    /// Renders mixed stereo PCM into `out` with zero heap allocations and zero locks.
    pub fn render_into(&self, out: &mut [f32]) -> usize {
        out.fill(0.0);
        let scratch = unsafe { &mut *self.scratch.get() };
        let n = out.len().min(scratch.len());
        if n == 0 {
            return 0;
        }

        let vol = if self.muted.load(Ordering::Relaxed) {
            0.0
        } else {
            f32::from_bits(self.master_volume.load(Ordering::Relaxed))
        };

        let mut max_read = 0usize;
        for i in 0..2 {
            if !self.deck_active[i].load(Ordering::Acquire) {
                continue;
            }
            let read_n = self.decks[i].read_into(&mut scratch[..n]);
            if read_n > max_read {
                max_read = read_n;
            }
            let gain = f32::from_bits(self.deck_gain[i].load(Ordering::Relaxed)) * vol;
            if gain <= 0.0 {
                continue;
            }
            for j in 0..n {
                out[j] += scratch[j] * gain;
            }
        }

        // Digital clipping protection.
        for s in &mut out[..n] {
            *s = s.clamp(-1.0, 1.0);
        }
        max_read
    }
}
