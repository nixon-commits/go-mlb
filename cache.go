package mlb

import (
	"container/list"
	"sync"
	"time"
)

// Cache provides a key-value store for HTTP response caching.
// Implementations must be safe for concurrent use.
type Cache interface {
	// Get retrieves a cached value by key. Returns the value and true if the
	// key exists and has not expired, or nil and false otherwise.
	Get(key string) ([]byte, bool)

	// Set stores a value under key with the given TTL. A TTL of zero means the
	// entry never expires.
	Set(key string, value []byte, ttl time.Duration)
}

// InMemoryCache is a thread-safe in-memory LRU cache with lazy TTL expiration.
// Entries are evicted in least-recently-used order when the cache reaches
// capacity, and expired entries are evicted lazily on access.
type InMemoryCache struct {
	mu         sync.Mutex
	maxEntries int
	items      map[string]*list.Element
	order      *list.List // front = most recently used
}

// cacheEntry holds the data stored in each list element.
type cacheEntry struct {
	key    string
	value  []byte
	expiry time.Time // zero value means no expiration
}

// NewInMemoryCache creates a new InMemoryCache with the given maximum number of
// entries. When capacity is reached, the least recently used entry is evicted.
func NewInMemoryCache(maxEntries int) *InMemoryCache {
	return &InMemoryCache{
		maxEntries: maxEntries,
		items:      make(map[string]*list.Element),
		order:      list.New(),
	}
}

// Get retrieves a cached value by key. If the entry has expired, it is lazily
// removed and a miss is returned. On a hit, the entry is moved to the front of
// the LRU list.
func (c *InMemoryCache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		return nil, false
	}

	entry := elem.Value.(*cacheEntry)

	// Lazy TTL expiration: evict if expired.
	if !entry.expiry.IsZero() && time.Now().After(entry.expiry) {
		c.order.Remove(elem)
		delete(c.items, key)
		return nil, false
	}

	// Move to front to mark as most recently used.
	c.order.MoveToFront(elem)
	return entry.value, true
}

// Set stores a value under key with the given TTL. If the key already exists,
// its value is updated and it is moved to the front of the LRU list. If the
// cache is at capacity and a new entry must be inserted, the least recently
// used entry is evicted. A TTL of zero means the entry never expires.
func (c *InMemoryCache) Set(key string, value []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expiry time.Time
	if ttl > 0 {
		expiry = time.Now().Add(ttl)
	}

	// Update existing entry.
	if elem, ok := c.items[key]; ok {
		entry := elem.Value.(*cacheEntry)
		entry.value = value
		entry.expiry = expiry
		c.order.MoveToFront(elem)
		return
	}

	// Evict least recently used entry if at capacity.
	if c.order.Len() >= c.maxEntries {
		oldest := c.order.Back()
		if oldest != nil {
			entry := oldest.Value.(*cacheEntry)
			c.order.Remove(oldest)
			delete(c.items, entry.key)
		}
	}

	// Insert new entry at front.
	entry := &cacheEntry{
		key:    key,
		value:  value,
		expiry: expiry,
	}
	elem := c.order.PushFront(entry)
	c.items[key] = elem
}
