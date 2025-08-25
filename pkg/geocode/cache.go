package geocode

import (
	"container/list"
	"fmt"
	"sync"
	"teslakit/pkg/types"
)

// CacheEntry represents a cached geocoding result
type CacheEntry struct {
	key      string
	location string
}

// LRUCache implements a thread-safe LRU cache for geocoding results
type LRUCache struct {
	capacity int
	cache    map[string]*list.Element
	list     *list.List
	mutex    sync.RWMutex
}

// CachedGeocoder wraps the geocoding function with LRU caching
type CachedGeocoder struct {
	config *types.Config
	cache  *LRUCache
}

// NewLRUCache creates a new LRU cache with the specified capacity
func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*list.Element),
		list:     list.New(),
	}
}

// NewCachedGeocoder creates a new cached geocoder with a 1000-entry LRU cache
func NewCachedGeocoder(config *types.Config) *CachedGeocoder {
	return &CachedGeocoder{
		config: config,
		cache:  NewLRUCache(1000),
	}
}

// Get retrieves a value from the cache
func (c *LRUCache) Get(key string) (string, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if elem, exists := c.cache[key]; exists {
		// Move to front (most recently used)
		c.list.MoveToFront(elem)
		return elem.Value.(*CacheEntry).location, true
	}
	return "", false
}

// Put adds or updates a value in the cache
func (c *LRUCache) Put(key, value string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if elem, exists := c.cache[key]; exists {
		// Update existing entry and move to front
		elem.Value.(*CacheEntry).location = value
		c.list.MoveToFront(elem)
		return
	}

	// Add new entry
	entry := &CacheEntry{key: key, location: value}
	elem := c.list.PushFront(entry)
	c.cache[key] = elem

	// Remove oldest entry if capacity exceeded
	if c.list.Len() > c.capacity {
		oldest := c.list.Back()
		if oldest != nil {
			c.list.Remove(oldest)
			delete(c.cache, oldest.Value.(*CacheEntry).key)
		}
	}
}

// generateCacheKey creates a cache key from lat/lon coordinates
// Rounds to 4 decimal places (~11m precision) to improve cache hit rate
func (cg *CachedGeocoder) generateCacheKey(lat, lon float64) string {
	return fmt.Sprintf("%.4f,%.4f", lat, lon)
}

// ReverseGeocode performs reverse geocoding with LRU caching
func (cg *CachedGeocoder) ReverseGeocode(lat, lon float64) (string, error) {
	// Generate cache key
	key := cg.generateCacheKey(lat, lon)

	// Check cache first
	if location, found := cg.cache.Get(key); found {
		return location, nil
	}

	// Cache miss - perform actual geocoding
	location, err := ReverseGeocode(cg.config, lat, lon)
	if err != nil {
		return "", err
	}

	// Store result in cache
	cg.cache.Put(key, location)
	return location, nil
}

// GetCacheStats returns cache statistics for monitoring
func (cg *CachedGeocoder) GetCacheStats() (size int, capacity int) {
	cg.cache.mutex.RLock()
	defer cg.cache.mutex.RUnlock()
	return cg.cache.list.Len(), cg.cache.capacity
}
