package recommendations

import (
	"sync"
	"time"
)

type cacheEntry struct {
	recs      []ScoredRecommendation
	expiresAt time.Time
}

// Cache stores recent recommendation batches keyed by seed track ID to avoid
// redundant provider requests when the queue state settles.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	ttl     time.Duration
	maxSize int
}

// NewCache creates a bounded recommendation Cache.
func NewCache(ttl time.Duration, maxSize int) *Cache {
	if ttl <= 0 {
		ttl = 3 * time.Minute
	}
	if maxSize <= 0 {
		maxSize = 32
	}
	return &Cache{
		entries: make(map[string]cacheEntry),
		ttl:     ttl,
		maxSize: maxSize,
	}
}

// Get returns a copy of cached recommendations if present and unexpired.
func (c *Cache) Get(key string) ([]ScoredRecommendation, bool) {
	if c == nil || key == "" {
		return nil, false
	}
	c.mu.RLock()
	ent, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(ent.expiresAt) {
		return nil, false
	}
	out := make([]ScoredRecommendation, len(ent.recs))
	copy(out, ent.recs)
	return out, true
}

// Set caches recommendations for key, evicting expired or oldest entries if bounded.
func (c *Cache) Set(key string, recs []ScoredRecommendation) {
	if c == nil || key == "" || len(recs) == 0 {
		return
	}
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= c.maxSize {
		for k, v := range c.entries {
			if now.After(v.expiresAt) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= c.maxSize {
			for k := range c.entries {
				delete(c.entries, k)
				break
			}
		}
	}
	cp := make([]ScoredRecommendation, len(recs))
	copy(cp, recs)
	c.entries[key] = cacheEntry{
		recs:      cp,
		expiresAt: now.Add(c.ttl),
	}
}

// Invalidate removes a cached entry (for example after explicit user feedback).
func (c *Cache) InvalidateAll() {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.entries = make(map[string]cacheEntry)
	c.mu.Unlock()
}
