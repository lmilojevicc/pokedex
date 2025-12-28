package pokeapi

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	Val       []byte
}

type Cache struct {
	entires       map[string]cacheEntry
	validInterval time.Duration
	mut           *sync.Mutex
}

func NewCache(validInterval time.Duration) *Cache {
	c := &Cache{
		entires:       map[string]cacheEntry{},
		validInterval: validInterval,
		mut:           &sync.Mutex{},
	}

	go c.reapLoop()

	return c
}

func (c Cache) Add(key string, val []byte) {
	c.mut.Lock()
	defer c.mut.Unlock()
	c.entires[key] = cacheEntry{
		createdAt: time.Now(),
		Val:       val,
	}
}

func (c Cache) Get(key string) (cacheEntry, bool) {
	c.mut.Lock()
	defer c.mut.Unlock()

	val, ok := c.entires[key]
	if !ok {
		return cacheEntry{}, false
	}

	return val, true
}

func (c Cache) reapLoop() {
	ticker := time.NewTicker(c.validInterval)
	defer ticker.Stop()

	for {
		<-ticker.C

		c.mut.Lock()
		for key, entry := range c.entires {
			if time.Since(entry.createdAt) > c.validInterval {
				delete(c.entires, key)
			}
		}
		c.mut.Unlock()
	}
}
