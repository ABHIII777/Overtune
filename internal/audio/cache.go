package audio

import (
	"container/list"
	"sync"
)

const (
	defaultAudioCacheMaxBytes  = 64 * 1024 * 1024 // 64 MB total cap
	defaultAudioCacheMaxItemSz = 16 * 1024 * 1024 // 16 MB per track cap
)

type cacheEntry struct {
	key  string
	data []byte
	elem *list.Element
}

// EncodedAudioCache is a bounded, thread-safe LRU cache for encoded audio bytes,
// keyed by stable logical track+quality identifiers (never temporary URLs).
type EncodedAudioCache struct {
	mu       sync.Mutex
	maxBytes int
	curBytes int
	items    map[string]*cacheEntry
	lru      *list.List // front = most recently used
}

// NewEncodedAudioCache creates a bounded LRU cache with the given byte budget.
func NewEncodedAudioCache(maxBytes int) *EncodedAudioCache {
	if maxBytes <= 0 {
		maxBytes = defaultAudioCacheMaxBytes
	}
	return &EncodedAudioCache{
		maxBytes: maxBytes,
		items:    make(map[string]*cacheEntry),
		lru:      list.New(),
	}
}

// Get returns cached encoded audio bytes if present, promoting the entry in LRU order.
func (c *EncodedAudioCache) Get(key string) ([]byte, bool) {
	if c == nil || key == "" {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	ent, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.lru.MoveToFront(ent.elem)
	return ent.data, true
}

// Put stores encoded audio bytes under key, evicting least-recently-used entries if needed.
func (c *EncodedAudioCache) Put(key string, data []byte) {
	if c == nil || key == "" || len(data) == 0 || len(data) > defaultAudioCacheMaxItemSz || len(data) > c.maxBytes {
		return
	}
	cp := make([]byte, len(data))
	copy(cp, data)

	c.mu.Lock()
	defer c.mu.Unlock()

	if existing, ok := c.items[key]; ok {
		c.curBytes -= len(existing.data)
		existing.data = cp
		c.curBytes += len(cp)
		c.lru.MoveToFront(existing.elem)
	} else {
		elem := c.lru.PushFront(key)
		c.items[key] = &cacheEntry{key: key, data: cp, elem: elem}
		c.curBytes += len(cp)
	}

	for c.curBytes > c.maxBytes && c.lru.Len() > 0 {
		back := c.lru.Back()
		if back == nil {
			break
		}
		k := back.Value.(string)
		if victim, ok := c.items[k]; ok {
			c.curBytes -= len(victim.data)
			delete(c.items, k)
		}
		c.lru.Remove(back)
	}
}

// Stats returns current occupied bytes and entry count.
func (c *EncodedAudioCache) Stats() (bytesUsed int, entries int) {
	if c == nil {
		return 0, 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.curBytes, len(c.items)
}
