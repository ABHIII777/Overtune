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
	lrcTagRe  = regexp.MustCompile(`^\[(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?\]\s*`)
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

func parseEnhancedWords(rawBody string, lineTimeMs int64) ([]LyricWord, string) {
	matches := lrcWordRe.FindAllStringSubmatchIndex(rawBody, -1)
	if len(matches) == 0 {
		return nil, strings.TrimSpace(rawBody)
	}
	words := make([]LyricWord, 0, len(matches)+1)
	plainParts := make([]string, 0, len(matches)+1)

	prefix := strings.TrimSpace(rawBody[:matches[0][0]])
	firstWordMs := parseTimestampMs(
		rawBody[matches[0][2]:matches[0][3]],
		rawBody[matches[0][4]:matches[0][5]],
		sliceAt(rawBody, matches[0], 3),
	)
	if prefix != "" {
		leading := LyricWord{TimeMs: lineTimeMs, Text: prefix}
		if firstWordMs > lineTimeMs {
			leading.EndTimeMs = firstWordMs
		}
		words = append(words, leading)
		plainParts = append(plainParts, prefix)
	}

	for _, loc := range matches {
		wMs := parseTimestampMs(
			rawBody[loc[2]:loc[3]],
			rawBody[loc[4]:loc[5]],
			sliceAt(rawBody, loc, 3),
		)
		wText := strings.TrimSpace(rawBody[loc[8]:loc[9]])
		if wText == "" {
			// A trailing empty timestamp (e.g. <00:12.00>) is a real end cue
			// for the preceding word, not a word of its own.
			if len(words) > 0 && wMs > words[len(words)-1].TimeMs {
				words[len(words)-1].EndTimeMs = wMs
			}
			continue
		}
		if len(words) > 0 && words[len(words)-1].EndTimeMs == 0 && wMs > words[len(words)-1].TimeMs {
			words[len(words)-1].EndTimeMs = wMs
		}
		words = append(words, LyricWord{
			TimeMs: wMs,
			Text:   wText,
		})
		plainParts = append(plainParts, wText)
	}
	return words, strings.Join(plainParts, " ")
}

func sliceAt(raw string, loc []int, group int) string {
	if len(loc) <= 2*group+1 {
		return ""
	}
	start, end := loc[2*group], loc[2*group+1]
	if start < 0 || end < 0 {
		return ""
	}
	return raw[start:end]
}

// ParseLRC parses standard and Enhanced LRC-formatted synchronized lyrics into
// sorted LyricLine entries without fabricating word timestamps.
func ParseLRC(raw string) []LyricLine {
	var lines []LyricLine
	for _, rawLine := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		var times []int64
		rest := trimmed
		for {
			loc := lrcTagRe.FindStringSubmatchIndex(rest)
			if loc == nil || loc[0] != 0 {
				break
			}
			times = append(times, parseTimestampMs(
				sliceAt(rest, loc, 1),
				sliceAt(rest, loc, 2),
				sliceAt(rest, loc, 3),
			))
			rest = rest[loc[1]:]
		}
		if len(times) == 0 {
			continue
		}

		words, text := parseEnhancedWords(rest, times[0])
		if text == "" {
			continue
		}
		// Repeated line timestamps duplicate a plain line. Enhanced word
		// timestamps describe one occurrence, so do not duplicate them.
		if len(times) > 1 && len(words) > 0 {
			times = times[:1]
		}
		for _, tm := range times {
			lines = append(lines, LyricLine{
				TimeMs: tm,
				Text:   text,
				Words:  words,
			})
		}
	}
	sort.SliceStable(lines, func(i, j int) bool {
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

// HasUsableSync returns true only when parsed lines contain real, non-zero progression timestamps.
// This rejects malformed or placeholder LRC where every line has [00:00.00].
func HasUsableSync(lines []LyricLine) bool {
	if len(lines) == 0 {
		return false
	}
	for _, l := range lines {
		if l.TimeMs > 0 {
			return true
		}
	}
	return false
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
			usableSync := HasUsableSync(lines)
			if !usableSync {
				lines = nil
			}
			return LyricsResult{
				TrackID:     trackID,
				PlainLyrics: plain,
				Lines:       lines,
				IsSynced:    usableSync,
				Source:      src,
				Available:   plain != "" || usableSync,
			}
		}
	}

	if localAudioPath != "" {
		lrcPath := strings.TrimSuffix(localAudioPath, filepath.Ext(localAudioPath)) + ".lrc"
		if b, err := os.ReadFile(lrcPath); err == nil {
			raw := string(b)
			lines := ParseLRC(raw)
			usableSync := HasUsableSync(lines)
			if !usableSync {
				lines = nil
			}
			res := LyricsResult{
				TrackID:     trackID,
				PlainLyrics: raw,
				Lines:       lines,
				IsSynced:    usableSync,
				Source:      "local-lrc",
				Available:   usableSync || strings.TrimSpace(raw) != "",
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
