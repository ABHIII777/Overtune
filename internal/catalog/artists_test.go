package catalog

import "testing"

func TestNormalizeTrackArtistsPreservesStructuredAndAmbiguousNames(t *testing.T) {
	// 1. Structured multi-artist collaboration (Kendrick Lamar & SZA)
	collab := Track{
		ID:         "yt-all-the-stars",
		Title:      "All The Stars",
		ArtistID:   "UC-kendrick",
		ArtistName: "Kendrick Lamar & SZA",
		Artists: []ArtistCredit{
			{ID: "UC-kendrick", Name: "Kendrick Lamar", Role: "primary", ProviderID: "UC-kendrick"},
			{ID: "UC-sza", Name: "SZA", Role: "primary", ProviderID: "UC-sza"},
			{ID: "UC-sza", Name: "SZA", Role: "primary", ProviderID: "UC-sza"}, // duplicate should be deduped
		},
	}
	NormalizeTrackArtists(&collab)
	if len(collab.Artists) != 2 {
		t.Fatalf("expected 2 deduplicated artist credits, got %d", len(collab.Artists))
	}
	if collab.Artists[0].ID != "UC-kendrick" || collab.Artists[1].ID != "UC-sza" {
		t.Fatalf("expected ordered Kendrick + SZA, got %+v", collab.Artists)
	}

	// 2. Band name with ampersand/comma must NOT be blindly split
	band := Track{
		ID:         "yt-ewf",
		Title:      "September",
		ArtistID:   "UC-ewf",
		ArtistName: "Earth, Wind & Fire",
	}
	NormalizeTrackArtists(&band)
	if len(band.Artists) != 1 || band.Artists[0].Name != "Earth, Wind & Fire" {
		t.Fatalf("expected Earth, Wind & Fire to remain a single artist credit, got %+v", band.Artists)
	}

	// 3. Featured artist formatting
	feat := []ArtistCredit{
		{ID: "a1", Name: "Artist A", Role: "primary"},
		{ID: "a2", Name: "Artist B", Role: "featured"},
	}
	if got := FormatArtistCredits(feat); got != "Artist A feat. Artist B" {
		t.Fatalf("unexpected formatted credits: %q", got)
	}
}
