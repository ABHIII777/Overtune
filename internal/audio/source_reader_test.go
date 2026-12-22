package audio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestHTTPSourceReaderChunkedRangeAndRefresh(t *testing.T) {
	payload := bytes.Repeat([]byte("overtune-audio-"), 30000) // ~450 KB
	var expired atomic.Bool
	expired.Store(true)
	var transientCount atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/expired" && expired.Load() {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if transientCount.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		var start, end int
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-%d", &start, &end); err != nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(payload)
			return
		}
		if start >= len(payload) {
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}
		if end >= len(payload) {
			end = len(payload) - 1
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(payload)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(payload[start : end+1])
	}))
	defer srv.Close()

	var refreshed bool
	reader := NewHTTPSourceReader(
		context.Background(),
		srv.URL+"/expired",
		nil,
		func(_ context.Context) (string, map[string]string, error) {
			refreshed = true
			expired.Store(false)
			return srv.URL + "/fresh", nil, nil
		},
	)
	defer reader.Close()

	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll failed: %v", err)
	}
	if !refreshed {
		t.Fatal("expected expired 403 URL to trigger SourceRefresher")
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("payload mismatch: got %d bytes, want %d bytes", len(got), len(payload))
	}
}
