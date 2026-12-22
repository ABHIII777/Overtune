package audio

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// generateTestWAV writes a deterministic 48kHz stereo 16-bit PCM WAV file of duration d.
func generateTestWAV(tb testing.TB, dir string, d time.Duration) string {
	tb.Helper()
	const sr = 48000
	const ch = 2
	frames := int(d.Seconds() * sr)
	dataBytes := frames * ch * 2
	var buf bytes.Buffer
	buf.Grow(44 + dataBytes)
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+dataBytes))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(&buf, binary.LittleEndian, uint16(ch))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sr))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sr*ch*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(ch*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(dataBytes))
	for i := 0; i < frames; i++ {
		s := int16(math.Sin(2*math.Pi*440*float64(i)/sr) * 12000)
		_ = binary.Write(&buf, binary.LittleEndian, s)
		_ = binary.Write(&buf, binary.LittleEndian, s)
	}
	p := filepath.Join(dir, "fixture.wav")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		tb.Fatalf("write wav: %v", err)
	}
	return p
}

func startRangeTestServer(data []byte, rtt time.Duration) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rtt > 0 {
			time.Sleep(rtt)
		}
		rng := r.Header.Get("Range")
		if strings.HasPrefix(rng, "bytes=") {
			parts := strings.SplitN(strings.TrimPrefix(rng, "bytes="), "-", 2)
			start, _ := strconv.Atoi(parts[0])
			end := len(data) - 1
			if len(parts) == 2 && parts[1] != "" {
				if parsedEnd, err := strconv.Atoi(parts[1]); err == nil && parsedEnd < end {
					end = parsedEnd
				}
			}
			if start >= len(data) {
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			if end >= len(data) {
				end = len(data) - 1
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(data)))
			w.Header().Set("Content-Length", strconv.Itoa(end-start+1))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(data[start : end+1])
			return
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}))
}

func BenchmarkLocalDecodeTimeToFirstPCM(b *testing.B) {
	wavPath := generateTestWAV(b, b.TempDir(), 4*time.Second)
	dec := NewFFmpegDecoder("ffmpeg")
	buf := NewRingBuffer(DefaultFormat().SamplesForDuration(12 * time.Second))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() {
			done <- dec.DecodeToBuffer(ctx, wavPath, 0, buf)
		}()
		for buf.Available() == 0 {
			time.Sleep(100 * time.Microsecond)
		}
		cancel()
		<-done
	}
}

func BenchmarkRemoteRangeReaderThroughput(b *testing.B) {
	payload := bytes.Repeat([]byte{0x55}, 1024*1024) // 1 MB
	srv := startRangeTestServer(payload, 2*time.Millisecond)
	defer srv.Close()

	scratch := make([]byte, 32*1024)
	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		r := NewHTTPSourceReader(ctx, srv.URL, nil, nil)
		for {
			_, err := r.Read(scratch)
			if err != nil {
				break
			}
		}
		_ = r.Close()
		cancel()
	}
}

func BenchmarkRingBufferSPSC(b *testing.B) {
	rb := NewRingBuffer(DefaultFormat().SamplesForDuration(4 * time.Second))
	src := make([]float32, 4096)
	dst := make([]float32, 4096)
	b.SetBytes(int64(len(src) * 4))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rb.Write(src)
		rb.ReadInto(dst)
	}
}

func BenchmarkRemoteRangeReaderCachedWarmStart(b *testing.B) {
	payload := bytes.Repeat([]byte{0x55}, 1024*1024) // 1 MB
	cache := NewEncodedAudioCache(8 * 1024 * 1024)
	cache.Put("track-warm|audio/webm", payload)
	scratch := make([]byte, 32*1024)

	b.SetBytes(int64(len(payload)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewHTTPSourceReaderWithOptions(context.Background(), "http://unused.local/stream", nil, nil, SourceReaderOptions{
			Cache:    cache,
			CacheKey: "track-warm|audio/webm",
		})
		for {
			_, err := r.Read(scratch)
			if err != nil {
				break
			}
		}
		_ = r.Close()
	}
}

func TestHTTPSourceReaderTelemetryAndCache(t *testing.T) {
	payload := bytes.Repeat([]byte{0xAB}, 512*1024)
	srv := startRangeTestServer(payload, 2*time.Millisecond)
	defer srv.Close()

	cache := NewEncodedAudioCache(4 * 1024 * 1024)
	tracker := NewTelemetryTracker()
	tracker.MarkPlayRequested(0)

	// Cold read populates cache + network telemetry.
	r1 := NewHTTPSourceReaderWithOptions(context.Background(), srv.URL, nil, nil, SourceReaderOptions{
		Telemetry: tracker,
		Cache:     cache,
		CacheKey:  "t1|audio/webm",
	})
	buf := make([]byte, 16*1024)
	total := 0
	for {
		n, err := r1.Read(buf)
		total += n
		if err != nil {
			break
		}
	}
	_ = r1.Close()
	if total != len(payload) {
		t.Fatalf("cold read got %d bytes, want %d", total, len(payload))
	}

	snap1 := tracker.Snapshot(0, 100, 0)
	if snap1.TTFBMs <= 0 || snap1.NetworkThroughputBps <= 0 {
		t.Fatalf("expected positive TTFB and throughput telemetry, got %+v", snap1)
	}
	if used, entries := cache.Stats(); entries != 1 || used != len(payload) {
		t.Fatalf("expected cache 1 entry / %d bytes, got %d / %d", len(payload), entries, used)
	}

	// Warm read hits cache without network.
	r2 := NewHTTPSourceReaderWithOptions(context.Background(), "http://127.0.0.1:0/dead", nil, nil, SourceReaderOptions{
		Telemetry: tracker,
		Cache:     cache,
		CacheKey:  "t1|audio/webm",
	})
	warmTotal := 0
	for {
		n, err := r2.Read(buf)
		warmTotal += n
		if err != nil {
			break
		}
	}
	_ = r2.Close()
	if warmTotal != len(payload) {
		t.Fatalf("warm read got %d bytes, want %d", warmTotal, len(payload))
	}
	if snap2 := tracker.Snapshot(0, 100, 0); !snap2.CacheHit {
		t.Fatalf("expected CacheHit=true on warm read")
	}
}

func TestRemoteMidTrackSeek(t *testing.T) {
	wavPath := generateTestWAV(t, t.TempDir(), 4*time.Second)
	raw, err := os.ReadFile(wavPath)
	if err != nil {
		t.Fatalf("read wav: %v", err)
	}
	srv := startRangeTestServer(raw, 1*time.Millisecond)
	defer srv.Close()

	dec := NewFFmpegDecoder("ffmpeg")
	buf := NewRingBuffer(DefaultFormat().SamplesForDuration(5 * time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := dec.DecodeWithOptions(ctx, srv.URL, DecodeOptions{
		StartAt: 2 * time.Second,
	}, buf); err != nil {
		t.Fatalf("mid-track seek decode failed: %v", err)
	}
	gotDur := DefaultFormat().DurationForSamples(buf.Available())
	if gotDur < 1500*time.Millisecond || gotDur > 2500*time.Millisecond {
		t.Fatalf("expected ~2s decoded audio after 2s seek, got %v", gotDur)
	}
}
