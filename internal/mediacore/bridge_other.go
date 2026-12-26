//go:build !darwin

package mediacore

import "errors"

// MediaCore is a no-op stub on platforms where Rust libovertune_media_core is not linked yet.
type MediaCore struct{}

func New(_ Config) (*MediaCore, error) {
	return nil, errors.New("rust media core unavailable on this platform")
}

func (m *MediaCore) Close() error                                         { return nil }
func (m *MediaCore) RecordPlayProgress(_ string, _, _ int64) (bool, error) { return false, nil }
func (m *MediaCore) GetCachedPath(_ string) (string, bool)                 { return "", false }
func (m *MediaCore) UpdateQueue(_ string, _ []QueueItem) error             { return nil }
func (m *MediaCore) CacheStats() (CacheStats, error)                       { return CacheStats{}, nil }
func (m *MediaCore) ClearCache() error                                     { return nil }
func (m *MediaCore) Telemetry() (TelemetrySnapshot, error)                 { return TelemetrySnapshot{}, nil }
func (m *MediaCore) PlayTrack(_ PlayTrackRequest) error                    { return nil }
func (m *MediaCore) Pause() error                                          { return nil }
func (m *MediaCore) Resume() error                                         { return nil }
func (m *MediaCore) Stop() error                                           { return nil }
func (m *MediaCore) HandleWake()                                           {}
