package recommendations

import (
	"math"
	"strings"
)

// SelectDiverseMMR applies Maximum Marginal Relevance (MMR) with artist repetition caps
// so the resulting batch stays musically relevant without repeating the same artist back-to-back.
func SelectDiverseMMR(ranked []ScoredRecommendation, recCtx Context, cfg Config) []ScoredRecommendation {
	limit := cfg.BatchSize
	if limit <= 0 {
		limit = 5
	}
	if len(ranked) <= 1 {
		if len(ranked) > limit {
			return ranked[:limit]
		}
		return ranked
	}

	lambda := cfg.MMRLambda
	if lambda <= 0 || lambda > 1 {
		lambda = 0.72
	}
	maxConsec := cfg.MaxConsecutiveSameArtist
	if maxConsec <= 0 {
		maxConsec = 1
	}
	maxPerArtist := cfg.MaxPerArtistInBatch
	if maxPerArtist <= 0 {
		maxPerArtist = 2
	}

	// Normalize relevance scores to [0,1] for MMR trade-off.
	minScore, maxScore := ranked[len(ranked)-1].Score.TotalScore, ranked[0].Score.TotalScore
	scoreSpan := maxScore - minScore
	if scoreSpan < 1e-6 {
		scoreSpan = 1.0
	}

	selected := make([]ScoredRecommendation, 0, minInt(limit, len(ranked)))
	used := make([]bool, len(ranked))
	artistBatchCount := make(map[string]int)

	seedArtistKey := ""
	if recCtx.CurrentTrack != nil {
		seedArtistKey = NormalizeArtistKey(recCtx.CurrentTrack.ArtistID, recCtx.CurrentTrack.ArtistName)
	}

	for len(selected) < limit {
		bestIdx := -1
		bestMMR := -math.MaxFloat64

		for i, cand := range ranked {
			if used[i] {
				continue
			}
			aKey := NormalizeArtistKey(cand.Track.ArtistID, cand.Track.ArtistName)
			if aKey != "name:" && artistBatchCount[aKey] >= maxPerArtist {
				continue
			}
			if violatesConsecutive(selected, seedArtistKey, aKey, maxConsec) {
				continue
			}

			rel := (cand.Score.TotalScore - minScore) / scoreSpan
			maxSim := 0.0
			for _, s := range selected {
				sim := itemSimilarity(cand, s)
				if sim > maxSim {
					maxSim = sim
				}
			}
			mmr := lambda*rel - (1.0-lambda)*maxSim
			if mmr > bestMMR {
				bestMMR = mmr
				bestIdx = i
			}
		}

		// If strict artist caps prevented picking any item, relax caps to fill remaining slots.
		if bestIdx == -1 {
			for i := range ranked {
				if !used[i] {
					bestIdx = i
					break
				}
			}
		}
		if bestIdx == -1 {
			break
		}

		chosen := ranked[bestIdx]
		used[bestIdx] = true
		selected = append(selected, chosen)
		aKey := NormalizeArtistKey(chosen.Track.ArtistID, chosen.Track.ArtistName)
		if aKey != "name:" {
			artistBatchCount[aKey]++
		}
	}

	return selected
}

func violatesConsecutive(selected []ScoredRecommendation, seedArtistKey, candArtistKey string, maxConsec int) bool {
	if candArtistKey == "name:" {
		return false
	}
	if len(selected) == 0 {
		// Prefer not starting Smart Queue with the exact same artist if other candidates exist.
		return maxConsec == 1 && seedArtistKey != "" && candArtistKey == seedArtistKey
	}
	consec := 0
	for i := len(selected) - 1; i >= 0; i-- {
		k := NormalizeArtistKey(selected[i].Track.ArtistID, selected[i].Track.ArtistName)
		if k == candArtistKey {
			consec++
		} else {
			break
		}
	}
	return consec >= maxConsec
}

func itemSimilarity(a, b ScoredRecommendation) float64 {
	sim := 0.0
	if NormalizeArtistKey(a.Track.ArtistID, a.Track.ArtistName) == NormalizeArtistKey(b.Track.ArtistID, b.Track.ArtistName) {
		sim += 0.65
	}
	if a.Track.AlbumID != "" && a.Track.AlbumID == b.Track.AlbumID {
		sim += 0.25
	}
	if a.Source == b.Source {
		sim += 0.15
	}
	if strings.EqualFold(strings.TrimSpace(a.Track.Title), strings.TrimSpace(b.Track.Title)) {
		sim += 0.5
	}
	if sim > 1.0 {
		return 1.0
	}
	return sim
}
