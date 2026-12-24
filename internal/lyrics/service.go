package lyrics

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// LyricWord represents a single word-level timestamp in Enhanced LRC lyrics.
type LyricWord struct {
	TimeMs    int64  `json:"timeMs"`
	EndTimeMs int64  `json:"endTimeMs,omitempty"`
	Text      string `json:"text"`
}

// LyricLine represents a single timestamped lyric line.
type LyricLine struct {
	TimeMs    int64       `json:"timeMs"`
	EndTimeMs int64       `json:"endTimeMs,omitempty"`
	Text      string      `json:"text"`
	Words     []LyricWord `json:"words,omitempty"`
}

// LyricsResult holds plain or synchronized lyrics for a track.
type LyricsResult struct {
	TrackID     string      `json:"trackId"`
	PlainLyrics string      `json:"plainLyrics"`
	Lines       []LyricLine `json:"lines"`
	IsSynced    bool        `json:"isSynced"`
	Source      string      `json:"source"`
	Available   bool        `json:"available"`
}

var (
	lrcLineRe = regexp.MustCompile(`^\[(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?\]\s*(.*)$`)
	lrcWordRe = regexp.MustCompile(`<(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?>\s*([^<]*)`)
)

func parseTimestampMs(minStr, secStr, fracStr string) int64 {
	minVal, _ := strconv.ParseInt(minStr, 10, 64)
	secVal, _ := strconv.ParseInt(secStr, 10, 64)
	var msVal int64
	if fracStr != "" {
		frac := fracStr
		for len(frac) < 3 {
			frac += "0"
		}
		msVal, _ = strconv.ParseInt(frac[:3], 10, 64)
	}
	return minVal*60000 + secVal*1000 + msVal
}

func parseEnhancedWords(rawBody string) ([]LyricWord, string) {
	matches := lrcWordRe.FindAllStringSubmatch(rawBody, -1)
	if len(matches) == 0 {
		return nil, strings.TrimSpace(rawBody)
	}
	words := make([]LyricWord, 0, len(matches))
	var plainParts []string
	for _, wm := range matches {
		wMs := parseTimestampMs(wm[1], wm[2], wm[3])
		wText := strings.TrimSpace(wm[4])
		if wText == "" {
			continue
		}
		words = append(words, LyricWord{
			TimeMs: wMs,
			Text:   wText,
		})
		plainParts = append(plainParts, wText)
	}
	for i := 0; i < len(words)-1; i++ {
		words[i].EndTimeMs = words[i+1].TimeMs
	}
	return words, strings.Join(plainParts, " ")
}

// ParseLRC parses standard and Enhanced LRC-formatted synchronized lyrics into
// sorted LyricLine entries without fabricating word timestamps.
func ParseLRC(raw string) []LyricLine {
	var lines []LyricLine
	for _, rawLine := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		m := lrcLineRe.FindStringSubmatch(trimmed)
		if len(m) != 5 {
			continue
		}
		totalMs := parseTimestampMs(m[1], m[2], m[3])
		words, text := parseEnhancedWords(m[4])
		if text != "" {
			lines = append(lines, LyricLine{
				TimeMs: totalMs,
				Text:   text,
				Words:  words,
			})
		}
	}
	sort.Slice(lines, func(i, j int) bool {
		return lines[i].TimeMs < lines[j].TimeMs
	})
	for i := 0; i < len(lines)-1; i++ {
		lines[i].EndTimeMs = lines[i+1].TimeMs
		if n := len(lines[i].Words); n > 0 && lines[i].Words[n-1].EndTimeMs == 0 {
			lines[i].Words[n-1].EndTimeMs = lines[i+1].TimeMs
		}
	}
	return lines
}

// Service retrieves, parses, and caches plain and synchronized lyrics.
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// GetLyrics looks up cached lyrics or a sidecar .lrc file for local tracks.
// Returns Available=false cleanly when no lyrics exist.
func (s *Service) GetLyrics(ctx context.Context, trackID, localAudioPath string) LyricsResult {
	if s.db != nil {
		var plain, synced, src string
		err := s.db.QueryRowContext(ctx, `
			SELECT plain_lyrics, synced_lrc, source FROM lyrics_cache WHERE track_id = ?
		`, trackID).Scan(&plain, &synced, &src)
		if err == nil {
			lines := ParseLRC(synced)
			return LyricsResult{
				TrackID:     trackID,
				PlainLyrics: plain,
				Lines:       lines,
				IsSynced:    len(lines) > 0,
				Source:      src,
				Available:   plain != "" || len(lines) > 0,
			}
		}
	}

	if localAudioPath != "" {
		lrcPath := strings.TrimSuffix(localAudioPath, filepath.Ext(localAudioPath)) + ".lrc"
		if b, err := os.ReadFile(lrcPath); err == nil {
			raw := string(b)
			lines := ParseLRC(raw)
			res := LyricsResult{
				TrackID:     trackID,
				PlainLyrics: raw,
				Lines:       lines,
				IsSynced:    len(lines) > 0,
				Source:      "local-lrc",
				Available:   len(lines) > 0 || strings.TrimSpace(raw) != "",
			}
			_ = s.SaveCache(ctx, res, raw)
			return res
		}
	}

	return LyricsResult{
		TrackID:   trackID,
		Lines:     []LyricLine{},
		Available: false,
	}
}

// SaveCache stores lyrics in SQLite lyrics_cache.
func (s *Service) SaveCache(ctx context.Context, res LyricsResult, rawLRC string) error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO lyrics_cache (track_id, plain_lyrics, synced_lrc, source, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(track_id) DO UPDATE SET
			plain_lyrics = excluded.plain_lyrics,
			synced_lrc = excluded.synced_lrc,
			source = excluded.source,
			updated_at = excluded.updated_at
	`, res.TrackID, res.PlainLyrics, rawLRC, res.Source, time.Now().Unix())
	return err
}
