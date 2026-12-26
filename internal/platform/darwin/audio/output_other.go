//go:build !darwin

package audio

import "overtune/internal/audio"

// NewCoreAudioOutput returns a fallback output device on non-darwin targets.
func NewCoreAudioOutput() audio.OutputDevice {
	return audio.NewNullOutput()
}
