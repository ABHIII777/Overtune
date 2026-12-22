package audio

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// DecodeOptions configures optional decoding parameters such as seeking,
// HTTP headers, pitch-preserving tempo matching, telemetry, caching, and stream refresh.
type DecodeOptions struct {
	StartAt      time.Duration
	Headers      map[string]string
	TempoRatio   float64
	Refresher    SourceRefresher
	StreamOpener func(ctx context.Context) (io.ReadCloser, error)
	Telemetry    *TelemetryTracker
	Cache        *EncodedAudioCache
	CacheKey     string
}

// Decoder reads encoded audio from a local path or HTTP(S) URL and streams
// normalized stereo 48kHz float32 PCM into a bounded RingBuffer.
type Decoder interface {
	DecodeToBuffer(ctx context.Context, source string, startAt time.Duration, buf *RingBuffer) error
	DecodeWithHeaders(ctx context.Context, source string, startAt time.Duration, headers map[string]string, buf *RingBuffer) error
	DecodeWithOptions(ctx context.Context, source string, opts DecodeOptions, buf *RingBuffer) error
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

// ValidateSource verifies that source is either a valid HTTP(S) URL or an existing
// regular local file, preventing ffmpeg flag injection and pseudo-protocol abuse.
func ValidateSource(source string) (string, bool, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return "", false, fmt.Errorf("empty audio source")
	}
	if strings.ContainsAny(source, "\r\n\x00") {
		return "", false, fmt.Errorf("invalid control characters in audio source")
	}

	if strings.Contains(source, "://") {
		u, err := url.Parse(source)
		if err != nil {
			return "", false, fmt.Errorf("invalid URL: %w", err)
		}
		scheme := strings.ToLower(u.Scheme)
		if scheme != "http" && scheme != "https" {
			return "", false, fmt.Errorf("unsupported URL scheme: %s", u.Scheme)
		}
		if u.Host == "" {
			return "", false, fmt.Errorf("URL missing host")
		}
		return u.String(), true, nil
	}

	// Reject ffmpeg pseudo-protocols like concat:, lavfi:, pipe:, subfile:
	if idx := strings.IndexByte(source, ':'); idx > 0 && !strings.HasPrefix(source, "/") {
		return "", false, fmt.Errorf("unsupported source protocol prefix")
	}

	abs, err := filepath.Abs(filepath.Clean(source))
	if err != nil {
		return "", false, fmt.Errorf("invalid file path: %w", err)
	}
	if strings.HasPrefix(filepath.Base(abs), "-") && !strings.HasPrefix(abs, "/") {
		return "", false, fmt.Errorf("invalid file path")
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", false, fmt.Errorf("stat audio file: %w", err)
	}
	if info.IsDir() {
		return "", false, fmt.Errorf("audio source is a directory")
	}
	return abs, false, nil
}

// DecodeToBuffer spawns ffmpeg to decode source starting at startAt.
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
	return d.DecodeWithOptions(ctx, source, DecodeOptions{
		StartAt: startAt,
		Headers: headers,
	}, buf)
}

// DecodeWithOptions decodes source using optional seeking, HTTP Range streaming, and tempo matching.
func (d *FFmpegDecoder) DecodeWithOptions(
	ctx context.Context,
	source string,
	opts DecodeOptions,
	buf *RingBuffer,
) error {
	validated, isRemote, err := ValidateSource(source)
	if err != nil {
		return err
	}

	args := []string{
		"-hide_banner",
		"-loglevel", "error",
	}

	var srcReader *HTTPSourceReader
	inputArg := validated
	if isRemote && opts.Cache != nil && opts.CacheKey != "" && opts.StartAt > 0 {
		if _, cached := opts.Cache.Get(opts.CacheKey); cached {
			srcReader = NewHTTPSourceReaderWithOptions(ctx, validated, opts.Headers, opts.Refresher, SourceReaderOptions{
				Telemetry:    opts.Telemetry,
				Cache:        opts.Cache,
				CacheKey:     opts.CacheKey,
				StreamOpener: opts.StreamOpener,
			})
			inputArg = "pipe:0"
			defer srcReader.Close()
		}
	}
	if srcReader == nil && isRemote && opts.StartAt == 0 {
		srcReader = NewHTTPSourceReaderWithOptions(ctx, validated, opts.Headers, opts.Refresher, SourceReaderOptions{
			Telemetry:    opts.Telemetry,
			Cache:        opts.Cache,
			CacheKey:     opts.CacheKey,
			StreamOpener: opts.StreamOpener,
		})
		inputArg = "pipe:0"
		defer srcReader.Close()
		args = append(args,
			"-fflags", "+nobuffer+discardcorrupt",
			"-probesize", "65536",
			"-analyzeduration", "500000",
		)
	} else if srcReader == nil && isRemote {
		args = append(args,
			"-probesize", "65536",
			"-analyzeduration", "500000",
			"-reconnect", "1",
			"-reconnect_streamed", "1",
			"-reconnect_delay_max", "2",
		)
		if sanitized := formatSanitizedHeaders(opts.Headers); sanitized != "" {
			args = append(args, "-headers", sanitized)
		}
	} else if !isRemote && opts.StartAt == 0 {
		args = append(args,
			"-probesize", "65536",
			"-analyzeduration", "500000",
		)
	}

	if opts.StartAt > 0 {
		args = append(args, "-ss", fmt.Sprintf("%.3f", opts.StartAt.Seconds()))
	}
	args = append(args,
		"-i", inputArg,
		"-vn",
	)
	if opts.TempoRatio >= 0.94 && opts.TempoRatio <= 1.06 && opts.TempoRatio != 1.0 {
		args = append(args, "-af", fmt.Sprintf("atempo=%.4f", opts.TempoRatio))
	}
	args = append(args,
		"-f", "f32le",
		"-acodec", "pcm_f32le",
		"-ar", fmt.Sprintf("%d", d.Format.SampleRate),
		"-ac", fmt.Sprintf("%d", d.Format.Channels),
		"pipe:1",
	)

	cmd := exec.CommandContext(ctx, d.FFmpegPath, args...)
	if srcReader != nil {
		cmd.Stdin = srcReader
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("ffmpeg stdout pipe: %w", err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}

	const chunkSamples = 4096
	raw := make([]byte, chunkSamples*4)
	pcm := make([]float32, chunkSamples)
	decodeStart := time.Now()
	var totalSamples int64

	var decodeErr error
	for {
		n, readErr := io.ReadFull(stdout, raw)
		if n >= 4 {
			samples := n / 4
			for i := 0; i < samples; i++ {
				bits := binary.LittleEndian.Uint32(raw[i*4 : i*4+4])
				pcm[i] = math.Float32frombits(bits)
			}
			if opts.Telemetry != nil {
				if totalSamples == 0 {
					opts.Telemetry.RecordFirstPCM()
				}
				totalSamples += int64(samples)
				if elapsed := time.Since(decodeStart).Seconds(); elapsed > 0.05 {
					decodedSec := d.Format.DurationForSamples(int(totalSamples)).Seconds()
					opts.Telemetry.RecordDecoderThroughput(decodedSec / elapsed)
				}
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
		errMsg := strings.TrimSpace(stderrBuf.String())
		if len(errMsg) > 512 {
			errMsg = errMsg[:512]
		}
		if errMsg != "" {
			return fmt.Errorf("ffmpeg exited with error: %w (%s)", waitErr, errMsg)
		}
		return fmt.Errorf("ffmpeg exited with error: %w", waitErr)
	}

	buf.MarkEOF()
	return nil
}

func formatSanitizedHeaders(headers map[string]string) string {
	if len(headers) == 0 {
		return ""
	}
	var hb strings.Builder
	for k, v := range headers {
		if strings.ContainsAny(k, "\r\n\x00:") || strings.ContainsAny(v, "\r\n\x00") {
			continue
		}
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		hb.WriteString(k)
		hb.WriteString(": ")
		hb.WriteString(v)
		hb.WriteString("\r\n")
	}
	return hb.String()
}

func writeBlocking(ctx context.Context, buf *RingBuffer, samples []float32) error {
	offset := 0
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for offset < len(samples) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n := buf.Write(samples[offset:])
		offset += n
		if offset < len(samples) {
			if timer == nil {
				timer = time.NewTimer(5 * time.Millisecond)
			} else {
				timer.Reset(5 * time.Millisecond)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return nil
}
