package compact

import (
	"errors"
	"sync"
)

// At most 32 handles and 4 MiB of index data are retained.
var bundles = newBundleCache(32)

type bundleCache struct {
	mu      sync.Mutex
	entries map[bundleKey]*entry
	limit   int
	clock   uint64
}

type entry struct {
	*bundle
	lastUsed uint64
	readers  sync.RWMutex
}

func newBundleCache(limit int) *bundleCache {
	return &bundleCache{limit: limit, entries: make(map[bundleKey]*entry)}
}

func (c *bundleCache) read(key bundleKey, q TileQuery, size int) ([]byte, error) {
	e, err := c.acquire(key)
	if err != nil {
		return nil, err
	}
	defer e.readers.RUnlock()
	return e.read(q, size)
}

// Acquire the entry's read lock while holding the cache lock. Eviction can
// then wait for in-flight reads without serializing tile reads on cache hits.
func (c *bundleCache) acquire(key bundleKey) (*entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[key]
	if e == nil {
		if len(c.entries) == c.limit {
			if err := c.evictOldest(); err != nil {
				return nil, err
			}
		}
		b, err := openBundle(key.path())
		if err != nil {
			return nil, err
		}
		e = &entry{bundle: b}
		c.entries[key] = e
	}
	c.clock++
	e.lastUsed = c.clock
	e.readers.RLock()
	return e, nil
}

func (c *bundleCache) evictOldest() error {
	var oldest bundleKey
	var oldestEntry *entry
	for key, e := range c.entries {
		if oldestEntry == nil || e.lastUsed < oldestEntry.lastUsed {
			oldest, oldestEntry = key, e
		}
	}
	return c.closeEntry(oldest)
}

func (c *bundleCache) closeEntry(key bundleKey) error {
	e := c.entries[key]
	delete(c.entries, key)
	e.readers.Lock()
	defer e.readers.Unlock()
	return e.file.Close()
}

// CloseBundles releases all cached files and indexes after active tile reads
// finish. Subsequent queries open files again. Call it before replacing cache
// files on disk or when finished using the package.
func CloseBundles() error {
	return bundles.close()
}

func (c *bundleCache) close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var err error
	for key := range c.entries {
		err = errors.Join(err, c.closeEntry(key))
	}
	return err
}
