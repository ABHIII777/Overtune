use crate::audio::controller::{PlayTrackRequest, PlaybackController};
use crate::cache::manager::CacheManager;
use crate::cache::scheduler::{PrefetchScheduler, QueuedTrack};
use crate::config::{CacheConfig, MediaCoreConfig};
use crate::flow::transition::TransitionPlan;
use crate::telemetry::TelemetryCollector;
use serde::Deserialize;
use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use std::sync::Arc;

pub struct OvertuneMediaCore {
    cache: Arc<CacheManager>,
    controller: Arc<PlaybackController>,
    scheduler: PrefetchScheduler,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct QueueUpdatePayload {
    playing_id: Option<String>,
    upcoming: Vec<QueueItemPayload>,
}

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct QueueItemPayload {
    track_id: String,
    #[serde(default)]
    is_local: bool,
    #[serde(default = "default_true")]
    cache_permitted: bool,
}

fn default_true() -> bool {
    true
}

unsafe fn cstr_to_str<'a>(ptr: *const c_char) -> Option<&'a str> {
    if ptr.is_null() {
        return None;
    }
    CStr::from_ptr(ptr).to_str().ok()
}

unsafe fn write_err(err_out: *mut *mut c_char, msg: &str) {
    if err_out.is_null() {
        return;
    }
    if let Ok(c) = CString::new(msg) {
        *err_out = c.into_raw();
    }
}

fn to_c_json<T: serde::Serialize>(val: &T) -> *mut c_char {
    match serde_json::to_string(val) {
        Ok(s) => CString::new(s).map(|c| c.into_raw()).unwrap_or(std::ptr::null_mut()),
        Err(_) => std::ptr::null_mut(),
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_create(
    config_json: *const c_char,
    err_out: *mut *mut c_char,
) -> *mut OvertuneMediaCore {
    let Some(cfg_str) = (unsafe { cstr_to_str(config_json) }) else {
        unsafe { write_err(err_out, "null or invalid UTF-8 config_json") };
        return std::ptr::null_mut();
    };

    let cfg: MediaCoreConfig = match serde_json::from_str(cfg_str) {
        Ok(c) => c,
        Err(e) => {
            unsafe { write_err(err_out, &format!("invalid config JSON: {e}")) };
            return std::ptr::null_mut();
        }
    };

    let cache = match CacheManager::open(cfg.cache_dir.clone(), cfg.db_path.clone(), cfg.cache.clone()) {
        Ok(c) => c,
        Err(e) => {
            unsafe { write_err(err_out, &e.to_string()) };
            return std::ptr::null_mut();
        }
    };
    let telemetry = Arc::new(TelemetryCollector::new());
    let controller = Arc::new(PlaybackController::new(cfg, Arc::clone(&cache), telemetry));
    let scheduler = PrefetchScheduler::new(Arc::clone(&cache));

    Box::into_raw(Box::new(OvertuneMediaCore {
        cache,
        controller,
        scheduler,
    }))
}

#[no_mangle]
pub extern "C" fn overtune_core_destroy(core: *mut OvertuneMediaCore) {
    if core.is_null() {
        return;
    }
    unsafe {
        let boxed = Box::from_raw(core);
        boxed.controller.stop();
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_string_free(s: *mut c_char) {
    if s.is_null() {
        return;
    }
    unsafe {
        drop(CString::from_raw(s));
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_configure_cache(
    core: *mut OvertuneMediaCore,
    config_json: *const c_char,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    let Some(s) = (unsafe { cstr_to_str(config_json) }) else {
        return -2;
    };
    let Ok(cfg) = serde_json::from_str::<CacheConfig>(s) else {
        return -3;
    };
    unsafe { (*core).cache.configure(cfg) };
    0
}

#[no_mangle]
pub extern "C" fn overtune_core_play_track(
    core: *mut OvertuneMediaCore,
    req_json: *const c_char,
    err_out: *mut *mut c_char,
) -> i32 {
    if core.is_null() {
        unsafe { write_err(err_out, "null core handle") };
        return -1;
    }
    let Some(s) = (unsafe { cstr_to_str(req_json) }) else {
        unsafe { write_err(err_out, "invalid req_json") };
        return -2;
    };
    let req: PlayTrackRequest = match serde_json::from_str(s) {
        Ok(r) => r,
        Err(e) => {
            unsafe { write_err(err_out, &format!("parse play request: {e}")) };
            return -3;
        }
    };
    match unsafe { (*core).controller.play_track(req) } {
        Ok(()) => 0,
        Err(e) => {
            unsafe { write_err(err_out, &e.to_string()) };
            -4
        }
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_pause(core: *mut OvertuneMediaCore) -> i32 {
    if core.is_null() {
        return -1;
    }
    if unsafe { (*core).controller.pause() }.is_ok() {
        0
    } else {
        -2
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_resume(core: *mut OvertuneMediaCore) -> i32 {
    if core.is_null() {
        return -1;
    }
    if unsafe { (*core).controller.resume() }.is_ok() {
        0
    } else {
        -2
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_stop(core: *mut OvertuneMediaCore) -> i32 {
    if core.is_null() {
        return -1;
    }
    unsafe { (*core).controller.stop() };
    0
}

#[no_mangle]
pub extern "C" fn overtune_core_seek(core: *mut OvertuneMediaCore, position_ms: i64) -> i32 {
    if core.is_null() {
        return -1;
    }
    if unsafe { (*core).controller.seek(position_ms) }.is_ok() {
        0
    } else {
        -2
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_set_volume(
    core: *mut OvertuneMediaCore,
    volume: f64,
    muted: i32,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    unsafe { (*core).controller.set_volume(volume, muted != 0) };
    0
}

#[no_mangle]
pub extern "C" fn overtune_core_update_queue(
    core: *mut OvertuneMediaCore,
    queue_json: *const c_char,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    let Some(s) = (unsafe { cstr_to_str(queue_json) }) else {
        return -2;
    };
    let Ok(payload) = serde_json::from_str::<QueueUpdatePayload>(s) else {
        return -3;
    };
    let upcoming: Vec<QueuedTrack> = payload
        .upcoming
        .into_iter()
        .map(|it| QueuedTrack {
            track_id: it.track_id,
            is_local: it.is_local,
            cache_permitted: it.cache_permitted,
        })
        .collect();
    unsafe {
        (*core)
            .scheduler
            .on_queue_updated(payload.playing_id, &upcoming);
    }
    0
}

#[no_mangle]
pub extern "C" fn overtune_core_preload_next(
    core: *mut OvertuneMediaCore,
    req_json: *const c_char,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    let Some(s) = (unsafe { cstr_to_str(req_json) }) else {
        return -2;
    };
    let Ok(req) = serde_json::from_str::<PlayTrackRequest>(s) else {
        return -3;
    };
    if unsafe { (*core).controller.preload_standby(req, 1.0) }.is_ok() {
        0
    } else {
        -4
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_transition_to_standby(
    core: *mut OvertuneMediaCore,
    plan_json: *const c_char,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    let Some(s) = (unsafe { cstr_to_str(plan_json) }) else {
        return -2;
    };
    let Ok(plan) = serde_json::from_str::<TransitionPlan>(s) else {
        return -3;
    };
    if unsafe { (*core).controller.transition_to_standby(&plan) }.is_ok() {
        0
    } else {
        -4
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_handle_wake(core: *mut OvertuneMediaCore) -> i32 {
    if core.is_null() {
        return -1;
    }
    unsafe { (*core).controller.handle_wake() };
    0
}

#[no_mangle]
pub extern "C" fn overtune_core_record_play_progress(
    core: *mut OvertuneMediaCore,
    track_id: *const c_char,
    played_ms: i64,
    duration_ms: i64,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    let Some(tid) = (unsafe { cstr_to_str(track_id) }) else {
        return -2;
    };
    match unsafe { (*core).cache.record_play_progress(tid, played_ms, duration_ms) } {
        Ok(true) => 1,
        Ok(false) => 0,
        Err(_) => -3,
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_is_track_cached(
    core: *mut OvertuneMediaCore,
    track_id: *const c_char,
) -> i32 {
    if core.is_null() {
        return -1;
    }
    let Some(tid) = (unsafe { cstr_to_str(track_id) }) else {
        return -2;
    };
    match unsafe { (*core).cache.acquire_cached_reader(tid) } {
        Ok(Some(_)) => 1,
        Ok(None) => 0,
        Err(_) => -3,
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_get_cached_path(
    core: *mut OvertuneMediaCore,
    track_id: *const c_char,
) -> *mut c_char {
    if core.is_null() {
        return std::ptr::null_mut();
    }
    let Some(tid) = (unsafe { cstr_to_str(track_id) }) else {
        return std::ptr::null_mut();
    };
    match unsafe { (*core).cache.acquire_cached_reader(tid) } {
        Ok(Some((path, _guard))) => CString::new(path.to_string_lossy().as_ref())
            .map(|c| c.into_raw())
            .unwrap_or(std::ptr::null_mut()),
        _ => std::ptr::null_mut(),
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_get_playback_state(core: *mut OvertuneMediaCore) -> *mut c_char {
    if core.is_null() {
        return std::ptr::null_mut();
    }
    let snap = unsafe { (*core).controller.snapshot() };
    to_c_json(&snap)
}

#[no_mangle]
pub extern "C" fn overtune_core_get_cache_stats(core: *mut OvertuneMediaCore) -> *mut c_char {
    if core.is_null() {
        return std::ptr::null_mut();
    }
    match unsafe { (*core).cache.stats() } {
        Ok(stats) => to_c_json(&stats),
        Err(_) => std::ptr::null_mut(),
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_get_telemetry(core: *mut OvertuneMediaCore) -> *mut c_char {
    if core.is_null() {
        return std::ptr::null_mut();
    }
    let snap = unsafe { (*core).controller.telemetry_snapshot() };
    to_c_json(&snap)
}

#[no_mangle]
pub extern "C" fn overtune_core_get_levels(_core: *mut OvertuneMediaCore) -> *mut c_char {
    CString::new(r#"{"leftRms":0,"rightRms":0,"leftPeak":0,"rightPeak":0,"bands":[0,0,0,0,0,0,0,0,0,0,0,0]}"#)
        .map(|c| c.into_raw())
        .unwrap_or(std::ptr::null_mut())
}

#[no_mangle]
pub extern "C" fn overtune_core_clear_cache(core: *mut OvertuneMediaCore) -> i32 {
    if core.is_null() {
        return -1;
    }
    if unsafe { (*core).cache.clear_all() }.is_ok() {
        0
    } else {
        -2
    }
}

#[no_mangle]
pub extern "C" fn overtune_core_shutdown(core: *mut OvertuneMediaCore) -> i32 {
    if core.is_null() {
        return -1;
    }
    unsafe { (*core).controller.stop() };
    0
}
