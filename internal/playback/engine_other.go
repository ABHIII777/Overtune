//go:build !android

package playback

func newNativeAudioBackend() nativeAudioBackend {
	return nil
}
