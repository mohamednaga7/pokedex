package pokecache

import "time"

type Cache struct {
	Entries      map[string]cacheEntry
	reapInterval time.Duration
}

type cacheEntry struct {
	CreatedAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		Entries:      make(map[string]cacheEntry),
		reapInterval: interval,
	}

	go cache.reapLoop()

	return cache
}

func (c *Cache) Add(key string, value []byte) {
	c.Entries[key] = cacheEntry{
		CreatedAt: time.Now(),
		val:       value,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	entry, ok := c.Entries[key]
	if !ok {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.reapInterval)

	defer ticker.Stop()

	for range ticker.C {
		c.reapEntries()
	}
}

func (c *Cache) reapEntries() {
	for key, entry := range c.Entries {
		if time.Since(entry.CreatedAt) > c.reapInterval {
			delete(c.Entries, key)
		}
	}
}
