package playback

import "time"

type nativeAudioBackend interface {
	Play(source string, headers map[string]string, startAt time.Duration, startPaused bool) error
	Pause() error
	Resume() error
	Stop() error
	Seek(pos time.Duration) error
	SetVolume(v float64)
	SetMuted(muted bool)
	Position() time.Duration
	IsBuffering() bool
	SetCallbacks(onEOF func(), onErr func(error))
	Close() error
}
