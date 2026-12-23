use crate::audio::ring_buffer::{CHANNELS, SAMPLE_RATE};
use crate::error::{MediaError, Result};
use std::ffi::c_void;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};

const NUM_BUFFERS: usize = 3;
const BUFFER_FRAMES: usize = 2048;
const BUFFER_SAMPLES: usize = BUFFER_FRAMES * CHANNELS as usize;
const BUFFER_BYTES: u32 = (BUFFER_SAMPLES * 4) as u32;

pub type RenderCallback = Arc<dyn Fn(&mut [f32]) -> usize + Send + Sync>;

#[repr(C)]
#[derive(Clone, Copy)]
struct AudioStreamBasicDescription {
    m_sample_rate: f64,
    m_format_id: u32,
    m_format_flags: u32,
    m_bytes_per_packet: u32,
    m_frames_per_packet: u32,
    m_bytes_per_frame: u32,
    m_channels_per_frame: u32,
    m_bits_per_channel: u32,
    m_reserved: u32,
}

#[repr(C)]
struct AudioQueueBuffer {
    m_audio_data_bytes_capacity: u32,
    m_audio_data: *mut c_void,
    m_audio_data_byte_size: u32,
    m_user_data: *mut c_void,
    m_packet_description_capacity: u32,
    m_packet_descriptions: *mut c_void,
    m_packet_description_count: u32,
}

type AudioQueueRef = *mut c_void;
type AudioQueueBufferRef = *mut AudioQueueBuffer;
type OSStatus = i32;

const K_AUDIO_FORMAT_LINEAR_PCM: u32 = 0x6C70636D; // 'lpcm'
const K_AUDIO_FORMAT_FLAG_IS_FLOAT: u32 = 1 << 0;
const K_AUDIO_FORMAT_FLAG_IS_PACKED: u32 = 1 << 3;

#[link(name = "AudioToolbox", kind = "framework")]
extern "C" {
    fn AudioQueueNewOutput(
        in_format: *const AudioStreamBasicDescription,
        in_callback_proc: extern "C" fn(*mut c_void, AudioQueueRef, AudioQueueBufferRef),
        in_user_data: *mut c_void,
        in_callback_run_loop: *mut c_void,
        in_callback_run_loop_mode: *mut c_void,
        in_flags: u32,
        out_aq: *mut AudioQueueRef,
    ) -> OSStatus;

    fn AudioQueueAllocateBuffer(
        in_aq: AudioQueueRef,
        in_buffer_byte_size: u32,
        out_buffer: *mut AudioQueueBufferRef,
    ) -> OSStatus;

    fn AudioQueueEnqueueBuffer(
        in_aq: AudioQueueRef,
        in_buffer: AudioQueueBufferRef,
        in_num_packet_descs: u32,
        in_packet_descs: *const c_void,
    ) -> OSStatus;

    fn AudioQueueStart(in_aq: AudioQueueRef, in_start_time: *const c_void) -> OSStatus;
    fn AudioQueuePause(in_aq: AudioQueueRef) -> OSStatus;
    fn AudioQueueStop(in_aq: AudioQueueRef, in_immediate: u8) -> OSStatus;
    fn AudioQueueDispose(in_aq: AudioQueueRef, in_immediate: u8) -> OSStatus;
}

extern "C" fn overtune_rust_aq_callback(
    in_user_data: *mut c_void,
    in_aq: AudioQueueRef,
    in_buffer: AudioQueueBufferRef,
) {
    if in_user_data.is_null() || in_buffer.is_null() {
        return;
    }
    unsafe {
        let ctx = &*(in_user_data as *const CallbackHolder);
        let buf = &mut *in_buffer;
        let samples = std::slice::from_raw_parts_mut(buf.m_audio_data as *mut f32, BUFFER_SAMPLES);
        (ctx.render)(samples);
        buf.m_audio_data_byte_size = BUFFER_BYTES;
        AudioQueueEnqueueBuffer(in_aq, in_buffer, 0, std::ptr::null());
    }
}

struct CallbackHolder {
    render: RenderCallback,
}

struct QueueState {
    queue: AudioQueueRef,
    holder_ptr: *mut CallbackHolder,
    running: bool,
    render: Option<RenderCallback>,
}

unsafe impl Send for QueueState {}

pub struct CoreAudioOutput {
    state: Mutex<QueueState>,
    needs_recreate: AtomicBool,
}

impl CoreAudioOutput {
    pub fn new() -> Self {
        Self {
            state: Mutex::new(QueueState {
                queue: std::ptr::null_mut(),
                holder_ptr: std::ptr::null_mut(),
                running: false,
                render: None,
            }),
            needs_recreate: AtomicBool::new(false),
        }
    }

    pub fn mark_needs_recreate(&self) {
        self.needs_recreate.store(true, Ordering::Release);
    }

    pub fn start(&self, render: RenderCallback) -> Result<()> {
        let mut st = self.state.lock().unwrap();
        self.start_locked(&mut st, render)
    }

    fn start_locked(&self, st: &mut QueueState, render: RenderCallback) -> Result<()> {
        self.stop_locked(st);
        self.needs_recreate.store(false, Ordering::Release);

        let desc = AudioStreamBasicDescription {
            m_sample_rate: SAMPLE_RATE as f64,
            m_format_id: K_AUDIO_FORMAT_LINEAR_PCM,
            m_format_flags: K_AUDIO_FORMAT_FLAG_IS_FLOAT | K_AUDIO_FORMAT_FLAG_IS_PACKED,
            m_bytes_per_packet: (CHANNELS as u32) * 4,
            m_frames_per_packet: 1,
            m_bytes_per_frame: (CHANNELS as u32) * 4,
            m_channels_per_frame: CHANNELS as u32,
            m_bits_per_channel: 32,
            m_reserved: 0,
        };

        let holder = Box::new(CallbackHolder {
            render: Arc::clone(&render),
        });
        let holder_ptr = Box::into_raw(holder);

        let mut q: AudioQueueRef = std::ptr::null_mut();
        let status = unsafe {
            AudioQueueNewOutput(
                &desc,
                overtune_rust_aq_callback,
                holder_ptr as *mut c_void,
                std::ptr::null_mut(),
                std::ptr::null_mut(),
                0,
                &mut q,
            )
        };
        if status != 0 || q.is_null() {
            unsafe {
                drop(Box::from_raw(holder_ptr));
            }
            return Err(MediaError::output(format!(
                "AudioQueueNewOutput failed with OSStatus {status}"
            )));
        }

        st.queue = q;
        st.holder_ptr = holder_ptr;
        st.render = Some(render);

        for _ in 0..NUM_BUFFERS {
            let mut buf: AudioQueueBufferRef = std::ptr::null_mut();
            let ast = unsafe { AudioQueueAllocateBuffer(q, BUFFER_BYTES, &mut buf) };
            if ast != 0 || buf.is_null() {
                self.stop_locked(st);
                return Err(MediaError::output(format!(
                    "AudioQueueAllocateBuffer failed with OSStatus {ast}"
                )));
            }
            unsafe {
                let b = &mut *buf;
                std::slice::from_raw_parts_mut(b.m_audio_data as *mut f32, BUFFER_SAMPLES)
                    .fill(0.0);
                b.m_audio_data_byte_size = BUFFER_BYTES;
                AudioQueueEnqueueBuffer(q, buf, 0, std::ptr::null());
            }
        }

        let sst = unsafe { AudioQueueStart(q, std::ptr::null()) };
        if sst != 0 {
            self.stop_locked(st);
            return Err(MediaError::output(format!(
                "AudioQueueStart failed with OSStatus {sst}"
            )));
        }
        st.running = true;
        Ok(())
    }

    pub fn pause(&self) -> Result<()> {
        let st = self.state.lock().unwrap();
        if !st.running || st.queue.is_null() {
            return Ok(());
        }
        let status = unsafe { AudioQueuePause(st.queue) };
        if status != 0 {
            return Err(MediaError::output(format!(
                "AudioQueuePause failed with OSStatus {status}"
            )));
        }
        Ok(())
    }

    pub fn resume(&self) -> Result<()> {
        let mut st = self.state.lock().unwrap();
        if !st.running || st.queue.is_null() {
            return Ok(());
        }
        if self.needs_recreate.swap(false, Ordering::AcqRel) {
            if let Some(render) = st.render.clone() {
                return self.start_locked(&mut st, render);
            }
        }
        let status = unsafe { AudioQueueStart(st.queue, std::ptr::null()) };
        if status != 0 {
            if let Some(render) = st.render.clone() {
                if self.start_locked(&mut st, render).is_ok() {
                    return Ok(());
                }
            }
            return Err(MediaError::output(format!(
                "AudioQueueStart(resume) failed with OSStatus {status}"
            )));
        }
        Ok(())
    }

    pub fn stop(&self) {
        let mut st = self.state.lock().unwrap();
        self.stop_locked(&mut st);
    }

    fn stop_locked(&self, st: &mut QueueState) {
        st.running = false;
        if !st.queue.is_null() {
            unsafe {
                AudioQueueStop(st.queue, 1);
                AudioQueueDispose(st.queue, 1);
            }
            st.queue = std::ptr::null_mut();
        }
        if !st.holder_ptr.is_null() {
            unsafe {
                drop(Box::from_raw(st.holder_ptr));
            }
            st.holder_ptr = std::ptr::null_mut();
        }
    }
}

impl Drop for CoreAudioOutput {
    fn drop(&mut self) {
        self.stop();
    }
}
