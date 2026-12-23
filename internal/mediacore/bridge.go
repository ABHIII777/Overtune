package mediacore

/*
#cgo CFLAGS: -I${SRCDIR}/../../rust-media-core/include
#cgo darwin LDFLAGS: ${SRCDIR}/../../rust-media-core/target/release/libovertune_media_core.a -framework AudioToolbox -framework CoreFoundation -framework Security -framework SystemConfiguration -lpthread -ldl -lm
#include "overtune_media_core.h"
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

type CacheConfig struct {
	MaxCacheBytes          uint64  `json:"maxCacheBytes,omitempty"`
	MinFreeDiskBytes       uint64  `json:"minFreeDiskBytes,omitempty"`
	ExpirationSecs         int64   `json:"expirationSecs,omitempty"`
	EligibilityWindowSecs  int64   `json:"eligibilityWindowSecs,omitempty"`
	EligibilityThreshold   uint32  `json:"eligibilityThreshold,omitempty"`
	MinQualifyingPlayMs    int64   `json:"minQualifyingPlayMs,omitempty"`
	MinQualifyingFraction  float64 `json:"minQualifyingFraction,omitempty"`
	EvictionHighWater      float64 `json:"evictionHighWater,omitempty"`
	EvictionLowWater       float64 `json:"evictionLowWater,omitempty"`
	MaxConcurrentDownloads int     `json:"maxConcurrentDownloads,omitempty"`
	MaxPrefetchTracks      int     `json:"maxPrefetchTracks,omitempty"`
	MaxActiveDecoders      int     `json:"maxActiveDecoders,omitempty"`
}

type Config struct {
	CacheDir   string       `json:"cacheDir"`
	DBPath     string       `json:"dbPath"`
	FFmpegPath string       `json:"ffmpegPath,omitempty"`
	Cache      *CacheConfig `json:"cache,omitempty"`
}

type CacheStats struct {
	TotalBytes           uint64  `json:"totalBytes"`
	TempBytes            uint64  `json:"tempBytes"`
	MaxBytes             uint64  `json:"maxBytes"`
	EntryCount           int     `json:"entryCount"`
	Utilization          float64 `json:"utilization"`
	Hits                 uint64  `json:"hits"`
	Misses               uint64  `json:"misses"`
	HitRatio             float64 `json:"hitRatio"`
	Evictions            uint64  `json:"evictions"`
	ExpiredRemoved       uint64  `json:"expiredRemoved"`
	DownloadSuccess      uint64  `json:"downloadSuccess"`
	DownloadFailures     uint64  `json:"downloadFailures"`
	VerificationFailures uint64  `json:"verificationFailures"`
}

type TelemetrySnapshot struct {
	TTFBMs               float64 `json:"ttfbMs"`
	StreamResolutionMs   int64   `json:"streamResolutionMs"`
	DecoderInitMs        int64   `json:"decoderInitMs"`
	TimeToFirstPCMMs     int64   `json:"timeToFirstPcmMs"`
	TimeToFirstAudibleMs int64   `json:"timeToFirstAudibleMs"`
	SeekLatencyMs        int64   `json:"seekLatencyMs"`
	TrackSwitchLatencyMs int64   `json:"trackSwitchLatencyMs"`
	NetworkThroughputBps float64 `json:"networkThroughputBps"`
	RetryCount           uint64  `json:"retryCount"`
	EncodedBufferBytes   int     `json:"encodedBufferBytes"`
	EncodedBufferCap     int     `json:"encodedBufferCap"`
	PCMBufferSamples     int     `json:"pcmBufferSamples"`
	PCMBufferCap         int     `json:"pcmBufferCap"`
	PCMUnderruns         uint64  `json:"pcmUnderruns"`
	OutputErrors         uint64  `json:"outputErrors"`
	CacheHit             bool    `json:"cacheHit"`
}

type PlayTrackRequest struct {
	TrackID        string            `json:"trackId"`
	SourceURL      string            `json:"sourceUrl"`
	Headers        map[string]string `json:"headers,omitempty"`
	Format         string            `json:"format,omitempty"`
	DurationMs     int64             `json:"durationMs"`
	StartAtMs      int64             `json:"startAtMs,omitempty"`
	IsLocal        bool              `json:"isLocal"`
	CachePermitted bool              `json:"cachePermitted"`
	StartPaused    bool              `json:"startPaused,omitempty"`
}

type QueueItem struct {
	TrackID        string `json:"trackId"`
	IsLocal        bool   `json:"isLocal"`
	CachePermitted bool   `json:"cachePermitted"`
}

// MediaCore is the Go CGo handle to the Rust overtune_media_core static library.
type MediaCore struct {
	mu     sync.Mutex
	handle *C.OvertuneMediaCore
}

func New(cfg Config) (*MediaCore, error) {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	cCfg := C.CString(string(raw))
	defer C.free(unsafe.Pointer(cCfg))

	var cErr *C.char
	h := C.overtune_core_create(cCfg, &cErr)
	if h == nil {
		msg := "failed to initialize rust media core"
		if cErr != nil {
			msg = C.GoString(cErr)
			C.overtune_core_string_free(cErr)
		}
		return nil, errors.New(msg)
	}
	return &MediaCore{handle: h}, nil
}

func (m *MediaCore) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle != nil {
		C.overtune_core_shutdown(m.handle)
		C.overtune_core_destroy(m.handle)
		m.handle = nil
	}
	return nil
}

func (m *MediaCore) RecordPlayProgress(trackID string, playedMs, durationMs int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return false, errors.New("media core closed")
	}
	cID := C.CString(trackID)
	defer C.free(unsafe.Pointer(cID))
	rc := C.overtune_core_record_play_progress(m.handle, cID, C.int64_t(playedMs), C.int64_t(durationMs))
	if rc < 0 {
		return false, fmt.Errorf("record_play_progress failed (%d)", int(rc))
	}
	return rc == 1, nil
}

func (m *MediaCore) GetCachedPath(trackID string) (string, bool) {
	if m == nil {
		return "", false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return "", false
	}
	cID := C.CString(trackID)
	defer C.free(unsafe.Pointer(cID))
	cPath := C.overtune_core_get_cached_path(m.handle, cID)
	if cPath == nil {
		return "", false
	}
	defer C.overtune_core_string_free(cPath)
	return C.GoString(cPath), true
}

func (m *MediaCore) UpdateQueue(playingID string, upcoming []QueueItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return errors.New("media core closed")
	}
	payload := map[string]any{
		"playingId": playingID,
		"upcoming":  upcoming,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	cStr := C.CString(string(raw))
	defer C.free(unsafe.Pointer(cStr))
	if rc := C.overtune_core_update_queue(m.handle, cStr); rc != 0 {
		return fmt.Errorf("update_queue failed (%d)", int(rc))
	}
	return nil
}

func (m *MediaCore) CacheStats() (CacheStats, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return CacheStats{}, errors.New("media core closed")
	}
	cJSON := C.overtune_core_get_cache_stats(m.handle)
	if cJSON == nil {
		return CacheStats{}, errors.New("get_cache_stats returned null")
	}
	defer C.overtune_core_string_free(cJSON)
	var out CacheStats
	if err := json.Unmarshal([]byte(C.GoString(cJSON)), &out); err != nil {
		return CacheStats{}, err
	}
	return out, nil
}

func (m *MediaCore) ClearCache() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return errors.New("media core closed")
	}
	if rc := C.overtune_core_clear_cache(m.handle); rc != 0 {
		return fmt.Errorf("clear_cache failed (%d)", int(rc))
	}
	return nil
}

func (m *MediaCore) Telemetry() (TelemetrySnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return TelemetrySnapshot{}, errors.New("media core closed")
	}
	cJSON := C.overtune_core_get_telemetry(m.handle)
	if cJSON == nil {
		return TelemetrySnapshot{}, errors.New("get_telemetry returned null")
	}
	defer C.overtune_core_string_free(cJSON)
	var out TelemetrySnapshot
	if err := json.Unmarshal([]byte(C.GoString(cJSON)), &out); err != nil {
		return TelemetrySnapshot{}, err
	}
	return out, nil
}

func (m *MediaCore) PlayTrack(req PlayTrackRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return errors.New("media core closed")
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	cReq := C.CString(string(raw))
	defer C.free(unsafe.Pointer(cReq))
	var cErr *C.char
	if rc := C.overtune_core_play_track(m.handle, cReq, &cErr); rc != 0 {
		msg := fmt.Sprintf("play_track failed (%d)", int(rc))
		if cErr != nil {
			msg = C.GoString(cErr)
			C.overtune_core_string_free(cErr)
		}
		return errors.New(msg)
	}
	return nil
}

func (m *MediaCore) Pause() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return nil
	}
	C.overtune_core_pause(m.handle)
	return nil
}

func (m *MediaCore) Resume() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return nil
	}
	C.overtune_core_resume(m.handle)
	return nil
}

func (m *MediaCore) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle == nil {
		return nil
	}
	C.overtune_core_stop(m.handle)
	return nil
}

func (m *MediaCore) HandleWake() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handle != nil {
		C.overtune_core_handle_wake(m.handle)
	}
}
