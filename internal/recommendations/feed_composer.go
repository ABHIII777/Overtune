package recommendations

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"overtune/internal/catalog"
)

const (
	homeFeedCacheTTL        = 20 * time.Minute
	providerRefreshCooldown = 2 * time.Minute
)

// FeedComposer builds, scores, diversifies, and caches personalized Home feed sections.
type FeedComposer struct {
	repo         *Repository
	provider     DiscoveryProvider
	halfLifeDays float64

	refreshMu         sync.Mutex
	refreshing        bool
	lastProviderFetch time.Time
}

// NewFeedComposer creates a FeedComposer backed by SQLite Repository and an optional DiscoveryProvider.
func NewFeedComposer(repo *Repository, provider DiscoveryProvider) *FeedComposer {
	return &FeedComposer{
		repo:         repo,
		provider:     provider,
		halfLifeDays: defaultTasteHalfLifeDays,
	}
}

// GetHomeFeed implements stale-while-revalidate feed retrieval:
// valid cached sections are returned immediately without waiting for network calls,
// while stale caches trigger a coalesced background refresh.
func (fc *FeedComposer) GetHomeFeed(ctx context.Context, forceRefresh bool) (PersonalizedHomeFeed, error) {
	now := time.Now()
	if !forceRefresh && fc.repo != nil {
		profVer := fc.repo.GetProfileVersion(ctx)
		if cached, ok, err := fc.repo.LoadCachedHomeFeed(ctx, profVer, now); err == nil && ok {
			if cached.Stale {
				fc.triggerBackgroundRefresh()
			}
			return cached, nil
		}
	}

	feed, err := fc.ComposeFeed(ctx, fc.canHitProvider(forceRefresh))
	if err != nil {
		return PersonalizedHomeFeed{}, err
	}
	if fc.repo != nil && len(feed.Sections) > 0 {
		_ = fc.repo.SaveCachedHomeFeed(ctx, feed)
	}
	return feed, nil
}

func (fc *FeedComposer) canHitProvider(force bool) bool {
	if fc.provider == nil {
		return false
	}
	fc.refreshMu.Lock()
	defer fc.refreshMu.Unlock()
	if force || fc.lastProviderFetch.IsZero() || time.Since(fc.lastProviderFetch) >= providerRefreshCooldown {
		fc.lastProviderFetch = time.Now()
		return true
	}
	return false
}

func (fc *FeedComposer) triggerBackgroundRefresh() {
	fc.refreshMu.Lock()
	if fc.refreshing {
		fc.refreshMu.Unlock()
		return
	}
	fc.refreshing = true
	fc.refreshMu.Unlock()

	go func() {
		defer func() {
			fc.refreshMu.Lock()
			fc.refreshing = false
			fc.refreshMu.Unlock()
		}()
		bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		feed, err := fc.ComposeFeed(bgCtx, fc.canHitProvider(true))
		if err == nil && fc.repo != nil && len(feed.Sections) > 0 {
			_ = fc.repo.SaveCachedHomeFeed(bgCtx, feed)
		}
	}()
}

// ComposeFeed executes local candidate retrieval, optional bounded provider enrichment,
// deterministic weighted scoring, diversity balancing, and dynamic section assembly.
func (fc *FeedComposer) ComposeFeed(ctx context.Context, allowProvider bool) (PersonalizedHomeFeed, error) {
	now := time.Now()
	profile, err := ComputeTasteProfile(ctx, fc.repo, now)
	if err != nil {
		return PersonalizedHomeFeed{}, err
	}

	var (
		tAff       map[string]TrackAffinity
		aAff       map[string]ArtistAffinity
		gAff       map[string]GenreAffinity
		lAff       map[string]LanguageAffinity
		alAff      map[string]AlbumAffinity
		recentIDs  map[string]int64
		likedIDs   map[string]bool
		negIDs     map[string]bool
		searches   []SearchHistoryEntry
		localTrack []TrackCandidate
		localAlbum []catalog.Album
		localArt   []catalog.Artist
	)

	if fc.repo != nil {
		tAff, aAff, gAff, recentIDs, _, likedIDs, _, _ = fc.repo.LoadProfile(ctx, 50)
		lAff, _ = fc.repo.LoadLanguageAffinities(ctx)
		alAff, _ = fc.repo.LoadAlbumAffinities(ctx)
		negIDs, _ = fc.repo.LoadNegativeFeedbackIDs(ctx)
		searches, _ = fc.repo.ListRecentSearches(ctx, 15)
		localTrack, _ = fc.repo.LoadLocalCandidateTracks(ctx, 250)
		localAlbum, _ = fc.repo.LoadLocalCandidateAlbums(ctx, 30)
		localArt, _ = fc.repo.LoadLocalCandidateArtists(ctx, 24)
	}

	// Enrich with bounded, deduplicated provider calls when allowed & useful.
	var (
		providerTracks  []TrackCandidate
		providerAlbums  []catalog.Album
		providerArtists []catalog.Artist
		topArtistName   string
		topArtistTracks []TrackCandidate
		searchTracks    []TrackCandidate
		discoveryTracks []TrackCandidate
	)

	if allowProvider && fc.provider != nil {
		var wg sync.WaitGroup
		var mu sync.Mutex

		// 1. Top preferred artist -> top tracks + related artists.
		if len(profile.TopArtists) > 0 {
			topArt := profile.TopArtists[0]
			topArtistName = topArt.Label
			if aa, ok := aAff[topArt.Key]; ok && aa.ArtistID != "" {
				wg.Add(1)
				go func(artistID, artistName string) {
					defer wg.Done()
					art, err := fc.provider.GetArtist(ctx, artistID)
					if err != nil {
						return
					}
					mu.Lock()
					defer mu.Unlock()
					for _, t := range art.TopTracks {
						topArtistTracks = append(topArtistTracks, TrackCandidate{
							Track:      t,
							Source:     SourceSameArtist,
							ReasonHint: "Because you listen to " + artistName,
						})
					}
					providerAlbums = append(providerAlbums, art.Albums...)
					providerArtists = append(providerArtists, art.RelatedArtists...)
				}(aa.ArtistID, topArtistName)
			}
		}

		// 2. Most recent search query -> search candidates.
		if len(searches) > 0 {
			q := searches[0].Query
			wg.Add(1)
			go func(query string) {
				defer wg.Done()
				res, err := fc.provider.Search(ctx, query)
				if err != nil {
					return
				}
				mu.Lock()
				defer mu.Unlock()
				for _, t := range res.Tracks {
					searchTracks = append(searchTracks, TrackCandidate{
						Track:      t,
						Source:     SourceGenreSearch,
						ReasonHint: "Based on your search \"" + query + "\"",
					})
				}
				providerAlbums = append(providerAlbums, res.Albums...)
				providerArtists = append(providerArtists, res.Artists...)
			}(q)
		}

		// 3. Explore charts (cold-start + 20-30% discovery pool).
		wg.Add(1)
		go func() {
			defer wg.Done()
			exp, err := fc.provider.GetExplore(ctx)
			if err != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for _, t := range exp.TopTracks {
				discoveryTracks = append(discoveryTracks, TrackCandidate{
					Track:      t,
					Source:     SourceExploreCharts,
					ReasonHint: "Discover something new",
				})
			}
			providerAlbums = append(providerAlbums, exp.NewReleases...)
		}()

		wg.Wait()
	}

	// Merge and score all track candidates deterministically.
	allTracks := mergeTrackCandidates(localTrack, topArtistTracks, searchTracks, discoveryTracks, providerTracks)
	scoredTracks := scoreHomeTracks(allTracks, profile, tAff, aAff, gAff, lAff, recentIDs, likedIDs, negIDs, searches, now, fc.halfLifeDays)

	usedTrackIDs := make(map[string]bool)
	expiresAt := now.Add(homeFeedCacheTTL).Unix()
	var sections []FeedSection

	// Section A: Made For You (75% preference-aligned + 25% discovery, artist-diverse).
	madeForYou := pickDiverseTrackItems(scoredTracks, usedTrackIDs, 12, 2, 0.25)
	if len(madeForYou) > 0 {
		sections = append(sections, FeedSection{
			ID:          "made_for_you",
			Title:       "Made For You",
			Subtitle:    madeForYouSubtitle(profile),
			Type:        FeedEntityTrack,
			Items:       madeForYou,
			GeneratedAt: now.Unix(),
			ExpiresAt:   expiresAt,
		})
	}

	// Section B: Your Rotation (frequently/recently played local tracks).
	rotation := pickRotationItems(scoredTracks, tAff, recentIDs, 10)
	if len(rotation) > 0 {
		sections = append(sections, FeedSection{
			ID:          "your_rotation",
			Title:       "Your Rotation",
			Subtitle:    "Tracks you keep coming back to",
			Type:        FeedEntityTrack,
			Items:       rotation,
			GeneratedAt: now.Unix(),
			ExpiresAt:   expiresAt,
		})
	}

	// Section C: Because You Listen To <Top Artist>.
	if topArtistName != "" {
		becauseItems := pickBySource(scoredTracks, usedTrackIDs, map[CandidateSource]bool{
			SourceSameArtist:    true,
			SourceRelatedArtist: true,
		}, 10)
		if len(becauseItems) > 0 {
			sections = append(sections, FeedSection{
				ID:          "because_you_listen_to",
				Title:       "Because You Listen To " + topArtistName,
				Subtitle:    "More tracks and influences around " + topArtistName,
				Type:        FeedEntityTrack,
				Items:       becauseItems,
				GeneratedAt: now.Unix(),
				ExpiresAt:   expiresAt,
			})
		}
	}

	// Section D: Based On Your Searches.
	if len(searches) > 0 {
		searchItems := pickSearchBasedItems(scoredTracks, usedTrackIDs, searches, 10)
		if len(searchItems) > 0 {
			sections = append(sections, FeedSection{
				ID:          "based_on_searches",
				Title:       "Based On Your Searches",
				Subtitle:    "Inspired by your recent search for \"" + searches[0].Query + "\"",
				Type:        FeedEntityTrack,
				Items:       searchItems,
				GeneratedAt: now.Unix(),
				ExpiresAt:   expiresAt,
			})
		}
	}

	// Section E: Discover Something New (unplayed/explore/adjacent tracks).
	discoverItems := pickDiscoveryItems(scoredTracks, usedTrackIDs, recentIDs, 10)
	if len(discoverItems) > 0 {
		sections = append(sections, FeedSection{
			ID:          "discover_new",
			Title:       "Discover Something New",
			Subtitle:    "Fresh picks outside your usual rotation",
			Type:        FeedEntityTrack,
			Items:       discoverItems,
			GeneratedAt: now.Unix(),
			ExpiresAt:   expiresAt,
		})
	}

	// Section F: Personalized Albums.
	albumItems := buildAlbumItems(mergeAlbums(localAlbum, providerAlbums), alAff, aAff, negIDs, now, fc.halfLifeDays, 10)
	if len(albumItems) > 0 {
		sections = append(sections, FeedSection{
			ID:          "personalized_albums",
			Title:       "Albums For You",
			Subtitle:    "Records aligned with your saved and listening taste",
			Type:        FeedEntityAlbum,
			Items:       albumItems,
			GeneratedAt: now.Unix(),
			ExpiresAt:   expiresAt,
		})
	}

	// Section G: Artists For You.
	artistItems := buildArtistItems(mergeArtists(localArt, providerArtists), aAff, negIDs, now, fc.halfLifeDays, 10)
	if len(artistItems) > 0 {
		sections = append(sections, FeedSection{
			ID:          "artists_for_you",
			Title:       "Artists For You",
			Subtitle:    "Creators shaping your listening profile",
			Type:        FeedEntityArtist,
			Items:       artistItems,
			GeneratedAt: now.Unix(),
			ExpiresAt:   expiresAt,
		})
	}

	// Section H: Back In Your Collection (liked/cached tracks not played very recently).
	collectionItems := pickCollectionRevisitItems(localTrack, recentIDs, negIDs, 10)
	if len(collectionItems) > 0 {
		sections = append(sections, FeedSection{
			ID:          "back_in_collection",
			Title:       "Back In Your Collection",
			Subtitle:    "Liked and cached tracks worth revisiting",
			Type:        FeedEntityTrack,
			Items:       collectionItems,
			GeneratedAt: now.Unix(),
			ExpiresAt:   expiresAt,
		})
	}

	return PersonalizedHomeFeed{
		GeneratedAt:    now.Unix(),
		ProfileVersion: profile.Version,
		IsColdStart:    profile.IsColdStart,
		FromCache:      false,
		Stale:          false,
		Sections:       sections,
	}, nil
}

func madeForYouSubtitle(p TasteProfile) string {
	if p.IsColdStart {
		return "Explore tracks to start shaping your personal mix"
	}
	if len(p.TopArtists) > 0 && len(p.TopGenres) > 0 {
		return "Blended from " + p.TopArtists[0].Label + " & " + p.TopGenres[0].Label
	}
	if len(p.TopArtists) > 0 {
		return "Tailored around " + p.TopArtists[0].Label + " and your listening history"
	}
	return "Personalized from your listening, likes, and searches"
}

func mergeTrackCandidates(groups ...[]TrackCandidate) []TrackCandidate {
	seen := make(map[string]bool)
	var out []TrackCandidate
	for _, grp := range groups {
		for _, c := range grp {
			if c.Track.ID == "" || strings.TrimSpace(c.Track.Title) == "" {
				continue
			}
			if seen[c.Track.ID] {
				continue
			}
			seen[c.Track.ID] = true
			out = append(out, c)
		}
	}
	return out
}

func scoreHomeTracks(
	candidates []TrackCandidate,
	profile TasteProfile,
	tAff map[string]TrackAffinity,
	aAff map[string]ArtistAffinity,
	gAff map[string]GenreAffinity,
	lAff map[string]LanguageAffinity,
	recentIDs map[string]int64,
	likedIDs map[string]bool,
	negIDs map[string]bool,
	searches []SearchHistoryEntry,
	now time.Time,
	halfLifeDays float64,
) []FeedItem {
	// Build search query token set for search relevance matching.
	searchTokens := make([]string, 0, len(searches))
	for i, s := range searches {
		if i >= 10 {
			break
		}
		if s.NormalizedQuery != "" {
			searchTokens = append(searchTokens, s.NormalizedQuery)
		}
	}

	out := make([]FeedItem, 0, len(candidates))
	for _, c := range candidates {
		t := c.Track
		if negIDs[t.ID] {
			continue
		}
		if ta, ok := tAff[t.ID]; ok && (ta.Disliked || ta.Hidden) {
			continue
		}

		// 1. GenreAffinity (0..1)
		var genreScore float64
		if g := strings.ToLower(strings.TrimSpace(c.Genre)); g != "" {
			if ga, ok := gAff[g]; ok {
				decayed := DecayScore(ga.Score, ga.UpdatedAt, now, halfLifeDays)
				if decayed > 0 {
					genreScore = clamp01(math.Log1p(decayed) / math.Log1p(6.0))
				}
			}
		}

		// 2. ArtistAffinity (0..1)
		var artistScore float64
		aKey := NormalizeArtistKey(t.ArtistID, t.ArtistName)
		if aa, ok := aAff[aKey]; ok {
			decayed := DecayScore(aa.Score, aa.UpdatedAt, now, halfLifeDays)
			if decayed > 0 {
				artistScore = clamp01(math.Log1p(decayed) / math.Log1p(8.0))
			}
		}

		// 3. LanguageAffinity (0..1) — missing language stays neutral (0), never penalized.
		var langScore float64
		_ = lAff

		// 4. SearchRelevance (0..1)
		var searchScore float64
		lowerTitle := strings.ToLower(t.Title)
		lowerArtist := strings.ToLower(t.ArtistName)
		for idx, q := range searchTokens {
			if strings.Contains(lowerTitle, q) || strings.Contains(lowerArtist, q) {
				recency := 1.0 - float64(idx)*0.08
				if recency > searchScore {
					searchScore = recency
				}
			}
		}
		if c.Source == SourceGenreSearch && searchScore < 0.75 {
			searchScore = 0.75
		}

		// 5. ListeningBehaviour (0..1)
		var listenScore float64
		if ta, ok := tAff[t.ID]; ok {
			decayed := DecayScore(ta.Score, ta.UpdatedAt, now, halfLifeDays)
			if decayed > 0 {
				listenScore = clamp01(math.Log1p(decayed) / math.Log1p(6.0))
			}
		}
		if likedIDs[t.ID] || t.IsLiked {
			listenScore = math.Min(1.0, listenScore+0.35)
		}

		// 6. DiscoveryRelevance (0..1)
		var discoveryScore float64
		if _, playedRecently := recentIDs[t.ID]; !playedRecently {
			discoveryScore = 0.7
		}
		if c.Source == SourceExploreCharts || c.Source == SourceRelatedArtist {
			discoveryScore = 1.0
		}

		total := genreScore*0.30 +
			artistScore*0.25 +
			langScore*0.15 +
			searchScore*0.15 +
			listenScore*0.10 +
			discoveryScore*0.05

		if profile.IsColdStart && c.Source == SourceExploreCharts {
			total += 0.20
		}

		reason := c.ReasonHint
		if reason == "" {
			switch {
			case artistScore >= 0.4 && t.ArtistName != "":
				reason = "Because you listen to " + t.ArtistName
			case likedIDs[t.ID] || t.IsLiked:
				reason = "From your liked tracks"
			case searchScore >= 0.5:
				reason = "Matches your recent search"
			default:
				reason = "Recommended for your taste"
			}
		}

		trCopy := t
		out = append(out, FeedItem{
			StableID:   t.ID,
			EntityType: FeedEntityTrack,
			Score:      total,
			Reason:     reason,
			Source:     c.Source,
			Track:      &trCopy,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].StableID < out[j].StableID
	})
	return out
}

func pickDiverseTrackItems(scored []FeedItem, used map[string]bool, limit, maxPerArtist int, discoveryRatio float64) []FeedItem {
	if len(scored) == 0 || limit <= 0 {
		return nil
	}
	discoverySlots := int(math.Round(float64(limit) * discoveryRatio))
	familiarLimit := limit - discoverySlots

	artistCounts := make(map[string]int)
	var familiar []FeedItem
	var discovery []FeedItem

	for _, item := range scored {
		if used[item.StableID] || item.Track == nil {
			continue
		}
		aKey := NormalizeArtistKey(item.Track.ArtistID, item.Track.ArtistName)
		if artistCounts[aKey] >= maxPerArtist {
			continue
		}
		isDisc := item.Source == SourceExploreCharts || item.Source == SourceRelatedArtist
		if isDisc && len(discovery) < discoverySlots {
			discovery = append(discovery, item)
			artistCounts[aKey]++
			used[item.StableID] = true
		} else if !isDisc && len(familiar) < familiarLimit {
			familiar = append(familiar, item)
			artistCounts[aKey]++
			used[item.StableID] = true
		}
		if len(familiar)+len(discovery) >= limit {
			break
		}
	}

	// Fill any remaining slots if either pool was small.
	if len(familiar)+len(discovery) < limit {
		for _, item := range scored {
			if used[item.StableID] || item.Track == nil {
				continue
			}
			aKey := NormalizeArtistKey(item.Track.ArtistID, item.Track.ArtistName)
			if artistCounts[aKey] >= maxPerArtist {
				continue
			}
			familiar = append(familiar, item)
			artistCounts[aKey]++
			used[item.StableID] = true
			if len(familiar)+len(discovery) >= limit {
				break
			}
		}
	}

	// Interleave discovery items into familiar items so discovery feels organic.
	out := make([]FeedItem, 0, len(familiar)+len(discovery))
	fi, di := 0, 0
	for fi < len(familiar) || di < len(discovery) {
		for k := 0; k < 3 && fi < len(familiar); k++ {
			out = append(out, familiar[fi])
			fi++
		}
		if di < len(discovery) {
			out = append(out, discovery[di])
			di++
		}
	}
	return out
}

func pickRotationItems(scored []FeedItem, tAff map[string]TrackAffinity, recentIDs map[string]int64, limit int) []FeedItem {
	var out []FeedItem
	for _, item := range scored {
		if item.Track == nil {
			continue
		}
		ta, hasAff := tAff[item.StableID]
		_, isRecent := recentIDs[item.StableID]
		if (hasAff && ta.PlayCount > 0 && ta.Score > 0) || isRecent {
			cp := item
			cp.Reason = "In your recent rotation"
			out = append(out, cp)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

func pickBySource(scored []FeedItem, used map[string]bool, sources map[CandidateSource]bool, limit int) []FeedItem {
	var out []FeedItem
	for _, item := range scored {
		if used[item.StableID] || !sources[item.Source] {
			continue
		}
		used[item.StableID] = true
		out = append(out, item)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func pickSearchBasedItems(scored []FeedItem, used map[string]bool, searches []SearchHistoryEntry, limit int) []FeedItem {
	var out []FeedItem
	for _, item := range scored {
		if used[item.StableID] || item.Track == nil {
			continue
		}
		matched := item.Source == SourceGenreSearch
		if !matched {
			lt := strings.ToLower(item.Track.Title)
			la := strings.ToLower(item.Track.ArtistName)
			for i, s := range searches {
				if i >= 8 {
					break
				}
				if s.NormalizedQuery != "" && (strings.Contains(lt, s.NormalizedQuery) || strings.Contains(la, s.NormalizedQuery)) {
					matched = true
					break
				}
			}
		}
		if matched {
			used[item.StableID] = true
			out = append(out, item)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

func pickDiscoveryItems(scored []FeedItem, used map[string]bool, recentIDs map[string]int64, limit int) []FeedItem {
	var out []FeedItem
	for _, item := range scored {
		if used[item.StableID] || item.Track == nil {
			continue
		}
		if _, played := recentIDs[item.StableID]; played {
			continue
		}
		used[item.StableID] = true
		cp := item
		cp.Reason = "Discover something new"
		out = append(out, cp)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func pickCollectionRevisitItems(local []TrackCandidate, recentIDs map[string]int64, negIDs map[string]bool, limit int) []FeedItem {
	var out []FeedItem
	for _, c := range local {
		t := c.Track
		if t.ID == "" || negIDs[t.ID] {
			continue
		}
		if _, playedRecently := recentIDs[t.ID]; playedRecently {
			continue
		}
		trCopy := t
		out = append(out, FeedItem{
			StableID:   t.ID,
			EntityType: FeedEntityTrack,
			Score:      0.65,
			Reason:     "From your collection",
			Source:     c.Source,
			Track:      &trCopy,
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func mergeAlbums(groups ...[]catalog.Album) []catalog.Album {
	seen := make(map[string]bool)
	var out []catalog.Album
	for _, grp := range groups {
		for _, a := range grp {
			if a.ID == "" || strings.TrimSpace(a.Title) == "" || seen[a.ID] {
				continue
			}
			seen[a.ID] = true
			out = append(out, a)
		}
	}
	return out
}

func buildAlbumItems(
	albums []catalog.Album,
	alAff map[string]AlbumAffinity,
	aAff map[string]ArtistAffinity,
	negIDs map[string]bool,
	now time.Time,
	halfLifeDays float64,
	limit int,
) []FeedItem {
	var out []FeedItem
	for _, a := range albums {
		if negIDs[a.ID] {
			continue
		}
		var score float64 = 0.25
		if aa, ok := alAff[a.ID]; ok {
			score += clamp01(DecayScore(aa.Score, aa.UpdatedAt, now, halfLifeDays) / 4.0)
			if aa.Saved {
				score += 0.20
			}
		}
		aKey := NormalizeArtistKey(a.ArtistID, a.ArtistName)
		if ara, ok := aAff[aKey]; ok {
			score += clamp01(DecayScore(ara.Score, ara.UpdatedAt, now, halfLifeDays)/6.0) * 0.5
		}
		alCopy := a
		out = append(out, FeedItem{
			StableID:   a.ID,
			EntityType: FeedEntityAlbum,
			Score:      score,
			Reason:     "Album for your taste",
			Source:     SourceLibrary,
			Album:      &alCopy,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].StableID < out[j].StableID
	})
	if len(out) > limit {
		return out[:limit]
	}
	return out
}

func mergeArtists(groups ...[]catalog.Artist) []catalog.Artist {
	seen := make(map[string]bool)
	var out []catalog.Artist
	for _, grp := range groups {
		for _, a := range grp {
			if a.ID == "" || strings.TrimSpace(a.Name) == "" || seen[a.ID] {
				continue
			}
			seen[a.ID] = true
			out = append(out, a)
		}
	}
	return out
}

func buildArtistItems(
	artists []catalog.Artist,
	aAff map[string]ArtistAffinity,
	negIDs map[string]bool,
	now time.Time,
	halfLifeDays float64,
	limit int,
) []FeedItem {
	var out []FeedItem
	for _, a := range artists {
		if negIDs[a.ID] {
			continue
		}
		score := 0.25
		aKey := NormalizeArtistKey(a.ID, a.Name)
		if aa, ok := aAff[aKey]; ok {
			score += clamp01(DecayScore(aa.Score, aa.UpdatedAt, now, halfLifeDays) / 6.0)
		}
		arCopy := a
		out = append(out, FeedItem{
			StableID:   a.ID,
			EntityType: FeedEntityArtist,
			Score:      score,
			Reason:     "Artist you explore",
			Source:     SourceRelatedArtist,
			Artist:     &arCopy,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].StableID < out[j].StableID
	})
	if len(out) > limit {
		return out[:limit]
	}
	return out
}
