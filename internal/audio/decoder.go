package audio

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os/exec"
	"strings"
	"time"
)

// Decoder reads encoded audio from a local path or HTTP(S) URL and streams
// normalized stereo 48kHz float32 PCM into a bounded RingBuffer.
type Decoder interface {
	DecodeToBuffer(ctx context.Context, source string, startAt time.Duration, buf *RingBuffer) error
	DecodeWithHeaders(ctx context.Context, source string, startAt time.Duration, headers map[string]string, buf *RingBuffer) error
}

// FFmpegDecoder decodes local files and HTTP(S) audio streams via an out-of-process
// ffmpeg invocation, keeping GPL FFmpeg codecs isolated from the Go binary.
type FFmpegDecoder struct {
	FFmpegPath string
	Format     PCMFormat
}

// NewFFmpegDecoder creates a decoder using ffmpeg from PATH (or explicit path).
func NewFFmpegDecoder(ffmpegPath string) *FFmpegDecoder {
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}
	return &FFmpegDecoder{
		FFmpegPath: ffmpegPath,
		Format:     DefaultFormat(),
	}
}

func (d *FFmpegDecoder) DecodeToBuffer(
	ctx context.Context,
	source string,
	startAt time.Duration,
	buf *RingBuffer,
) error {
	return d.DecodeWithHeaders(ctx, source, startAt, nil, buf)
}

// DecodeWithHeaders spawns ffmpeg to decode source starting at startAt with optional HTTP headers.
func (d *FFmpegDecoder) DecodeWithHeaders(
	ctx context.Context,
	source string,
	startAt time.Duration,
	headers map[string]string,
	buf *RingBuffer,
) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("empty audio source")
	}

	args := []string{
		"-hide_banner",
		"-loglevel", "error",
	}
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		args = append(args,
			"-reconnect", "1",
			"-reconnect_streamed", "1",
			"-reconnect_delay_max", "2",
		)
		if len(headers) > 0 {
			var hb strings.Builder
			for k, v := range headers {
				hb.WriteString(k)
				hb.WriteString(": ")
				hb.WriteString(v)
				hb.WriteString("\r\n")
			}
			args = append(args, "-headers", hb.String())
		}
	}
	if startAt > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", startAt.Seconds()))
	}
	args = append(args,
		"-i", source,
		"-vn",
		"-f", "f32le",
		"-acodec", "pcm_f32le",
		"-ar", fmt.Sprintf("%d", d.Format.SampleRate),
		"-ac", fmt.Sprintf("%d", d.Format.Channels),
		"pipe:1",
	)

	cmd := exec.CommandContext(ctx, d.FFmpegPath, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("ffmpeg stdout pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	const chunkSamples = 4096
	raw := make([]byte, chunkSamples*4)
	pcm := make([]float32, chunkSamples)

	var decodeErr error
	for {
		n, readErr := io.ReadFull(stdout, raw)
		if n >= 4 {
			samples := n / 4
			for i := 0; i < samples; i++ {
				bits := binary.LittleEndian.Uint32(raw[i*4 : i*4+4])
				pcm[i] = math.Float32frombits(bits)
			}
			if err := writeBlocking(ctx, buf, pcm[:samples]); err != nil {
				decodeErr = err
				break
			}
		}
		if readErr != nil {
			if readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
				decodeErr = readErr
			}
			break
		}
	}

	waitErr := cmd.Wait()
	if decodeErr != nil {
		return decodeErr
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		return fmt.Errorf("ffmpeg exited with error: %w", waitErr)
	}

	buf.MarkEOF()
	return nil
}

func writeBlocking(ctx context.Context, buf *RingBuffer, samples []float32) error {
	offset := 0
	for offset < len(samples) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n := buf.Write(samples[offset:])
		offset += n
		if offset < len(samples) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	return nil
}
