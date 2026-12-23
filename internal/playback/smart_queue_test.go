package playback

import (
	"context"
	"sync/atomic"
	"testing"

	"overtune/internal/catalog"
)

func TestSmartQueueTriggersOnEmptyUpcomingAndRespectsDisableAndGen(t *testing.T) {
	ctrl := NewController(nil)
	defer ctrl.Close()

	var fillCalls atomic.Int32
	ctrl.SetAutoplayHooks(nil, func(_ context.Context, current catalog.Track, _ []catalog.Track, _ int, _ int64, _ uint64) ([]catalog.Track, []QueueItemMeta) {
		fillCalls.Add(1)
		return []catalog.Track{
			{ID: "rec-1", Title: "Recommended 1", ArtistName: "Rec Artist", DurationMs: 200000},
		}, []QueueItemMeta{{Source: "smart_queue", Reason: "Similar to " + current.Title}}
	})

	seed := catalog.Track{ID: "seed-1", Title: "Seed Track", ArtistName: "Seed Artist", DurationMs: 180000}
	ctrl.PlayTrack(seed, []catalog.Track{seed})

	// 1. Empty upcoming queue triggers Smart Queue on Next() and advances seamlessly
	st := ctrl.Next()
	if fillCalls.Load() != 1 {
		t.Fatalf("expected 1 Smart Queue fill call, got %d", fillCalls.Load())
	}
	if st.CurrentTrack == nil || st.CurrentTrack.ID != "rec-1" {
		t.Fatalf("expected Smart Queue track rec-1 to start, got %+v", st.CurrentTrack)
	}
	if len(st.QueueMeta) < 2 || st.QueueMeta[1].Source != "smart_queue" {
		t.Fatalf("expected smart_queue provenance metadata, got %+v", st.QueueMeta)
	}

	// 2. Non-empty upcoming queue does NOT trigger unnecessary generation
	manual := catalog.Track{ID: "man-1", Title: "Manual Track", ArtistName: "Manual Artist", DurationMs: 180000}
	ctrl.AddToQueue(manual)
	st = ctrl.Next()
	if fillCalls.Load() != 1 {
		t.Fatalf("expected no Smart Queue call when manual track is queued, got %d", fillCalls.Load())
	}
	if st.CurrentTrack == nil || st.CurrentTrack.ID != "man-1" {
		t.Fatalf("expected manual track man-1, got %+v", st.CurrentTrack)
	}

	// 3. Stale generation cannot overwrite a newer queue
	staleGen := ctrl.queueGen.Load() - 1
	if _, ok := ctrl.AppendSmartQueue([]catalog.Track{{ID: "stale-1", Title: "Stale"}}, nil, staleGen); ok {
		t.Fatalf("expected stale Smart Queue append to be rejected")
	}

	// 4. Disabled Smart Queue stops at end of queue without calling fill
	ctrl.SetAutoplayEnabled(false)
	st = ctrl.Next()
	if fillCalls.Load() != 1 {
		t.Fatalf("expected disabled Smart Queue not to trigger fill, got %d", fillCalls.Load())
	}
	if st.Status != StatusStopped {
		t.Fatalf("expected playback stopped at end of queue when Smart Queue disabled, got %s", st.Status)
	}
}
