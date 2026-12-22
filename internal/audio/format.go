package audio

import "time"

const (
	DefaultSampleRate = 48000
	DefaultChannels   = 2
)

// PCMFormat describes the normalized internal audio format used across buffers and mixer.
type PCMFormat struct {
	SampleRate int
	Channels   int
}

// DefaultFormat returns Overtune's canonical stereo 48kHz float32 PCM format.
func DefaultFormat() PCMFormat {
	return PCMFormat{
		SampleRate: DefaultSampleRate,
		Channels:   DefaultChannels,
	}
}

// SamplesForDuration returns the total number of float32 samples (across all channels)
// needed for the given duration.
func (f PCMFormat) SamplesForDuration(d time.Duration) int {
	if f.SampleRate <= 0 || f.Channels <= 0 || d <= 0 {
		return 0
	}
	frames := int64(d) * int64(f.SampleRate) / int64(time.Second)
	return int(frames) * f.Channels
}

// DurationForSamples converts a sample count (across all channels) to a time.Duration.
func (f PCMFormat) DurationForSamples(samples int) time.Duration {
	if f.SampleRate <= 0 || f.Channels <= 0 || samples <= 0 {
		return 0
	}
	frames := int64(samples / f.Channels)
	return time.Duration(frames) * time.Second / time.Duration(f.SampleRate)
}
