package recommendations

import (
	"math"
	"sort"
	"strings"
	"time"
)

// FilterCandidates removes the current track, existing queue tracks,
// explicitly disliked/hidden tracks, and invalid items.
func FilterCandidates(candidates []TrackCandidate, recCtx Context) []TrackCandidate {
	excluded := make(map[string]bool, len(recCtx.Queue)+2)
	if recCtx.CurrentTrack != nil && recCtx.CurrentTrack.ID != "" {
		excluded[recCtx.CurrentTrack.ID] = true
	}
	for _, qt := range recCtx.Queue {
		if qt.ID != "" {
			excluded[qt.ID] = true
		}
	}

	out := make([]TrackCandidate, 0, len(candidates))
	for _, c := range candidates {
		id := c.Track.ID
		if id == "" || strings.TrimSpace(c.Track.Title) == "" {
			continue
		}
		if excluded[id] || recCtx.DislikedTrackIDs[id] || recCtx.HiddenTrackIDs[id] {
			continue
		}
		if ta, ok := recCtx.TrackAffinities[id]; ok && (ta.Disliked || ta.Hidden) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// RankCandidates scores each candidate using normalized signals and configurable weights.
func RankCandidates(candidates []TrackCandidate, recCtx Context, cfg Config) []ScoredRecommendation {
	now := recCtx.Now
	if now.IsZero() {
		now = time.Now()
	}
	w := cfg.Weights
	out := make([]ScoredRecommendation, 0, len(candidates))

	for _, c := range candidates {
		bd := ScoreBreakdown{}
		t := c.Track

		// 1. Track similarity / discovery provenance signal (0..1)
		switch c.Source {
		case SourceRelatedTrack:
			bd.TrackSimilarity = 0.90
		case SourceSameArtist:
			bd.TrackSimilarity = 0.72
		case SourceRelatedArtist:
			bd.TrackSimilarity = 0.68
		case SourceLikedSimilar:
			bd.TrackSimilarity = 0.62
		case SourceGenreSearch, SourceMoodSearch:
			bd.TrackSimilarity = 0.55
		case SourceLibrary:
			bd.TrackSimilarity = 0.45
		case SourceExploreCharts:
			bd.TrackSimilarity = 0.35
		}

		// Tempo similarity bonus when both tracks have valid BPM.
		if recCtx.CurrentTrack != nil && recCtx.CurrentTrack.BPM > 0 && t.BPM > 0 {
			diff := math.Abs(float64(recCtx.CurrentTrack.BPM - t.BPM))
			bpmSim := math.Max(0, 1.0-diff/40.0)
			bd.TrackSimilarity = math.Min(1.0, bd.TrackSimilarity*0.75+bpmSim*0.25)
		}

		// 2. Artist affinity (time-decayed, normalized 0..1)
		artistKey := NormalizeArtistKey(t.ArtistID, t.ArtistName)
		if aa, ok := recCtx.ArtistAffinities[artistKey]; ok {
			decayed := DecayScore(aa.Score, aa.UpdatedAt, now, cfg.AffinityHalfLifeDays)
			if decayed > 0 {
				bd.ArtistAffinity = clamp01(decayed / 4.0)
			} else if decayed < 0 {
				bd.SkipPenalty += clamp01(-decayed / 3.0) * 0.5
			}
		}

		// 3. Genre affinity & compatibility (safe when metadata missing -> 0)
		if g := strings.ToLower(strings.TrimSpace(c.Genre)); g != "" {
			if ga, ok := recCtx.GenreAffinities[g]; ok {
				decayed := DecayScore(ga.Score, ga.UpdatedAt, now, cfg.AffinityHalfLifeDays)
				if decayed > 0 {
					bd.GenreAffinity = clamp01(decayed / 3.0)
				}
			}
			if recCtx.CurrentGenre != "" && strings.EqualFold(g, recCtx.CurrentGenre) {
				bd.GenreAffinity = math.Min(1.0, bd.GenreAffinity+0.35)
			}
		}

		// 4. Mood & Energy compatibility (only when present)
		if c.Mood != "" && recCtx.CurrentMood != "" && strings.EqualFold(c.Mood, recCtx.CurrentMood) {
			bd.MoodCompatibility = 1.0
		}
		if c.HasEnergy && recCtx.HasCurrentEnergy {
			bd.EnergyCompatibility = math.Max(0, 1.0-math.Abs(c.Energy-recCtx.CurrentEnergy))
		}

		// 5. Explicit user preference (liked track)
		if t.IsLiked || recCtx.LikedTrackIDs[t.ID] {
			bd.UserPreference = 1.0
		}

		// 6. Historical engagement & skips on this track
		if ta, ok := recCtx.TrackAffinities[t.ID]; ok {
			decayed := DecayScore(ta.Score, ta.UpdatedAt, now, cfg.AffinityHalfLifeDays)
			if decayed > 0 {
				bd.HistoricalEngagement = clamp01(decayed / 4.0)
			}
			if ta.SkipCount > 0 {
				bd.SkipPenalty = math.Min(1.0, bd.SkipPenalty+float64(ta.SkipCount)*0.28)
			}
			if ta.Disliked || ta.Hidden {
				bd.DislikePenalty = 1.0
			}
		}

		// 7. Discovery bonus for unfamiliar artists that still match context
		if aa, ok := recCtx.ArtistAffinities[artistKey]; !ok || aa.PlayCount == 0 {
			if c.Source == SourceRelatedTrack || c.Source == SourceRelatedArtist {
				bd.DiscoveryBonus = 1.0
			} else if c.Source == SourceExploreCharts {
				bd.DiscoveryBonus = 0.5
			}
		}

		// 8. Repetition penalty (recently played or recently recommended)
		if playedAt, ok := recCtx.RecentTrackIDs[t.ID]; ok {
			ageHours := now.Sub(time.Unix(playedAt, 0)).Hours()
			if ageHours < 2 {
				bd.RepetitionPenalty = 1.0
			} else if ageHours < 24 {
				bd.RepetitionPenalty = 0.65
			} else {
				bd.RepetitionPenalty = 0.25
			}
		}
		if recAt, ok := recCtx.PreviouslyRecIDs[t.ID]; ok {
			ageHours := now.Sub(time.Unix(recAt, 0)).Hours()
			if ageHours < 6 {
				bd.RepetitionPenalty = math.Max(bd.RepetitionPenalty, 0.85)
			}
		}

		bd.TotalScore =
			bd.TrackSimilarity*w.TrackSimilarity +
				bd.ArtistAffinity*w.ArtistAffinity +
				bd.GenreAffinity*w.GenreAffinity +
				bd.MoodCompatibility*w.MoodCompatibility +
				bd.EnergyCompatibility*w.EnergyCompatibility +
				bd.UserPreference*w.UserPreference +
				bd.HistoricalEngagement*w.HistoricalEngagement +
				bd.DiscoveryBonus*w.DiscoveryBonus -
				bd.RepetitionPenalty*w.RepetitionPenalty -
				bd.SkipPenalty*w.SkipPenalty -
				bd.DislikePenalty*w.DislikePenalty

		reason := explainRecommendation(c, bd)
		out = append(out, ScoredRecommendation{
			Track:  t,
			Source: c.Source,
			Reason: reason,
			Score:  bd,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Score.TotalScore > out[j].Score.TotalScore
	})
	return out
}

func explainRecommendation(c TrackCandidate, bd ScoreBreakdown) string {
	if c.ReasonHint != "" {
		return c.ReasonHint
	}
	if bd.UserPreference >= 0.9 {
		return "From your favorites"
	}
	if bd.ArtistAffinity >= 0.4 {
		return "Artist you enjoy"
	}
	if bd.DiscoveryBonus >= 0.8 {
		return "New discovery"
	}
	return "Recommended for your queue"
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
