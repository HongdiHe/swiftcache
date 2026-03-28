package lru

import (
	"container/list"
	"time"
)

// entryTTL extends entry with an expiration timestamp.
// Zero value of expireAt means "no expiry".
type entryTTL struct {
	key      string
	value    Value
	expireAt time.Time // zero = never expires
}

func (e *entryTTL) expired() bool {
	return !e.expireAt.IsZero() && time.Now().After(e.expireAt)
}

// CacheTTL is an LRU cache with optional per-entry TTL.
// Not safe for concurrent access — wrap with a mutex at the caller level.
type CacheTTL struct {
	maxBytes  int64
	nbytes    int64
	ll        *list.List
	cache     map[string]*list.Element
	OnEvicted func(key string, value Value)

	// metrics
	Hits   int64
	Misses int64
}

// NewTTL creates a CacheTTL. maxBytes=0 means unlimited capacity.
func NewTTL(maxBytes int64, onEvicted func(string, Value)) *CacheTTL {
	return &CacheTTL{
		maxBytes:  maxBytes,
		ll:        list.New(),
		cache:     make(map[string]*list.Element),
		OnEvicted: onEvicted,
	}
}

// Add inserts or updates key with no expiry.
func (c *CacheTTL) Add(key string, value Value) {
	c.AddWithTTL(key, value, 0)
}

// AddWithTTL inserts or updates key with an optional TTL.
// ttl=0 means the entry never expires.
func (c *CacheTTL) AddWithTTL(key string, value Value, ttl time.Duration) {
	var expireAt time.Time
	if ttl > 0 {
		expireAt = time.Now().Add(ttl)
	}

	if ele, ok := c.cache[key]; ok {
		c.ll.MoveToFront(ele)
		kv := ele.Value.(*entryTTL)
		c.nbytes += int64(value.Len()) - int64(kv.value.Len())
		kv.value    = value
		kv.expireAt = expireAt
	} else {
		ele := c.ll.PushFront(&entryTTL{key, value, expireAt})
		c.cache[key] = ele
		c.nbytes += int64(len(key)) + int64(value.Len())
	}

	for c.maxBytes != 0 && c.maxBytes < c.nbytes {
		c.removeOldest()
	}
}

// Get returns a value and whether the key was found and not expired.
func (c *CacheTTL) Get(key string) (Value, bool) {
	ele, ok := c.cache[key]
	if !ok {
		c.Misses++
		return nil, false
	}

	kv := ele.Value.(*entryTTL)

	// Lazy expiry check
	if kv.expired() {
		c.removeElement(ele)
		c.Misses++
		return nil, false
	}

	c.ll.MoveToFront(ele)
	c.Hits++
	return kv.value, true
}

// Delete removes a key explicitly.
func (c *CacheTTL) Delete(key string) {
	if ele, ok := c.cache[key]; ok {
		c.removeElement(ele)
	}
}

// Purge removes all expired entries. Call this periodically if needed.
func (c *CacheTTL) Purge() int {
	removed := 0
	for key, ele := range c.cache {
		kv := ele.Value.(*entryTTL)
		if kv.expired() {
			c.removeElement(ele)
			_ = key
			removed++
		}
	}
	return removed
}

// Len returns the number of entries (including not-yet-purged expired ones).
func (c *CacheTTL) Len() int { return c.ll.Len() }

// HitRate returns cache hit rate as a float in [0, 1].
func (c *CacheTTL) HitRate() float64 {
	total := c.Hits + c.Misses
	if total == 0 {
		return 0
	}
	return float64(c.Hits) / float64(total)
}

func (c *CacheTTL) removeOldest() {
	ele := c.ll.Back()
	if ele != nil {
		c.removeElement(ele)
	}
}

func (c *CacheTTL) removeElement(ele *list.Element) {
	c.ll.Remove(ele)
	kv := ele.Value.(*entryTTL)
	delete(c.cache, kv.key)
	c.nbytes -= int64(len(kv.key)) + int64(kv.value.Len())
	if c.OnEvicted != nil {
		c.OnEvicted(kv.key, kv.value)
	}
}
