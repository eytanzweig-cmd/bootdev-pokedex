package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mut     *sync.Mutex
	storage map[string]cacheEntry
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mut.Lock()
		defer c.mut.Unlock()
		for k, v := range c.storage {
			if time.Now().After((v.createdAt.Add(interval))) {
				delete(c.storage, k)
			}
		}
	}
}

func NewCache(interval time.Duration) Cache {
	newCache := Cache{mut: &sync.Mutex{}, storage: make(map[string]cacheEntry, 0)}
	go newCache.reapLoop(interval)
	return newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mut.Lock()
	defer c.mut.Unlock()

	c.storage[key] = cacheEntry{time.Now(), val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mut.Lock()
	defer c.mut.Unlock()

	result, ok := c.storage[key]
	return result.val, ok
}
