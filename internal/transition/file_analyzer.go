package transition

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os/exec"

	"overtune/internal/audio"
)

// AnalyzeAudioFile decodes up to 45 seconds of a local audio file via ffmpeg
// and extracts BPM, loudness, energy, intro/outro silence, and beat grid.
func AnalyzeAudioFile(ctx context.Context, trackID, filePath, ffmpegPath string) (TrackAnalysis, error) {
	validated, isRemote, err := audio.ValidateSource(filePath)
	if err != nil {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, err
	}
	if isRemote {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, fmt.Errorf("file analyzer requires a local file")
	}
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}

	const sr = audio.DefaultSampleRate
	const ch = audio.DefaultChannels
	cmd := exec.CommandContext(ctx, ffmpegPath,
		"-hide_banner", "-loglevel", "error",
		"-t", "45",
		"-i", validated,
		"-vn",
		"-f", "f32le",
		"-acodec", "pcm_f32le",
		"-ar", fmt.Sprintf("%d", sr),
		"-ac", fmt.Sprintf("%d", ch),
		"pipe:1",
	)
	rawBytes, err := cmd.Output()
	if err != nil && len(rawBytes) < 4 {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, fmt.Errorf("ffmpeg analysis decode failed: %w", err)
	}

	numSamples := len(rawBytes) / 4
	if numSamples == 0 {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, io.ErrUnexpectedEOF
	}
	samples := make([]float32, numSamples)
	for i := 0; i < numSamples; i++ {
		bits := binary.LittleEndian.Uint32(rawBytes[i*4 : i*4+4])
		samples[i] = math.Float32frombits(bits)
	}

	analysis := AnalyzePCM(trackID, samples, sr, ch)
	return analysis, nil
}
