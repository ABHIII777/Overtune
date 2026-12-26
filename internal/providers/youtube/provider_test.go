package youtube

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func startFakeAdapter(t *testing.T, handler func(req rpcRequest) rpcResponse) (*AdapterClient, func()) {
	t.Helper()

	reqReader, reqWriter := io.Pipe()
	respReader, respWriter := io.Pipe()

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer respWriter.Close()
		scanner := bufio.NewScanner(reqReader)
		for scanner.Scan() {
			var req rpcRequest
			if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
				continue
			}
			if req.Method == "cancel" {
				continue
			}
			resp := handler(req)
			b, _ := json.Marshal(resp)
			_, _ = respWriter.Write(append(b, '\n'))
		}
	}()

	client := NewClientWithStreams(reqWriter, respReader)
	cleanup := func() {
		_ = client.Close()
		<-done
	}
	return client, cleanup
}

func TestAdapterClientHealthAndSearch(t *testing.T) {
	client, cleanup := startFakeAdapter(t, func(req rpcRequest) rpcResponse {
		switch req.Method {
		case "health":
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  json.RawMessage(`{"status":"ok","adapter":"overtune-streaming-adapter","version":"0.1.0","capabilities":["search","resolveTrack"]}`),
			}
		case "search":
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  json.RawMessage(`{"tracks":[{"id":"v1","title":"Blurred","artistName":"Kiasmos","sourceType":"youtube"}],"albums":[],"artists":[],"playlists":[]}`),
			}
		default:
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32601, Message: "not found", Category: "method_not_found"},
			}
		}
	})
	defer cleanup()

	health, err := client.Health(context.Background())
	if err != nil {
		t.Fatalf("Health failed: %v", err)
	}
	if health.Status != "ok" {
		t.Fatalf("expected ok status, got %s", health.Status)
	}

	provider := NewProvider(client)
	res, err := provider.Search(context.Background(), "kiasmos")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(res.Tracks) != 1 || res.Tracks[0].ID != "v1" {
		t.Fatalf("unexpected search tracks: %+v", res.Tracks)
	}
}

func TestProviderRetryPolicyAndNonRetryableErrors(t *testing.T) {
	var attempts atomic.Int32
	client, cleanup := startFakeAdapter(t, func(req rpcRequest) rpcResponse {
		n := attempts.Add(1)
		if req.Method == "resolveTrack" {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &RPCError{
					Code:      -32010,
					Message:   "DRM protected",
					Category:  "drm_protected",
					Retryable: false,
				},
			}
		}
		if n == 1 {
			return rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &RPCError{
					Code:      -32001,
					Message:   "temporary network glitch",
					Category:  "network",
					Retryable: true,
				},
			}
		}
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  json.RawMessage(`{"quickPicks":[],"featuredAlbums":[],"moodPlaylists":[],"recentlyPlayed":[]}`),
		}
	})
	defer cleanup()

	provider := NewProvider(client)

	// Retryable error succeeds on 2nd attempt.
	if _, err := provider.GetHome(context.Background()); err != nil {
		t.Fatalf("expected GetHome retry to succeed, got %v", err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 attempts for retryable error, got %d", attempts.Load())
	}

	// Non-retryable error fails immediately without retrying.
	before := attempts.Load()
	_, err := provider.ResolveTrack(context.Background(), "drm-track")
	var rpcErr *RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Category != "drm_protected" {
		t.Fatalf("expected drm_protected RPCError, got %v", err)
	}
	if attempts.Load() != before+1 {
		t.Fatalf("non-retryable error should not be retried")
	}
}

func TestAdapterClientCancellation(t *testing.T) {
	client, cleanup := startFakeAdapter(t, func(req rpcRequest) rpcResponse {
		time.Sleep(250 * time.Millisecond)
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: json.RawMessage(`{}`)}
	})
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	err := client.Call(ctx, "search", map[string]any{"query": "slow"}, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestProcessClientHealthIntegration(t *testing.T) {
	jarPath := filepath.Join("..", "..", "..", "streaming-adapter", "build", "libs", "overtune-streaming-adapter-0.1.0.jar")
	if _, err := os.Stat(jarPath); err != nil {
		t.Skipf("streaming-adapter JAR not built at %s: %v", jarPath, err)
	}
	javaBin := "/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home/bin/java"
	if _, err := os.Stat(javaBin); err != nil {
		javaBin = "java"
	}

	client, err := NewProcessClient(javaBin, jarPath)
	if err != nil {
		t.Fatalf("NewProcessClient failed: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	health, err := client.Health(ctx)
	if err != nil {
		t.Fatalf("Health failed: %v", err)
	}
	if health.Status != "ok" || health.Adapter != "overtune-streaming-adapter" {
		t.Fatalf("unexpected health response: %+v", health)
	}
}

func TestLiveYouTubeMusicSearchAndResolve(t *testing.T) {
	if os.Getenv("OVERTUNE_LIVE_TEST") != "1" {
		t.Skip("set OVERTUNE_LIVE_TEST=1 to run live YouTube Music integration test")
	}
	jarPath := filepath.Join("..", "..", "..", "streaming-adapter", "build", "libs", "overtune-streaming-adapter-0.1.0.jar")
	javaBin := "/Library/Java/JavaVirtualMachines/temurin-21.jdk/Contents/Home/bin/java"
	if _, err := os.Stat(javaBin); err != nil {
		javaBin = "java"
	}

	client, err := NewProcessClient(javaBin, jarPath)
	if err != nil {
		t.Fatalf("NewProcessClient failed: %v", err)
	}
	defer client.Close()

	provider := NewProvider(client)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	res, err := provider.Search(ctx, "Kiasmos Blurred")
	if err != nil {
		t.Fatalf("live Search failed: %v", err)
	}
	if len(res.Tracks) == 0 {
		t.Fatal("expected live search tracks from YouTube Music")
	}
	first := res.Tracks[0]
	t.Logf("Resolved search track: id=%s title=%q artist=%q dur=%dms", first.ID, first.Title, first.ArtistName, first.DurationMs)

	media, err := provider.ResolveTrack(ctx, first.ID)
	if err != nil {
		t.Fatalf("live ResolveTrack failed: %v", err)
	}
	if media.URL == "" || media.MimeType == "" {
		t.Fatalf("expected non-empty media URL and MIME type, got %+v", media)
	}
	t.Logf("Resolved media stream: mime=%s bitrate=%d sampleRate=%d", media.MimeType, media.BitrateBps, media.SampleRateHz)
}

func TestLiveDirectInnerTubeProvider(t *testing.T) {
	if os.Getenv("OVERTUNE_LIVE_TEST") != "1" {
		t.Skip("set OVERTUNE_LIVE_TEST=1 to run live YouTube Music InnerTube tests")
	}

	p := NewDirectProvider()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	home, err := p.GetHome(ctx)
	if err != nil {
		t.Fatalf("GetHome failed: %v", err)
	}
	if len(home.QuickPicks) == 0 && len(home.FeaturedAlbums) == 0 && len(home.MoodPlaylists) == 0 {
		t.Fatalf("expected non-empty home feed, got %+v", home)
	}
	t.Logf("GetHome: quickPicks=%d featuredAlbums=%d moodPlaylists=%d", len(home.QuickPicks), len(home.FeaturedAlbums), len(home.MoodPlaylists))

	res, err := p.Search(ctx, "The Weeknd Blinding Lights")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(res.Tracks) == 0 {
		t.Fatalf("expected at least 1 track from Search, got %+v", res)
	}
	first := res.Tracks[0]
	t.Logf("Search top track: id=%s title=%q artist=%q dur=%dms", first.ID, first.Title, first.ArtistName, first.DurationMs)

	media, err := p.ResolveTrack(ctx, first.ID)
	if err != nil {
		t.Fatalf("ResolveTrack failed: %v", err)
	}
	if media.URL == "" || media.MimeType == "" {
		t.Fatalf("expected non-empty media URL and MIME type, got %+v", media)
	}
	t.Logf("ResolveTrack: mime=%s bitrate=%d sampleRate=%d urlLen=%d", media.MimeType, media.BitrateBps, media.SampleRateHz, len(media.URL))

	lyrics, err := p.GetLyrics(ctx, first.ID)
	if err != nil {
		t.Logf("GetLyrics returned error (non-fatal if track has no lyrics): %v", err)
	} else {
		t.Logf("GetLyrics: available=%v syncedLen=%d plainLen=%d source=%s", lyrics.Available, len(lyrics.SyncedLRC), len(lyrics.PlainLyrics), lyrics.Source)
	}
}
