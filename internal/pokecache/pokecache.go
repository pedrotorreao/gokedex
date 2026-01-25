package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	locations map[string]cacheEntry
	mu        *sync.Mutex
	interval  time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		locations: make(map[string]cacheEntry),
		mu:        &sync.Mutex{},
		interval:  interval,
	}
	go c.reapLoop()
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.locations[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.locations[key]
	if !ok {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mu.Lock()
		for key, entry := range c.locations {
			if time.Since(entry.createdAt) > c.interval {
				delete(c.locations, key)
			}
		}
		c.mu.Unlock()
	}
}
