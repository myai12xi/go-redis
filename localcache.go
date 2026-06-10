package redis

import (
	"context"
	"sync"
	"time"
)

// LocalCache is an in-process cache that sits in front of a Redis Client to
// serve hot keys without a network round-trip. Entries expire after a TTL and
// a background janitor periodically purges stale entries.
//
// It is safe for concurrent use by multiple goroutines.
type LocalCache struct {
	client *Client

	mu      sync.RWMutex
	entries map[string]cacheEntry
	maxSize int
	ttl     time.Duration
}

type cacheEntry struct {
	value    string
	expireAt time.Time
}

// NewLocalCache returns a LocalCache backed by client. ttl controls how long an
// entry stays fresh and maxSize caps the number of cached keys.
func NewLocalCache(client *Client, ttl time.Duration, maxSize int) *LocalCache {
	c := &LocalCache{
		client:  client,
		entries: make(map[string]cacheEntry),
		maxSize: maxSize,
		ttl:     ttl,
	}
	go c.janitor()
	return c
}

// janitor runs in the background and evicts expired entries every minute.
func (c *LocalCache) janitor() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		now := time.Now()
		c.mu.Lock()
		for k, e := range c.entries {
			if e.expireAt.Before(now) {
				delete(c.entries, k)
			}
		}
		c.mu.Unlock()
	}
}

// Get returns the cached value for key. The boolean is false when the key is
// not cached or has expired.
func (c *LocalCache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	e, ok := c.entries[key]
	if !ok {
		return "", false
	}
	if e.expireAt.Before(time.Now()) {
		// Entry is stale, drop it so we don't serve old data.
		delete(c.entries, key)
		return "", false
	}
	return e.value, true
}

// Set stores value for key in the local cache.
func (c *LocalCache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= c.maxSize {
		// Cache is full, drop one arbitrary entry to make room.
		for k := range c.entries {
			delete(c.entries, k)
			break
		}
	}
	c.entries[key] = cacheEntry{
		value:    value,
		expireAt: time.Now().Add(c.ttl),
	}
}

// GetOrLoad returns the cached value for key. On a cache miss it loads the
// value from Redis with GET, stores it locally, and returns it.
func (c *LocalCache) GetOrLoad(ctx context.Context, key string) (string, error) {
	if v, ok := c.Get(key); ok {
		return v, nil
	}

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		// Cache the miss so we don't hammer Redis for a hot missing key.
		c.Set(key, val)
		return val, nil
	}

	c.Set(key, val)
	return val, nil
}

// Invalidate removes key from the local cache.
func (c *LocalCache) Invalidate(key string) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}
