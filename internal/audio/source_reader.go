package audio

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

const (
	minChunkSize       = 64 * 1024       // 64 KB
	initialChunkSize   = 128 * 1024      // 128 KB for fast TTFB
	maxChunkSize       = 1024 * 1024     // 1 MB on high-throughput links
	encodedBufCapacity = 2 * 1024 * 1024 // 2 MB bounded encoded read-ahead ring
	readScratchSize    = 64 * 1024       // 64 KB reusable HTTP read buffer
)

// sharedHTTPTransport reuses TCP/TLS/HTTP2 connections across tracks, seeks, and preloads.
var sharedHTTPTransport = &http.Transport{
	Proxy: http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          32,
	MaxIdleConnsPerHost:   8,
	MaxConnsPerHost:       16,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   5 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	DisableCompression:    true,
}

var sharedHTTPClient = &http.Client{
	Transport: sharedHTTPTransport,
	// Do not set http.Client.Timeout here: it caps the entire response body lifetime
	// and kills long-lived/backpressured audio streams after ~20-45s. Connection, TLS,
	// and header timeouts are enforced by sharedHTTPTransport, and per-read stalls are
	// handled by readWithIdleTimeout.
}

var encodedRingPool = sync.Pool{
	New: func() any {
		return make([]byte, encodedBufCapacity)
	},
}

// SourceRefresher resolves a fresh stream URL and headers when an upstream URL expires (401/403).
type SourceRefresher func(ctx context.Context) (url string, headers map[string]string, err error)

// SourceReaderOptions configures optional telemetry, fallback stream opener, and bounded encoded caching.
type SourceReaderOptions struct {
	Telemetry    *TelemetryTracker
	Cache        *EncodedAudioCache
	CacheKey     string
	StreamOpener func(ctx context.Context) (io.ReadCloser, error)
}

// HTTPSourceReader streams remote audio in a dedicated prefetch goroutine into a bounded
// encoded-byte circular buffer, separating network I/O from demuxing/decoding.
// It supports HTTP Range requests (with adaptive chunk sizing), progressive 200 OK streams,
// persistent HTTP/2 connection pooling, transparent 401/403 URL refresh, and optional caching.
type HTTPSourceReader struct {
	ctx       context.Context
	cancel    context.CancelFunc
	client    *http.Client
	url          string
	headers      map[string]string
	refresher    SourceRefresher
	streamOpener func(ctx context.Context) (io.ReadCloser, error)
	telemetry    *TelemetryTracker
	cache        *EncodedAudioCache
	cacheKey     string

	// Cached fast-path reader (if hit in EncodedAudioCache).
	cachedReader *bytes.Reader

	// Bounded circular buffer for encoded bytes.
	mu        sync.Mutex
	cond      *sync.Cond
	ring      []byte
	head      int // read offset
	tail      int // write offset
	used      int
	eof       bool
	closed    bool
	fetchErr  error
	chunkSize int64
	offset    int64
	totalSize int64 // -1 if unknown
	refreshed bool
	noRange   bool

	// Optional bounded recording buffer for populating EncodedAudioCache on clean EOF.
	cacheAccum     []byte
	cacheOverflow  bool
	prefetchDoneCh chan struct{}
}

// NewHTTPSourceReader creates a bounded adaptive HTTP reader for a validated HTTP(S) URL.
func NewHTTPSourceReader(
	ctx context.Context,
	url string,
	headers map[string]string,
	refresher SourceRefresher,
) *HTTPSourceReader {
	return NewHTTPSourceReaderWithOptions(ctx, url, headers, refresher, SourceReaderOptions{})
}

// NewHTTPSourceReaderWithOptions creates an adaptive HTTP reader with optional telemetry and caching.
func NewHTTPSourceReaderWithOptions(
	ctx context.Context,
	url string,
	headers map[string]string,
	refresher SourceRefresher,
	opts SourceReaderOptions,
) *HTTPSourceReader {
	if opts.Cache != nil && opts.CacheKey != "" {
		if data, ok := opts.Cache.Get(opts.CacheKey); ok {
			if opts.Telemetry != nil {
				opts.Telemetry.RecordStreamResolution(0, "", 0, true)
				opts.Telemetry.RecordEncodedBuffer(len(data), len(data))
			}
			return &HTTPSourceReader{
				cachedReader: bytes.NewReader(data),
				telemetry:    opts.Telemetry,
			}
		}
	}

	rCtx, cancel := context.WithCancel(ctx)
	ringBuf := encodedRingPool.Get().([]byte)
	r := &HTTPSourceReader{
		ctx:            rCtx,
		cancel:         cancel,
		client:         sharedHTTPClient,
		url:            url,
		headers:        headers,
		refresher:      refresher,
		streamOpener:   opts.StreamOpener,
		telemetry:      opts.Telemetry,
		cache:          opts.Cache,
		cacheKey:       opts.CacheKey,
		ring:           ringBuf,
		chunkSize:      initialChunkSize,
		totalSize:      -1,
		prefetchDoneCh: make(chan struct{}),
	}
	r.cond = sync.NewCond(&r.mu)
	go r.prefetchLoop()
	return r
}

func (r *HTTPSourceReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.cachedReader != nil {
		return r.cachedReader.Read(p)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for r.used == 0 && !r.eof && !r.closed && r.fetchErr == nil {
		r.cond.Wait()
	}

	if r.used > 0 {
		n := r.used
		if n > len(p) {
			n = len(p)
		}
		first := len(r.ring) - r.head
		if first > n {
			first = n
		}
		copy(p[:first], r.ring[r.head:r.head+first])
		if n > first {
			copy(p[first:n], r.ring[0:n-first])
		}
		r.head = (r.head + n) % len(r.ring)
		r.used -= n
		if r.telemetry != nil {
			r.telemetry.RecordEncodedBuffer(r.used, len(r.ring))
		}
		r.cond.Signal()
		return n, nil
	}

	if r.fetchErr != nil {
		return 0, r.fetchErr
	}
	return 0, io.EOF
}

func (r *HTTPSourceReader) writeRing(data []byte) bool {
	offset := 0
	for offset < len(data) {
		r.mu.Lock()
		for r.used == len(r.ring) && !r.closed && r.ctx.Err() == nil {
			r.cond.Wait()
		}
		if r.closed || r.ctx.Err() != nil {
			r.mu.Unlock()
			return false
		}
		free := len(r.ring) - r.used
		n := len(data) - offset
		if n > free {
			n = free
		}
		first := len(r.ring) - r.tail
		if first > n {
			first = n
		}
		copy(r.ring[r.tail:r.tail+first], data[offset:offset+first])
		if n > first {
			copy(r.ring[0:n-first], data[offset+first:offset+n])
		}
		r.tail = (r.tail + n) % len(r.ring)
		r.used += n
		if r.telemetry != nil {
			r.telemetry.RecordEncodedBuffer(r.used, len(r.ring))
		}
		r.cond.Signal()
		r.mu.Unlock()

		if r.cache != nil && r.cacheKey != "" && !r.cacheOverflow {
			if len(r.cacheAccum)+n <= defaultAudioCacheMaxItemSz {
				r.cacheAccum = append(r.cacheAccum, data[offset:offset+n]...)
			} else {
				r.cacheOverflow = true
				r.cacheAccum = nil
			}
		}
		offset += n
	}
	return true
}

func (r *HTTPSourceReader) finishPrefetch(err error) {
	if err == nil && r.cache != nil && r.cacheKey != "" && !r.cacheOverflow && len(r.cacheAccum) > 0 {
		r.cache.Put(r.cacheKey, r.cacheAccum)
		r.cacheAccum = nil
	}
	r.mu.Lock()
	if err != nil {
		r.fetchErr = err
	} else {
		r.eof = true
	}
	r.cond.Broadcast()
	r.mu.Unlock()
	close(r.prefetchDoneCh)
}

func (r *HTTPSourceReader) prefetchLoop() {
	scratch := make([]byte, readScratchSize)
	const maxAttempts = 3

	for {
		if r.ctx.Err() != nil {
			r.finishPrefetch(r.ctx.Err())
			return
		}
		r.mu.Lock()
		closed := r.closed
		total := r.totalSize
		off := r.offset
		chunkSz := r.chunkSize
		curURL := r.url
		curHeaders := r.headers
		r.mu.Unlock()

		if closed {
			r.finishPrefetch(nil)
			return
		}
		if total >= 0 && off >= total {
			r.finishPrefetch(nil)
			return
		}

		// Wait for at least minChunkSize free in the ring before opening the next HTTP
		// request so the response body is drained promptly without idling on the wire.
		r.mu.Lock()
		for len(r.ring)-r.used < minChunkSize && !r.closed && r.ctx.Err() == nil {
			r.cond.Wait()
		}
		closed = r.closed
		r.mu.Unlock()
		if closed || r.ctx.Err() != nil {
			r.finishPrefetch(r.ctx.Err())
			return
		}

		end := off + chunkSz - 1
		if total >= 0 && end >= total {
			end = total - 1
		}

		var lastErr error
		chunkSucceeded := false
		for attempt := 0; attempt < maxAttempts; attempt++ {
			if r.ctx.Err() != nil {
				r.finishPrefetch(r.ctx.Err())
				return
			}
			r.mu.Lock()
			useNoRange := r.noRange
			r.mu.Unlock()

			var dnsStart, connStart, tlsStart, reqStart time.Time
			var dnsDur, connDur, tlsDur, ttfbDur time.Duration
			trace := &httptrace.ClientTrace{
				DNSStart: func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
				DNSDone:  func(httptrace.DNSDoneInfo) { dnsDur = time.Since(dnsStart) },
				ConnectStart: func(string, string) {
					connStart = time.Now()
				},
				ConnectDone: func(string, string, error) {
					connDur = time.Since(connStart)
				},
				TLSHandshakeStart: func() { tlsStart = time.Now() },
				TLSHandshakeDone: func(tls.ConnectionState, error) {
					tlsDur = time.Since(tlsStart)
				},
				GotFirstResponseByte: func() {
					ttfbDur = time.Since(reqStart)
				},
			}

			req, err := http.NewRequestWithContext(
				httptrace.WithClientTrace(r.ctx, trace),
				http.MethodGet,
				curURL,
				nil,
			)
			if err != nil {
				r.finishPrefetch(err)
				return
			}
			for k, v := range curHeaders {
				req.Header.Set(k, v)
			}
			if !useNoRange {
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, end))
			}

			reqStart = time.Now()
			resp, err := r.client.Do(req)
			if err != nil {
				lastErr = err
				r.adaptChunkSize(0, true)
				select {
				case <-r.ctx.Done():
					r.finishPrefetch(r.ctx.Err())
					return
				case <-time.After(time.Duration(attempt+1) * 150 * time.Millisecond):
				}
				continue
			}

			if (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) &&
				r.refresher != nil && !r.refreshed {
				resp.Body.Close()
				newURL, newHeaders, rErr := r.refresher(r.ctx)
				if rErr != nil {
					r.finishPrefetch(rErr)
					return
				}
				r.mu.Lock()
				r.url = newURL
				r.headers = newHeaders
				r.refreshed = true
				r.noRange = false
				curURL = newURL
				curHeaders = newHeaders
				r.mu.Unlock()
				continue
			}

			if resp.StatusCode == http.StatusForbidden && !useNoRange {
				resp.Body.Close()
				r.mu.Lock()
				r.noRange = true
				r.mu.Unlock()
				continue
			}

			if (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) &&
				r.streamOpener != nil {
				resp.Body.Close()
				if r.streamFromOpener(off, scratch) {
					return
				}
				r.finishPrefetch(fmt.Errorf("HTTP %d from media source", resp.StatusCode))
				return
			}

			if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
				resp.Body.Close()
				r.finishPrefetch(nil)
				return
			}

			if resp.StatusCode == http.StatusOK {
				// Progressive HTTP without Range support: if resuming mid-stream (off > 0),
				// fast-forward past already-delivered bytes before writing to ring.
				if off > 0 {
					if err := discardNWithIdleTimeout(resp.Body, off, scratch, 15*time.Second); err != nil {
						resp.Body.Close()
						r.finishPrefetch(err)
						return
					}
				}
				streamBytes := int64(0)
				for {
					n, readErr := readWithIdleTimeout(resp.Body, scratch, 15*time.Second)
					if n > 0 {
						streamBytes += int64(n)
						if !r.writeRing(scratch[:n]) {
							resp.Body.Close()
							r.finishPrefetch(r.ctx.Err())
							return
						}
					}
					if readErr == io.EOF {
						resp.Body.Close()
						if r.telemetry != nil {
							elapsed := time.Since(reqStart).Seconds()
							var bps float64
							if elapsed > 0 {
								bps = float64(streamBytes) / elapsed
							}
							r.telemetry.RecordNetworkTiming(dnsDur, connDur, tlsDur, ttfbDur, bps)
						}
						r.finishPrefetch(nil)
						return
					}
					if readErr != nil {
						resp.Body.Close()
						if streamBytes > 0 {
							// Resume from the last received byte on transient drop.
							r.mu.Lock()
							r.offset += streamBytes
							r.mu.Unlock()
							lastErr = readErr
							break
						}
						r.finishPrefetch(readErr)
						return
					}
				}
				continue
			}

			if resp.StatusCode != http.StatusPartialContent {
				resp.Body.Close()
				lastErr = fmt.Errorf("HTTP %d from media source", resp.StatusCode)
				if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
					r.adaptChunkSize(0, true)
					select {
					case <-r.ctx.Done():
						r.finishPrefetch(r.ctx.Err())
						return
					case <-time.After(time.Duration(attempt+1) * 150 * time.Millisecond):
					}
					continue
				}
				r.finishPrefetch(lastErr)
				return
			}

			if cr := resp.Header.Get("Content-Range"); cr != "" {
				var s, e, parsedTotal int64
				if n, _ := fmt.Sscanf(cr, "bytes %d-%d/%d", &s, &e, &parsedTotal); n == 3 && parsedTotal > 0 {
					r.mu.Lock()
					r.totalSize = parsedTotal
					r.mu.Unlock()
				}
			}

			var chunkBytes int64
			for {
				n, readErr := readWithIdleTimeout(resp.Body, scratch, 15*time.Second)
				if n > 0 {
					chunkBytes += int64(n)
					if !r.writeRing(scratch[:n]) {
						resp.Body.Close()
						r.finishPrefetch(r.ctx.Err())
						return
					}
				}
				if readErr == io.EOF {
					break
				}
				if readErr != nil {
					lastErr = readErr
					chunkBytes = -1
					break
				}
			}
			resp.Body.Close()

			if chunkBytes < 0 {
				r.adaptChunkSize(0, true)
				continue
			}

			elapsed := time.Since(reqStart).Seconds()
			var bps float64
			if elapsed > 0 {
				bps = float64(chunkBytes) / elapsed
			}
			if r.telemetry != nil {
				r.telemetry.RecordNetworkTiming(dnsDur, connDur, tlsDur, ttfbDur, bps)
			}
			r.adaptChunkSize(bps, false)

			if chunkBytes == 0 {
				r.finishPrefetch(nil)
				return
			}

			r.mu.Lock()
			r.offset += chunkBytes
			r.mu.Unlock()
			chunkSucceeded = true
			break
		}

		if !chunkSucceeded {
			r.finishPrefetch(lastErr)
			return
		}
	}
}

func (r *HTTPSourceReader) adaptChunkSize(throughputBps float64, hadError bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if hadError {
		r.chunkSize = minChunkSize
		return
	}
	if throughputBps >= 2*1024*1024 && r.chunkSize < maxChunkSize {
		r.chunkSize *= 2
		if r.chunkSize > maxChunkSize {
			r.chunkSize = maxChunkSize
		}
	} else if throughputBps > 0 && throughputBps < 256*1024 && r.chunkSize > minChunkSize {
		r.chunkSize /= 2
		if r.chunkSize < minChunkSize {
			r.chunkSize = minChunkSize
		}
	}
}

func (r *HTTPSourceReader) streamFromOpener(off int64, scratch []byte) bool {
	body, err := r.streamOpener(r.ctx)
	if err != nil {
		r.finishPrefetch(err)
		return true
	}
	defer body.Close()

	if off > 0 {
		if err := discardNWithIdleTimeout(body, off, scratch, 30*time.Second); err != nil {
			r.finishPrefetch(err)
			return true
		}
	}
	for {
		n, readErr := readWithIdleTimeout(body, scratch, 30*time.Second)
		if n > 0 {
			if !r.writeRing(scratch[:n]) {
				r.finishPrefetch(r.ctx.Err())
				return true
			}
		}
		if readErr == io.EOF {
			r.finishPrefetch(nil)
			return true
		}
		if readErr != nil {
			r.finishPrefetch(readErr)
			return true
		}
	}
}

func readWithIdleTimeout(body io.ReadCloser, p []byte, idle time.Duration) (int, error) {
	timer := time.AfterFunc(idle, func() {
		_ = body.Close()
	})
	n, err := body.Read(p)
	timer.Stop()
	return n, err
}

func discardNWithIdleTimeout(body io.ReadCloser, total int64, scratch []byte, idle time.Duration) error {
	rem := total
	for rem > 0 {
		toRead := len(scratch)
		if int64(toRead) > rem {
			toRead = int(rem)
		}
		n, err := readWithIdleTimeout(body, scratch[:toRead], idle)
		if n > 0 {
			rem -= int64(n)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *HTTPSourceReader) Close() error {
	if r.cachedReader != nil {
		return nil
	}
	r.mu.Lock()
	r.closed = true
	r.cond.Broadcast()
	r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	if r.prefetchDoneCh != nil {
		<-r.prefetchDoneCh
	}
	r.mu.Lock()
	if r.ring != nil {
		encodedRingPool.Put(r.ring)
		r.ring = nil
	}
	r.mu.Unlock()
	return nil
}
