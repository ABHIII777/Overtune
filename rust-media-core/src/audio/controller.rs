use crate::audio::decoder::{decode_source_to_ring, ActiveDecoderTracker, DecodeParams};
use crate::audio::mixer::{AudioMixer, DeckId};
use crate::audio::output::CoreAudioOutput;
use crate::audio::ring_buffer::{ms_for_samples, samples_for_ms, PcmRingBuffer};
use crate::cache::manager::CacheManager;
use crate::config::MediaCoreConfig;
use crate::error::Result;
use crate::flow::transition::{execute_equal_power_crossfade, TransitionPlan};
use crate::streaming::source::{
    AudioSource, CachedFileSource, LocalFileSource, NetworkStreamSource,
};
use crate::telemetry::{TelemetryCollector, TelemetrySnapshot};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::path::PathBuf;
use std::sync::atomic::{AtomicBool, AtomicI64, AtomicU64, AtomicU8, Ordering};
use std::sync::{Arc, Mutex};
use std::thread::{self, JoinHandle};
use std::time::Instant;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum PlaybackStatus {
    Stopped,
    Playing,
    Paused,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct PlayTrackRequest {
    pub track_id: String,
    pub source_url: String,
    #[serde(default)]
    pub headers: HashMap<String, String>,
    #[serde(default)]
    pub format: String,
    #[serde(default)]
    pub duration_ms: i64,
    #[serde(default)]
    pub start_at_ms: i64,
    #[serde(default)]
    pub is_local: bool,
    #[serde(default = "default_true")]
    pub cache_permitted: bool,
    #[serde(default)]
    pub start_paused: bool,
}

fn default_true() -> bool {
    true
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct PlaybackStateSnapshot {
    pub status: PlaybackStatus,
    pub track_id: Option<String>,
    pub position_ms: i64,
    pub duration_ms: i64,
    pub buffering: bool,
    pub volume: f64,
    pub muted: bool,
    pub active_deck: u8,
    pub standby_ready: bool,
    pub from_cache: bool,
    pub last_error: String,
}

struct DeckSlot {
    cancel: Option<Arc<AtomicBool>>,
    handle: Option<JoinHandle<()>>,
}

impl Default for DeckSlot {
    fn default() -> Self {
        Self {
            cancel: None,
            handle: None,
        }
    }
}

pub struct PlaybackController {
    cfg: MediaCoreConfig,
    cache: Arc<CacheManager>,
    telemetry: Arc<TelemetryCollector>,
    decoder_tracker: Arc<ActiveDecoderTracker>,
    rings: [Arc<PcmRingBuffer>; 2],
    mixer: Arc<AudioMixer>,
    output: CoreAudioOutput,
    active_deck: AtomicU8,
    pos_samples: AtomicI64,
    standby_pos_samples: AtomicI64,
    standby_active: AtomicBool,
    play_seq: AtomicU64,
    last_switch_at: Mutex<Option<Instant>>,
    state_mu: Mutex<ControllerState>,
    slots: Mutex<[DeckSlot; 2]>,
}

struct ControllerState {
    status: PlaybackStatus,
    track_id: Option<String>,
    duration_ms: i64,
    volume: f64,
    muted: bool,
    from_cache: bool,
    last_error: String,
    started: bool,
}

impl PlaybackController {
    pub fn new(
        cfg: MediaCoreConfig,
        cache: Arc<CacheManager>,
        telemetry: Arc<TelemetryCollector>,
    ) -> Self {
        let ring_cap = samples_for_ms(12_000);
        let ring_a = Arc::new(PcmRingBuffer::new(ring_cap));
        let ring_b = Arc::new(PcmRingBuffer::new(ring_cap));
        let mixer = Arc::new(AudioMixer::new(
            Arc::clone(&ring_a),
            Arc::clone(&ring_b),
            16_384,
        ));
        let decoder_tracker = Arc::new(ActiveDecoderTracker::new(cfg.cache.max_active_decoders));
        Self {
            cfg,
            cache,
            telemetry,
            decoder_tracker,
            rings: [ring_a, ring_b],
            mixer,
            output: CoreAudioOutput::new(),
            active_deck: AtomicU8::new(DeckId::A as u8),
            pos_samples: AtomicI64::new(0),
            standby_pos_samples: AtomicI64::new(0),
            standby_active: AtomicBool::new(false),
            play_seq: AtomicU64::new(0),
            last_switch_at: Mutex::new(None),
            state_mu: Mutex::new(ControllerState {
                status: PlaybackStatus::Stopped,
                track_id: None,
                duration_ms: 0,
                volume: 0.82,
                muted: false,
                from_cache: false,
                last_error: String::new(),
                started: false,
            }),
            slots: Mutex::new([DeckSlot::default(), DeckSlot::default()]),
        }
    }

    pub fn play_track(self: &Arc<Self>, req: PlayTrackRequest) -> Result<()> {
        let seq = self.play_seq.fetch_add(1, Ordering::SeqCst) + 1;
        let switch_ms = {
            let mut sw = self.last_switch_at.lock().unwrap();
            let ms = sw.map(|t| t.elapsed().as_millis() as i64).unwrap_or(0);
            *sw = Some(Instant::now());
            ms
        };

        self.cancel_all_decks();
        self.rings[0].reset();
        self.rings[1].reset();

        let active = DeckId::A;
        let standby = DeckId::B;
        self.active_deck.store(active as u8, Ordering::Release);
        self.mixer.set_deck_gain(active, 1.0);
        self.mixer.set_deck_active(active, true);
        self.mixer.set_deck_gain(standby, 0.0);
        self.mixer.set_deck_active(standby, false);
        self.standby_active.store(false, Ordering::Release);
        self.pos_samples
            .store(samples_for_ms(req.start_at_ms) as i64, Ordering::Release);

        let (source, from_cache) = self.open_audio_source(&req)?;
        self.telemetry.mark_play_requested(from_cache, switch_ms);

        {
            let mut st = self.state_mu.lock().unwrap();
            st.track_id = Some(req.track_id.clone());
            st.duration_ms = req.duration_ms;
            st.from_cache = from_cache;
            st.last_error.clear();
            st.status = if req.start_paused {
                PlaybackStatus::Paused
            } else {
                PlaybackStatus::Playing
            };
            if !st.started {
                let mixer = Arc::clone(&self.mixer);
                let tel = Arc::clone(&self.telemetry);
                let pos_ref = Arc::clone(self);
                let render_cb: crate::audio::output::RenderCallback =
                    Arc::new(move |out: &mut [f32]| {
                        let n = mixer.render_into(out);
                        if n > 0 {
                            tel.record_first_audible_rt();
                            pos_ref.pos_samples.fetch_add(n as i64, Ordering::Relaxed);
                            if pos_ref.standby_active.load(Ordering::Relaxed) {
                                pos_ref
                                    .standby_pos_samples
                                    .fetch_add(n as i64, Ordering::Relaxed);
                            }
                        }
                        n
                    });
                self.output.start(render_cb)?;
                st.started = true;
            }
            if req.start_paused {
                let _ = self.output.pause();
            } else {
                let _ = self.output.resume();
            }
        }

        self.spawn_decoder(active, source, req.start_at_ms, 1.0, seq);
        Ok(())
    }

    pub fn preload_standby(self: &Arc<Self>, req: PlayTrackRequest, tempo_ratio: f64) -> Result<()> {
        let standby = self.current_deck().other();
        self.cancel_deck(standby);
        self.rings[standby as usize].reset();
        self.mixer.set_deck_active(standby, false);
        self.mixer.set_deck_gain(standby, 0.0);
        self.standby_active.store(false, Ordering::Release);
        self.standby_pos_samples
            .store(samples_for_ms(req.start_at_ms) as i64, Ordering::Release);

        let (source, _) = self.open_audio_source(&req)?;
        let seq = self.play_seq.load(Ordering::Acquire);
        self.spawn_decoder(standby, source, req.start_at_ms, tempo_ratio, seq);
        Ok(())
    }

    pub fn transition_to_standby(&self, plan: &TransitionPlan) -> Result<()> {
        let outgoing = self.current_deck();
        let incoming = outgoing.other();
        if self.rings[incoming as usize].available() == 0 {
            return Err(crate::error::MediaError::decoder("standby deck not ready"));
        }
        self.standby_active.store(true, Ordering::Release);
        let cancelled = Arc::new(AtomicBool::new(false));
        execute_equal_power_crossfade(&self.mixer, outgoing, incoming, plan, &cancelled)?;
        self.standby_active.store(false, Ordering::Release);

        self.cancel_deck(outgoing);
        self.rings[outgoing as usize].reset();
        self.active_deck.store(incoming as u8, Ordering::Release);
        self.pos_samples
            .store(self.standby_pos_samples.load(Ordering::Acquire), Ordering::Release);
        self.standby_pos_samples.store(0, Ordering::Release);
        Ok(())
    }

    pub fn pause(&self) -> Result<()> {
        let mut st = self.state_mu.lock().unwrap();
        if st.status == PlaybackStatus::Playing {
            st.status = PlaybackStatus::Paused;
            self.output.pause()?;
        }
        Ok(())
    }

    pub fn resume(&self) -> Result<()> {
        let mut st = self.state_mu.lock().unwrap();
        if st.status == PlaybackStatus::Paused && st.started {
            st.status = PlaybackStatus::Playing;
            self.output.resume()?;
        }
        Ok(())
    }

    pub fn stop(&self) {
        self.cancel_all_decks();
        self.rings[0].reset();
        self.rings[1].reset();
        self.standby_active.store(false, Ordering::Release);
        self.pos_samples.store(0, Ordering::Release);
        self.standby_pos_samples.store(0, Ordering::Release);
        self.output.stop();
        let mut st = self.state_mu.lock().unwrap();
        st.status = PlaybackStatus::Stopped;
        st.started = false;
    }

    pub fn seek(&self, _position_ms: i64) -> Result<()> {
        let t0 = Instant::now();
        self.pos_samples
            .store(samples_for_ms(_position_ms.max(0)) as i64, Ordering::Release);
        self.telemetry
            .record_seek_latency(t0.elapsed().as_millis() as i64);
        Ok(())
    }

    pub fn set_volume(&self, volume: f64, muted: bool) {
        let v = volume.clamp(0.0, 1.0);
        self.mixer.set_master_volume(v as f32);
        self.mixer.set_muted(muted);
        let mut st = self.state_mu.lock().unwrap();
        st.volume = v;
        st.muted = muted;
    }

    pub fn handle_wake(&self) {
        self.output.mark_needs_recreate();
    }

    pub fn snapshot(&self) -> PlaybackStateSnapshot {
        let active = self.current_deck();
        let standby = active.other();
        let avail = self.rings[active as usize].available();
        let eof = self.rings[active as usize].is_eof();
        let st = self.state_mu.lock().unwrap();
        PlaybackStateSnapshot {
            status: st.status,
            track_id: st.track_id.clone(),
            position_ms: ms_for_samples(self.pos_samples.load(Ordering::Acquire).max(0) as usize),
            duration_ms: st.duration_ms,
            buffering: st.status == PlaybackStatus::Playing && avail == 0 && !eof,
            volume: st.volume,
            muted: st.muted,
            active_deck: active as u8,
            standby_ready: self.rings[standby as usize].available() > 0,
            from_cache: st.from_cache,
            last_error: st.last_error.clone(),
        }
    }

    pub fn telemetry_snapshot(&self) -> TelemetrySnapshot {
        let active = self.current_deck();
        let ring = &self.rings[active as usize];
        self.telemetry
            .snapshot(ring.available(), ring.capacity(), ring.underruns())
    }

    fn current_deck(&self) -> DeckId {
        if self.active_deck.load(Ordering::Acquire) == 1 {
            DeckId::B
        } else {
            DeckId::A
        }
    }

    fn open_audio_source(
        &self,
        req: &PlayTrackRequest,
    ) -> Result<(Box<dyn AudioSource>, bool)> {
        if req.is_local {
            let src = LocalFileSource::open(
                PathBuf::from(&req.source_url),
                req.format.clone(),
                req.duration_ms,
            )?;
            return Ok((Box::new(src), false));
        }

        if let Some((path, guard)) = self.cache.acquire_cached_reader(&req.track_id)? {
            let src = CachedFileSource::open(path, req.format.clone(), req.duration_ms, guard)?;
            return Ok((Box::new(src), true));
        }

        let eligible = req.cache_permitted && self.cache.is_eligible(&req.track_id).unwrap_or(false);
        let mut tee_limit = None;
        let mut on_tee: Option<Box<dyn FnOnce(Vec<u8>) + Send>> = None;

        if eligible && self.cache.try_begin_download(&req.track_id) {
            let cache_ref = Arc::clone(&self.cache);
            let tid = req.track_id.clone();
            let fmt = req.format.clone();
            let src_id = req.track_id.clone();
            let dur = req.duration_ms;
            tee_limit = Some(25 * 1024 * 1024);
            on_tee = Some(Box::new(move |data: Vec<u8>| {
                let _ = cache_ref.commit_download(&tid, &fmt, &src_id, dur, &data, None);
                cache_ref.end_download(&tid);
            }));
        }

        let src = NetworkStreamSource::open(
            req.source_url.clone(),
            req.headers.clone(),
            req.format.clone(),
            req.duration_ms,
            Some(Arc::clone(&self.telemetry)),
            tee_limit,
            on_tee,
        );
        Ok((Box::new(src), false))
    }

    fn spawn_decoder(
        self: &Arc<Self>,
        deck: DeckId,
        source: Box<dyn AudioSource>,
        start_at_ms: i64,
        tempo_ratio: f64,
        _seq: u64,
    ) {
        let cancel = Arc::new(AtomicBool::new(false));
        let ring = Arc::clone(&self.rings[deck as usize]);
        let ffmpeg = self.cfg.ffmpeg_path.clone();
        let tel = Arc::clone(&self.telemetry);
        let tracker = Arc::clone(&self.decoder_tracker);
        let c2 = Arc::clone(&cancel);

        let handle = thread::Builder::new()
            .name(format!("overtune-dec-{:?}", deck))
            .spawn(move || {
                let _ = decode_source_to_ring(
                    source,
                    ring,
                    c2,
                    DecodeParams {
                        ffmpeg_path: ffmpeg,
                        start_at_ms,
                        tempo_ratio,
                    },
                    Some(tel),
                    Some(tracker),
                );
            })
            .ok();

        let mut slots = self.slots.lock().unwrap();
        slots[deck as usize] = DeckSlot {
            cancel: Some(cancel),
            handle,
        };
    }

    fn cancel_deck(&self, deck: DeckId) {
        let mut slot = {
            let mut slots = self.slots.lock().unwrap();
            std::mem::take(&mut slots[deck as usize])
        };
        if let Some(c) = slot.cancel.take() {
            c.store(true, Ordering::SeqCst);
        }
        if let Some(h) = slot.handle.take() {
            let _ = h.join();
        }
    }

    fn cancel_all_decks(&self) {
        self.cancel_deck(DeckId::A);
        self.cancel_deck(DeckId::B);
    }
}
