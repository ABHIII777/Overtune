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

// AnalyzeAudioFile stream-decodes up to 30 seconds of a local audio file via ffmpeg
// and extracts BPM, Camelot key, loudness, energy, intro/outro silence, and beat grid.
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
	const maxSeconds = 30
	cmd := exec.CommandContext(ctx, ffmpegPath,
		"-hide_banner", "-loglevel", "error",
		"-t", fmt.Sprintf("%d", maxSeconds),
		"-i", validated,
		"-vn",
		"-f", "f32le",
		"-acodec", "pcm_f32le",
		"-ar", fmt.Sprintf("%d", sr),
		"-ac", fmt.Sprintf("%d", ch),
		"pipe:1",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, fmt.Errorf("ffmpeg pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, fmt.Errorf("start ffmpeg: %w", err)
	}

	const chunkSamples = 4096
	raw := make([]byte, chunkSamples*4)
	maxSamples := sr * ch * maxSeconds
	samples := make([]float32, 0, sr*ch*5)

	var readErr error
	for len(samples) < maxSamples {
		n, rErr := io.ReadFull(stdout, raw)
		if n >= 4 {
			count := n / 4
			for i := 0; i < count && len(samples) < maxSamples; i++ {
				bits := binary.LittleEndian.Uint32(raw[i*4 : i*4+4])
				samples = append(samples, math.Float32frombits(bits))
			}
		}
		if rErr != nil {
			if rErr != io.EOF && rErr != io.ErrUnexpectedEOF {
				readErr = rErr
			}
			break
		}
	}

	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, ctx.Err()
	}
	if readErr != nil {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, readErr
	}
	if waitErr != nil {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, fmt.Errorf("ffmpeg exited with error: %w", waitErr)
	}
	if len(samples) == 0 {
		return TrackAnalysis{TrackID: trackID, Status: StatusFailed}, io.ErrUnexpectedEOF
	}

	return AnalyzePCM(trackID, samples, sr, ch), nil
}
