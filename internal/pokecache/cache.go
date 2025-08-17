package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry
	mu    *sync.RWMutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		cache: make(map[string]cacheEntry),
		mu:    &sync.RWMutex{},
	}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	c.cache[key] = cacheEntry{val: val, createdAt: time.Now()}
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	// we remove the entries whose age is greater than interval
	ticker := time.NewTicker(interval)
	for {
		<-ticker.C
		for key, entry := range c.cache {
			c.mu.Lock()
			if time.Since(entry.createdAt) > interval {
				fmt.Println("CLEANING THE CACHE", key)
				delete(c.cache, key)
			}
			c.mu.Unlock()
		}
	}
}
