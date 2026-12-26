//go:build android

package playback

import androidaudio "overtune/internal/platform/android/audio"

func newNativeAudioBackend() nativeAudioBackend {
	return androidaudio.NewPlayer()
}
