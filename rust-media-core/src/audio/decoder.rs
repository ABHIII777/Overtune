use crate::audio::ring_buffer::{PcmRingBuffer, CHANNELS, SAMPLE_RATE};
use crate::error::{MediaError, Result};
use crate::streaming::source::AudioSource;
use crate::telemetry::TelemetryCollector;
use std::io::Write;
use std::process::{Child, Command, Stdio};
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::sync::Arc;
use std::thread;
use std::time::{Duration, Instant};

pub struct ActiveDecoderTracker {
    active: AtomicUsize,
    max_decoders: usize,
}

impl ActiveDecoderTracker {
    pub fn new(max_decoders: usize) -> Self {
        Self {
            active: AtomicUsize::new(0),
            max_decoders: max_decoders.max(1),
        }
    }

    pub fn try_acquire(&self) -> bool {
        let mut cur = self.active.load(Ordering::Acquire);
        loop {
            if cur >= self.max_decoders {
                return false;
            }
            match self.active.compare_exchange_weak(
                cur,
                cur + 1,
                Ordering::AcqRel,
                Ordering::Acquire,
            ) {
                Ok(_) => return true,
                Err(v) => cur = v,
            }
        }
    }

    pub fn release(&self) {
        self.active.fetch_sub(1, Ordering::Release);
    }

    pub fn count(&self) -> usize {
        self.active.load(Ordering::Acquire)
    }
}

pub struct DecodeParams {
    pub ffmpeg_path: String,
    pub start_at_ms: i64,
    pub tempo_ratio: f64,
}

pub fn decode_source_to_ring(
    mut source: Box<dyn AudioSource>,
    ring: Arc<PcmRingBuffer>,
    cancelled: Arc<AtomicBool>,
    params: DecodeParams,
    telemetry: Option<Arc<TelemetryCollector>>,
    tracker: Option<Arc<ActiveDecoderTracker>>,
) -> Result<()> {
    struct Guard(Option<Arc<ActiveDecoderTracker>>);
    impl Drop for Guard {
        fn drop(&mut self) {
            if let Some(ref t) = self.0 {
                t.release();
            }
        }
    }

    if let Some(ref tr) = tracker {
        if !tr.try_acquire() {
            return Err(MediaError::decoder("active decoder limit reached"));
        }
    }
    let _guard = Guard(tracker);

    let init_start = Instant::now();
    let mut cmd = Command::new(&params.ffmpeg_path);
    cmd.args(["-hide_banner", "-loglevel", "error"]);

    let use_file = source.file_path().cloned();
    if use_file.is_none() {
        cmd.args([
            "-fflags",
            "+nobuffer+discardcorrupt",
            "-probesize",
            "65536",
            "-analyzeduration",
            "500000",
        ]);
    } else if params.start_at_ms == 0 {
        cmd.args(["-probesize", "65536", "-analyzeduration", "500000"]);
    }

    if params.start_at_ms > 0 {
        cmd.arg("-ss")
            .arg(format!("{:.3}", params.start_at_ms as f64 / 1000.0));
    }

    if let Some(ref p) = use_file {
        cmd.arg("-i").arg(p);
        cmd.stdin(Stdio::null());
    } else {
        cmd.args(["-i", "pipe:0"]);
        cmd.stdin(Stdio::piped());
    }

    cmd.arg("-vn");
    if params.tempo_ratio >= 0.94
        && params.tempo_ratio <= 1.06
        && (params.tempo_ratio - 1.0).abs() > 1e-4
    {
        cmd.arg("-af")
            .arg(format!("atempo={:.4}", params.tempo_ratio));
    }

    cmd.args([
        "-f",
        "f32le",
        "-acodec",
        "pcm_f32le",
        "-ar",
        &SAMPLE_RATE.to_string(),
        "-ac",
        &CHANNELS.to_string(),
        "pipe:1",
    ]);
    cmd.stdout(Stdio::piped());
    cmd.stderr(Stdio::piped());

    let mut child: Child = cmd
        .spawn()
        .map_err(|e| MediaError::decoder(format!("spawn ffmpeg: {e}")))?;

    if let Some(ref t) = telemetry {
        t.record_decoder_init(init_start.elapsed().as_millis() as i64);
    }

    let mut feeder_handle = None;
    if use_file.is_none() {
        if let Some(mut stdin) = child.stdin.take() {
            let cancel_feeder = Arc::clone(&cancelled);
            feeder_handle = Some(thread::spawn(move || {
                let mut buf = [0u8; 32 * 1024];
                while !cancel_feeder.load(Ordering::Relaxed) {
                    match source.read_bytes(&mut buf) {
                        Ok(0) => break,
                        Ok(n) => {
                            if stdin.write_all(&buf[..n]).is_err() {
                                break;
                            }
                        }
                        Err(_) => break,
                    }
                }
            }));
        }
    }

    let mut stdout = child
        .stdout
        .take()
        .ok_or_else(|| MediaError::decoder("missing ffmpeg stdout"))?;

    use std::io::Read;
    const CHUNK_SAMPLES: usize = 4096;
    let mut raw = vec![0u8; CHUNK_SAMPLES * 4];
    let mut pcm = vec![0.0f32; CHUNK_SAMPLES];
    let mut first_pcm = true;

    loop {
        if cancelled.load(Ordering::Relaxed) {
            let _ = child.kill();
            break;
        }
        let mut filled = 0;
        let mut read_err = None;
        while filled < raw.len() {
            match stdout.read(&mut raw[filled..]) {
                Ok(0) => break,
                Ok(n) => filled += n,
                Err(e) => {
                    read_err = Some(e);
                    break;
                }
            }
        }
        let samples = filled / 4;
        if samples > 0 {
            for i in 0..samples {
                let b = [raw[i * 4], raw[i * 4 + 1], raw[i * 4 + 2], raw[i * 4 + 3]];
                pcm[i] = f32::from_le_bytes(b);
            }
            if first_pcm {
                first_pcm = false;
                if let Some(ref t) = telemetry {
                    t.record_first_pcm();
                }
            }
            let mut offset = 0;
            while offset < samples && !cancelled.load(Ordering::Relaxed) {
                let n = ring.write(&pcm[offset..samples]);
                offset += n;
                if offset < samples {
                    thread::sleep(Duration::from_millis(5));
                }
            }
        }
        if filled < raw.len() || read_err.is_some() {
            break;
        }
    }

    let status = child.wait();
    if let Some(h) = feeder_handle {
        let _ = h.join();
    }

    if cancelled.load(Ordering::Relaxed) {
        return Ok(());
    }

    match status {
        Ok(st) if st.success() => {
            ring.mark_eof();
            Ok(())
        }
        Ok(st) => Err(MediaError::decoder(format!("ffmpeg exited with {st}"))),
        Err(e) => Err(MediaError::decoder(format!("ffmpeg wait error: {e}"))),
    }
}
