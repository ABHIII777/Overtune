package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"overtune/internal/catalog"
	"overtune/internal/storage/repositories"
)

var supportedExtensions = map[string]bool{
	".mp3":  true,
	".flac": true,
	".wav":  true,
	".aac":  true,
	".m4a":  true,
	".ogg":  true,
	".opus": true,
	".alac": true,
}

// ScanSummary reports the results of scanning a local music folder.
type ScanSummary struct {
	ScannedFiles int `json:"scannedFiles"`
	AddedTracks  int `json:"addedTracks"`
}

// Scanner recursively indexes local audio files into SQLite using ffprobe for metadata.
type Scanner struct {
	repo        *repositories.LibraryRepository
	ffprobePath string
}

func NewScanner(repo *repositories.LibraryRepository, ffprobePath string) *Scanner {
	if ffprobePath == "" {
		ffprobePath = "ffprobe"
	}
	return &Scanner{repo: repo, ffprobePath: ffprobePath}
}

func (s *Scanner) ScanFolder(ctx context.Context, root string) (ScanSummary, error) {
	if err := s.repo.AddLocalFolder(ctx, root); err != nil {
		return ScanSummary{}, err
	}

	var summary ScanSummary
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if !supportedExtensions[ext] {
			return nil
		}
		summary.ScannedFiles++

		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}

		track := s.extractMetadata(ctx, path, d.Name())
		if err := s.repo.UpsertTrack(ctx, track); err != nil {
			return err
		}
		if err := s.repo.UpsertLocalFile(ctx, path, track.ID, info.Size(), info.ModTime().Unix()); err != nil {
			return err
		}
		summary.AddedTracks++
		return nil
	})
	return summary, err
}

func (s *Scanner) extractMetadata(ctx context.Context, path, fallbackName string) catalog.Track {
	sum := sha256.Sum256([]byte(path))
	id := "loc-" + hex.EncodeToString(sum[:8])

	title := strings.TrimSuffix(fallbackName, filepath.Ext(fallbackName))
	artist := "Unknown Artist"
	album := "Local Library"
	var durationMs int64

	cmd := exec.CommandContext(ctx, s.ffprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		path,
	)
	if out, err := cmd.Output(); err == nil {
		var parsed struct {
			Format struct {
				Duration string            `json:"duration"`
				Tags     map[string]string `json:"tags"`
			} `json:"format"`
		}
		if json.Unmarshal(out, &parsed) == nil {
			if durSec, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil {
				durationMs = int64(durSec * 1000)
			}
			for k, v := range parsed.Format.Tags {
				switch strings.ToLower(k) {
				case "title":
					if v != "" {
						title = v
					}
				case "artist", "album_artist":
					if v != "" {
						artist = v
					}
				case "album":
					if v != "" {
						album = v
					}
				}
			}
		}
	}

	return catalog.Track{
		ID:          id,
		Title:       title,
		ArtistName:  artist,
		AlbumTitle:  album,
		DurationMs:  durationMs,
		SourceType:  "local",
		AccentColor: "#38bdf8",
	}
}
