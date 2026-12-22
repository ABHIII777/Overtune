package library

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

// ArtworkCache manages disk-backed cached album/track artwork independent of audio cache.
type ArtworkCache struct {
	dir string
}

func NewArtworkCache(dir string) (*ArtworkCache, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &ArtworkCache{dir: dir}, nil
}

func (c *ArtworkCache) PathForKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(c.dir, hex.EncodeToString(sum[:16])+".jpg")
}

func (c *ArtworkCache) Exists(key string) bool {
	info, err := os.Stat(c.PathForKey(key))
	return err == nil && !info.IsDir() && info.Size() > 0
}

func (c *ArtworkCache) Put(key string, data []byte) (string, error) {
	p := c.PathForKey(key)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return "", err
	}
	return p, nil
}

func (c *ArtworkCache) Get(key string) ([]byte, bool) {
	p := c.PathForKey(key)
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return b, true
}

func (c *ArtworkCache) Clear() error {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			_ = os.Remove(filepath.Join(c.dir, e.Name()))
		}
	}
	return nil
}
