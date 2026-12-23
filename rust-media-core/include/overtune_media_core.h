#ifndef OVERTUNE_MEDIA_CORE_H
#define OVERTUNE_MEDIA_CORE_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct OvertuneMediaCore OvertuneMediaCore;

OvertuneMediaCore* overtune_core_create(const char* config_json, char** err_out);
void overtune_core_destroy(OvertuneMediaCore* core);
void overtune_core_string_free(char* s);

int32_t overtune_core_configure_cache(OvertuneMediaCore* core, const char* config_json);
int32_t overtune_core_play_track(OvertuneMediaCore* core, const char* req_json, char** err_out);
int32_t overtune_core_pause(OvertuneMediaCore* core);
int32_t overtune_core_resume(OvertuneMediaCore* core);
int32_t overtune_core_stop(OvertuneMediaCore* core);
int32_t overtune_core_seek(OvertuneMediaCore* core, int64_t position_ms);
int32_t overtune_core_set_volume(OvertuneMediaCore* core, double volume, int32_t muted);
int32_t overtune_core_update_queue(OvertuneMediaCore* core, const char* queue_json);
int32_t overtune_core_preload_next(OvertuneMediaCore* core, const char* req_json);
int32_t overtune_core_transition_to_standby(OvertuneMediaCore* core, const char* plan_json);
int32_t overtune_core_handle_wake(OvertuneMediaCore* core);

int32_t overtune_core_record_play_progress(
    OvertuneMediaCore* core,
    const char* track_id,
    int64_t played_ms,
    int64_t duration_ms
);
int32_t overtune_core_is_track_cached(OvertuneMediaCore* core, const char* track_id);
char* overtune_core_get_cached_path(OvertuneMediaCore* core, const char* track_id);

char* overtune_core_get_playback_state(OvertuneMediaCore* core);
char* overtune_core_get_cache_stats(OvertuneMediaCore* core);
char* overtune_core_get_telemetry(OvertuneMediaCore* core);
char* overtune_core_get_levels(OvertuneMediaCore* core);
int32_t overtune_core_clear_cache(OvertuneMediaCore* core);
int32_t overtune_core_shutdown(OvertuneMediaCore* core);

#ifdef __cplusplus
}
#endif

#endif /* OVERTUNE_MEDIA_CORE_H */
