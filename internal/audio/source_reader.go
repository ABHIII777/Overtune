package audio

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const defaultChunkSize = 256 * 1024 // 256 KB

// SourceRefresher resolves a fresh stream URL and headers when an upstream URL expires (401/403).
type SourceRefresher func(ctx context.Context) (url string, headers map[string]string, err error)

// HTTPSourceReader streams remote audio in bounded HTTP Range chunks with automatic
// transient retry and expired-URL refresh, without loading whole tracks into memory.
type HTTPSourceReader struct {
	ctx       context.Context
	client    *http.Client
	url       string
	headers   map[string]string
	refresher SourceRefresher
	chunkSize int64

	mu        sync.Mutex
	offset    int64
	totalSize int64 // -1 if unknown
	curChunk  []byte
	curPos    int
	eof       bool
	refreshed bool
	stream    io.ReadCloser // fallback if server ignores Range and returns 200 OK
}

// NewHTTPSourceReader creates a bounded chunked HTTP reader for a validated HTTP(S) URL.
func NewHTTPSourceReader(
	ctx context.Context,
	url string,
	headers map[string]string,
	refresher SourceRefresher,
) *HTTPSourceReader {
	return &HTTPSourceReader{
		ctx:       ctx,
		client:    &http.Client{Timeout: 15 * time.Second},
		url:       url,
		headers:   headers,
		refresher: refresher,
		chunkSize: defaultChunkSize,
		totalSize: -1,
	}
}

func (r *HTTPSourceReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.eof {
		return 0, io.EOF
	}
	if r.stream != nil {
		return r.stream.Read(p)
	}

	if r.curPos >= len(r.curChunk) {
		if err := r.fetchNextChunkLocked(); err != nil {
			return 0, err
		}
		if r.eof {
			return 0, io.EOF
		}
	}

	n := copy(p, r.curChunk[r.curPos:])
	r.curPos += n
	return n, nil
}

func (r *HTTPSourceReader) fetchNextChunkLocked() error {
	if r.totalSize >= 0 && r.offset >= r.totalSize {
		r.eof = true
		return io.EOF
	}

	end := r.offset + r.chunkSize - 1
	if r.totalSize >= 0 && end >= r.totalSize {
		end = r.totalSize - 1
	}

	const maxAttempts = 3
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if r.ctx.Err() != nil {
			return r.ctx.Err()
		}

		req, err := http.NewRequestWithContext(r.ctx, http.MethodGet, r.url, nil)
		if err != nil {
			return err
		}
		for k, v := range r.headers {
			req.Header.Set(k, v)
		}
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", r.offset, end))

		resp, err := r.client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 150 * time.Millisecond)
			continue
		}

		if (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) &&
			r.refresher != nil && !r.refreshed {
			resp.Body.Close()
			newURL, newHeaders, rErr := r.refresher(r.ctx)
			if rErr != nil {
				return rErr
			}
			r.url = newURL
			r.headers = newHeaders
			r.refreshed = true
			continue
		}

		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
			resp.Body.Close()
			r.eof = true
			return io.EOF
		}

		if resp.StatusCode == http.StatusOK {
			// Server does not support Range requests; stream sequentially.
			r.stream = resp.Body
			return nil
		}

		if resp.StatusCode != http.StatusPartialContent {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d from media source", resp.StatusCode)
			if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
				time.Sleep(time.Duration(attempt+1) * 150 * time.Millisecond)
				continue
			}
			return lastErr
		}

		if cr := resp.Header.Get("Content-Range"); cr != "" {
			var s, e, total int64
			if n, _ := fmt.Sscanf(cr, "bytes %d-%d/%d", &s, &e, &total); n == 3 && total > 0 {
				r.totalSize = total
			}
		}

		data, readErr := io.ReadAll(io.LimitReader(resp.Body, r.chunkSize+1024))
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			time.Sleep(time.Duration(attempt+1) * 150 * time.Millisecond)
			continue
		}
		if len(data) == 0 {
			r.eof = true
			return io.EOF
		}

		r.curChunk = data
		r.curPos = 0
		r.offset += int64(len(data))
		return nil
	}
	return lastErr
}

func (r *HTTPSourceReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.eof = true
	r.curChunk = nil
	if r.stream != nil {
		err := r.stream.Close()
		r.stream = nil
		return err
	}
	return nil
}
