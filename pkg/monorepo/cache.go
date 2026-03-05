package monorepo

import (
	"fmt"
	"sync"
)

// CachedStrategy wraps any Strategy and caches results keyed by (status, typeHint).
// It is safe for concurrent use.
type CachedStrategy struct {
	inner Strategy
	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	projects []string
	err      error
}

// NewCachedStrategy wraps the given strategy with a thread-safe cache.
func NewCachedStrategy(s Strategy) *CachedStrategy {
	return &CachedStrategy{
		inner: s,
		cache: make(map[string]cacheEntry),
	}
}

func (c *CachedStrategy) GetProjects(status ProjectStatus, opts Options) ([]string, error) {
	key := fmt.Sprintf("%s/%s", status, opts.TypeHint)

	c.mu.Lock()
	if entry, ok := c.cache[key]; ok {
		c.mu.Unlock()
		return entry.projects, entry.err
	}
	c.mu.Unlock()

	projects, err := c.inner.GetProjects(status, opts)

	c.mu.Lock()
	c.cache[key] = cacheEntry{projects: projects, err: err}
	c.mu.Unlock()

	return projects, err
}
