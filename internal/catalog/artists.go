package catalog

import (
	"strings"
)

// NormalizeTrackArtists ensures Track.Artists is populated cleanly without blindly
// splitting ambiguous punctuation (e.g., "Earth, Wind & Fire", "Tyler, The Creator").
// Structured credits from providers always take precedence.
func NormalizeTrackArtists(t *Track) {
	if t == nil {
		return
	}
	t.Artists = normalizeCreditSlice(t.Artists, t.ArtistID, t.ArtistName)
	if len(t.Artists) > 0 {
		if t.ArtistID == "" {
			t.ArtistID = t.Artists[0].ID
		}
		if strings.TrimSpace(t.ArtistName) == "" {
			t.ArtistName = FormatArtistCredits(t.Artists)
		}
	}
}

// NormalizeAlbumArtists ensures Album.Artists is populated cleanly.
func NormalizeAlbumArtists(a *Album) {
	if a == nil {
		return
	}
	a.Artists = normalizeCreditSlice(a.Artists, a.ArtistID, a.ArtistName)
	if len(a.Artists) > 0 {
		if a.ArtistID == "" {
			a.ArtistID = a.Artists[0].ID
		}
		if strings.TrimSpace(a.ArtistName) == "" {
			a.ArtistName = FormatArtistCredits(a.Artists)
		}
	}
}

// FormatArtistCredits joins structured credits into a readable display string.
func FormatArtistCredits(credits []ArtistCredit) string {
	if len(credits) == 0 {
		return ""
	}
	var primaries []string
	var featured []string
	for _, c := range credits {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			continue
		}
		if strings.EqualFold(c.Role, "featured") {
			featured = append(featured, name)
		} else {
			primaries = append(primaries, name)
		}
	}
	base := strings.Join(primaries, " & ")
	if len(featured) > 0 {
		if base == "" {
			return strings.Join(featured, ", ")
		}
		return base + " feat. " + strings.Join(featured, ", ")
	}
	return base
}

func normalizeCreditSlice(credits []ArtistCredit, fallbackID, fallbackName string) []ArtistCredit {
	if len(credits) > 0 {
		seen := make(map[string]bool, len(credits))
		out := make([]ArtistCredit, 0, len(credits))
		for _, c := range credits {
			name := strings.TrimSpace(c.Name)
			if name == "" {
				continue
			}
			id := strings.TrimSpace(c.ID)
			provID := strings.TrimSpace(c.ProviderID)
			if id == "" && provID != "" {
				id = provID
			}
			if provID == "" && id != "" {
				provID = id
			}
			role := strings.ToLower(strings.TrimSpace(c.Role))
			if role != "featured" {
				role = "primary"
			}
			dedupKey := id
			if dedupKey == "" {
				dedupKey = "name:" + strings.ToLower(name)
			}
			if seen[dedupKey] {
				continue
			}
			seen[dedupKey] = true
			out = append(out, ArtistCredit{
				ID:         id,
				Name:       name,
				Role:       role,
				ProviderID: provID,
			})
		}
		return out
	}

	name := strings.TrimSpace(fallbackName)
	id := strings.TrimSpace(fallbackID)
	if name == "" && id == "" {
		return nil
	}
	return []ArtistCredit{
		{
			ID:         id,
			Name:       name,
			Role:       "primary",
			ProviderID: id,
		},
	}
}
