package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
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
	MissingFiles int `json:"missingFiles"`
}

// Scanner recursively indexes local audio files into SQLite using ffprobe for metadata.
type Scanner struct {
	repo        *repositories.LibraryRepository
	artwork     *ArtworkCache
	ffprobePath string
	ffmpegPath  string
}

func NewScanner(repo *repositories.LibraryRepository, ffprobePath string) *Scanner {
	if ffprobePath == "" {
		ffprobePath = "ffprobe"
	}
	return &Scanner{repo: repo, ffprobePath: ffprobePath, ffmpegPath: "ffmpeg"}
}

func (s *Scanner) SetArtworkCache(cache *ArtworkCache, ffmpegPath string) {
	s.artwork = cache
	if ffmpegPath != "" {
		s.ffmpegPath = ffmpegPath
	}
}

func (s *Scanner) ScanFolder(ctx context.Context, root string) (ScanSummary, error) {
	return s.ScanFolderWithProgress(ctx, root, nil)
}

func (s *Scanner) ScanFolderWithProgress(
	ctx context.Context,
	root string,
	onProgress func(scanned int, currentPath string),
) (ScanSummary, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return ScanSummary{}, fmt.Errorf("folder path is empty")
	}
	absRoot, err := filepath.Abs(filepath.Clean(root))
	if err != nil {
		return ScanSummary{}, fmt.Errorf("invalid folder path: %w", err)
	}
	for _, blocked := range []string{"/", "/System", "/Library", "/private/etc", "/etc", "/usr", "/bin", "/sbin", "/dev"} {
		if absRoot == blocked || (blocked != "/" && strings.HasPrefix(absRoot, blocked+"/")) {
			return ScanSummary{}, fmt.Errorf("scanning system directory %q is not permitted", absRoot)
		}
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return ScanSummary{}, fmt.Errorf("cannot access folder: %w", err)
	}
	if !info.IsDir() {
		return ScanSummary{}, fmt.Errorf("path is not a directory")
	}
	root = absRoot

	if err := s.repo.AddLocalFolder(ctx, root); err != nil {
		return ScanSummary{}, err
	}

	var summary ScanSummary
	seen := make(map[string]bool)
	hadWalkErr := false
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			hadWalkErr = true
			return nil
		}
		if d.IsDir() {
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
		seen[path] = true
		if onProgress != nil {
			onProgress(summary.ScannedFiles, path)
		}

		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}

		if prevSize, prevMod, exists, _ := s.repo.GetLocalFileMeta(ctx, path); exists && prevSize == info.Size() && prevMod == info.ModTime().Unix() {
			return nil
		}

		track := s.extractMetadata(ctx, path, d.Name())
		if s.artwork != nil {
			if artPath := s.extractEmbeddedArtwork(ctx, path, track.ID); artPath != "" {
				track.ArtworkURL = artPath
			}
		}
		if err := s.repo.UpsertTrack(ctx, track); err != nil {
			return err
		}
		if err := s.repo.UpsertLocalFile(ctx, path, track.ID, info.Size(), info.ModTime().Unix()); err != nil {
			return err
		}
		summary.AddedTracks++
		return nil
	})
	if err == nil && !hadWalkErr {
		if missing, mErr := s.repo.MarkMissingLocalFiles(ctx, root, seen); mErr == nil {
			summary.MissingFiles = missing
		}
	}
	return summary, err
}

func (s *Scanner) extractEmbeddedArtwork(ctx context.Context, audioPath, trackID string) string {
	if s.artwork.Exists(trackID) {
		return "file://" + s.artwork.PathForKey(trackID)
	}
	cmd := exec.CommandContext(ctx, s.ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", audioPath,
		"-an", "-vcodec", "mjpeg", "-frames:v", "1", "-f", "image2pipe", "pipe:1",
	)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return ""
	}
	saved, err := s.artwork.Put(trackID, out)
	if err != nil {
		return ""
	}
	return "file://" + saved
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
			lowerTags := make(map[string]string, len(parsed.Format.Tags))
			for k, v := range parsed.Format.Tags {
				if v != "" {
					lowerTags[strings.ToLower(k)] = v
				}
			}
			if v := lowerTags["title"]; v != "" {
				title = v
			}
			if v := lowerTags["artist"]; v != "" {
				artist = v
			} else if v := lowerTags["album_artist"]; v != "" {
				artist = v
			}
			if v := lowerTags["album"]; v != "" {
				album = v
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
