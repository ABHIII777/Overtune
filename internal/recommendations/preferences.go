package recommendations

import (
	"context"
	"math"
	"time"

	"overtune/internal/catalog"
)

// FeedbackProcessor translates implicit playback events and explicit user actions
// into decayed track, artist, and genre affinity updates.
type FeedbackProcessor struct {
	repo         *Repository
	halfLifeDays float64
}

// NewFeedbackProcessor creates a FeedbackProcessor backed by Repository.
func NewFeedbackProcessor(repo *Repository, halfLifeDays float64) *FeedbackProcessor {
	if halfLifeDays <= 0 {
		halfLifeDays = 14.0
	}
	return &FeedbackProcessor{
		repo:         repo,
		halfLifeDays: halfLifeDays,
	}
}

// RecordFeedback classifies the behavioral signal and persists the affinity update.
func (f *FeedbackProcessor) RecordFeedback(
	ctx context.Context,
	track catalog.Track,
	eventType FeedbackType,
	positionMs int64,
	durationMs int64,
	sessionID string,
) error {
	if f == nil || f.repo == nil || track.ID == "" {
		return nil
	}
	if durationMs <= 0 {
		durationMs = track.DurationMs
	}

	var trackDelta, artistDelta, genreDelta float64
	var isPlay, isSkip, isDislike, isHide bool

	switch eventType {
	case FeedbackPlay:
		trackDelta, artistDelta, genreDelta = 0.20, 0.12, 0.08
		isPlay = true
	case FeedbackReplay:
		trackDelta, artistDelta, genreDelta = 0.55, 0.30, 0.18
		isPlay = true
	case FeedbackComplete:
		trackDelta, artistDelta, genreDelta = 0.45, 0.25, 0.15
		isPlay = true
	case FeedbackLike:
		trackDelta, artistDelta, genreDelta = 0.85, 0.40, 0.20
		_ = f.repo.ClearDislike(ctx, track.ID)
	case FeedbackMoreLikeThis:
		trackDelta, artistDelta, genreDelta = 0.90, 0.45, 0.25
		_ = f.repo.ClearDislike(ctx, track.ID)
	case FeedbackAddPlaylist:
		trackDelta, artistDelta, genreDelta = 0.55, 0.25, 0.15
	case FeedbackDislike, FeedbackNotInterested:
		trackDelta, artistDelta, genreDelta = -1.80, -0.35, -0.10
		isDislike = true
	case FeedbackHide:
		trackDelta, artistDelta, genreDelta = -1.20, -0.20, -0.05
		isHide = true
	case FeedbackSkip:
		// Differentiate early accidental/rejected skips from near-end skips.
		ratio := 0.0
		if durationMs > 0 {
			ratio = float64(positionMs) / float64(durationMs)
		}
		switch {
		case positionMs < 15000 || (durationMs > 0 && ratio < 0.20):
			// Strong negative signal: skipped right after starting.
			trackDelta, artistDelta, genreDelta = -0.50, -0.18, -0.05
			isSkip = true
		case durationMs > 0 && ratio >= 0.78:
			// Listened to most of the track: treat as mild positive completion, not a skip penalty.
			trackDelta, artistDelta, genreDelta = 0.20, 0.10, 0.05
			isPlay = true
		default:
			// Mid-track skip: mild negative signal.
			trackDelta, artistDelta, genreDelta = -0.20, -0.06, 0.0
			isSkip = true
		}
	}

	return f.repo.RecordEventAndUpdateAffinity(
		ctx,
		ListeningEvent{
			TrackID:    track.ID,
			ArtistID:   track.ArtistID,
			ArtistName: track.ArtistName,
			EventType:  eventType,
			PositionMs: positionMs,
			DurationMs: durationMs,
			SessionID:  sessionID,
			CreatedAt:  time.Now().Unix(),
		},
		trackDelta,
		artistDelta,
		genreDelta,
		isPlay,
		isSkip,
		isDislike,
		isHide,
	)
}

// DecayScore applies exponential time decay to a raw affinity score.
func DecayScore(rawScore float64, updatedAtEpochSec int64, now time.Time, halfLifeDays float64) float64 {
	if rawScore == 0 || updatedAtEpochSec <= 0 || halfLifeDays <= 0 {
		return rawScore
	}
	ageDays := now.Sub(time.Unix(updatedAtEpochSec, 0)).Hours() / 24.0
	if ageDays <= 0 {
		return rawScore
	}
	decay := math.Exp(-math.Ln2 * ageDays / halfLifeDays)
	return rawScore * decay
}
