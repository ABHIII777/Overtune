package audio

import (
	"sync"
	"sync/atomic"
	"time"
)

// StreamingTelemetry captures end-to-end streaming, decoding, buffering,
// and playback timing metrics for observability and adaptive tuning.
type StreamingTelemetry struct {
	DNSMs                float64 `json:"dnsMs"`
	ConnectMs            float64 `json:"connectMs"`
	TLSMs                float64 `json:"tlsMs"`
	TTFBMs               float64 `json:"ttfbMs"`
	StreamResolutionMs   int64   `json:"streamResolutionMs"`
	TimeToFirstPCMMs     int64   `json:"timeToFirstPcmMs"`
	TimeToFirstAudibleMs int64   `json:"timeToFirstAudibleMs"`
	NetworkThroughputBps float64 `json:"networkThroughputBps"`
	EncodedBufferBytes   int     `json:"encodedBufferBytes"`
	EncodedBufferCap     int     `json:"encodedBufferCap"`
	PCMBufferSamples     int     `json:"pcmBufferSamples"`
	PCMBufferCap         int     `json:"pcmBufferCap"`
	DecoderThroughputX   float64 `json:"decoderThroughputX"`
	UnderrunCount        uint64  `json:"underrunCount"`
	TrackSwitchLatencyMs int64   `json:"trackSwitchLatencyMs"`
	SelectedMimeType     string  `json:"selectedMimeType,omitempty"`
	SelectedBitrateBps   int     `json:"selectedBitrateBps,omitempty"`
	CacheHit             bool    `json:"cacheHit"`
}

// TelemetryTracker collects streaming and playback telemetry safely across goroutines.
type TelemetryTracker struct {
	mu   sync.RWMutex
	data StreamingTelemetry

	playRequestedAt atomic.Int64 // unix nano
	firstPCMDone    atomic.Bool
	firstAudible    atomic.Bool
}

// NewTelemetryTracker creates an empty TelemetryTracker.
func NewTelemetryTracker() *TelemetryTracker {
	return &TelemetryTracker{}
}

// MarkPlayRequested resets per-track latency timers when a track play is initiated.
func (t *TelemetryTracker) MarkPlayRequested(switchLatencyMs int64) {
	t.playRequestedAt.Store(time.Now().UnixNano())
	t.firstPCMDone.Store(false)
	t.firstAudible.Store(false)

	t.mu.Lock()
	t.data.TrackSwitchLatencyMs = switchLatencyMs
	t.data.TimeToFirstPCMMs = 0
	t.data.TimeToFirstAudibleMs = 0
	t.data.CacheHit = false
	t.mu.Unlock()
}

// RecordStreamResolution records how long stream URL resolution took and selected format metadata.
func (t *TelemetryTracker) RecordStreamResolution(d time.Duration, mimeType string, bitrateBps int, cacheHit bool) {
	t.mu.Lock()
	t.data.StreamResolutionMs = d.Milliseconds()
	if mimeType != "" {
		t.data.SelectedMimeType = mimeType
	}
	if bitrateBps > 0 {
		t.data.SelectedBitrateBps = bitrateBps
	}
	t.data.CacheHit = cacheHit
	t.mu.Unlock()
}

// RecordNetworkTiming records HTTP connection and throughput metrics.
func (t *TelemetryTracker) RecordNetworkTiming(dns, connect, tls, ttfb time.Duration, throughputBps float64) {
	t.mu.Lock()
	if dns > 0 {
		t.data.DNSMs = float64(dns.Microseconds()) / 1000.0
	}
	if connect > 0 {
		t.data.ConnectMs = float64(connect.Microseconds()) / 1000.0
	}
	if tls > 0 {
		t.data.TLSMs = float64(tls.Microseconds()) / 1000.0
	}
	if ttfb > 0 {
		t.data.TTFBMs = float64(ttfb.Microseconds()) / 1000.0
	}
	if throughputBps > 0 {
		t.data.NetworkThroughputBps = throughputBps
	}
	t.mu.Unlock()
}

// RecordEncodedBuffer updates encoded read-ahead buffer occupancy.
func (t *TelemetryTracker) RecordEncodedBuffer(used, capacity int) {
	t.mu.Lock()
	t.data.EncodedBufferBytes = used
	t.data.EncodedBufferCap = capacity
	t.mu.Unlock()
}

// RecordFirstPCM records time from play request to first decoded PCM sample.
func (t *TelemetryTracker) RecordFirstPCM() {
	if t.firstPCMDone.Swap(true) {
		return
	}
	start := t.playRequestedAt.Load()
	if start <= 0 {
		return
	}
	elapsed := time.Since(time.Unix(0, start)).Milliseconds()
	t.mu.Lock()
	t.data.TimeToFirstPCMMs = elapsed
	t.mu.Unlock()
}

// RecordFirstAudible records time from play request to first non-empty audio output render.
func (t *TelemetryTracker) RecordFirstAudible() {
	if t.firstAudible.Swap(true) {
		return
	}
	start := t.playRequestedAt.Load()
	if start <= 0 {
		return
	}
	elapsed := time.Since(time.Unix(0, start)).Milliseconds()
	t.mu.Lock()
	t.data.TimeToFirstAudibleMs = elapsed
	t.mu.Unlock()
}

// RecordDecoderThroughput records decoder speed as a multiple of real-time playback.
func (t *TelemetryTracker) RecordDecoderThroughput(realtimeX float64) {
	t.mu.Lock()
	t.data.DecoderThroughputX = realtimeX
	t.mu.Unlock()
}

// Snapshot returns a point-in-time copy of all telemetry, merging live PCM buffer stats.
func (t *TelemetryTracker) Snapshot(pcmAvail, pcmCap int, underruns uint64) StreamingTelemetry {
	t.mu.RLock()
	out := t.data
	t.mu.RUnlock()
	out.PCMBufferSamples = pcmAvail
	out.PCMBufferCap = pcmCap
	out.UnderrunCount = underruns
	return out
}
