package tokenbucket

import (
	"sync"

	ratelimiter "github.com/attriankit19/rate-limiter"
)

// Manager keeps one limiter per key, creating buckets lazily on first use. It
// is the idiomatic way to rate-limit per user, per IP, or per API key: instead
// of a single shared bucket, each distinct key gets its own independent budget.
//
// The factory decides what kind of limiter each key receives. Prefer a lazy
// factory (see NewLazyManager): lazy buckets cost nothing while idle, so a
// Manager can hold thousands of them cheaply. An eager factory would spawn one
// background goroutine per key — rarely what you want.
//
// Manager is safe for concurrent use.
type Manager struct {
	mu      sync.RWMutex
	factory func() ratelimiter.Limiter
	buckets map[string]ratelimiter.Limiter
}

// NewManager returns a Manager that builds each key's limiter with factory.
// The factory is called at most once per key and must be safe to call
// concurrently.
func NewManager(factory func() ratelimiter.Limiter) *Manager {
	if factory == nil {
		panic("tokenbucket: factory must not be nil")
	}
	return &Manager{
		factory: factory,
		buckets: make(map[string]ratelimiter.Limiter),
	}
}

// NewLazyManager is a convenience constructor: every key gets a LazyBucket with
// the given capacity and refill rate.
func NewLazyManager(maxTokens, refillRate float64) *Manager {
	return NewManager(func() ratelimiter.Limiter {
		return NewLazy(maxTokens, refillRate)
	})
}

// Get returns the limiter for key, creating it on first access.
func (m *Manager) Get(key string) ratelimiter.Limiter {
	m.mu.RLock()
	b, ok := m.buckets[key]
	m.mu.RUnlock()
	if ok {
		return b
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	// Re-check: another goroutine may have created it between the RUnlock and
	// the Lock above.
	if b, ok = m.buckets[key]; ok {
		return b
	}
	b = m.factory()
	m.buckets[key] = b
	return b
}

// Allow reports whether one token is available for key, consuming it if so.
func (m *Manager) Allow(key string) bool { return m.Get(key).Allow() }

// AllowN reports whether n tokens are available for key, consuming them if so.
func (m *Manager) AllowN(key string, n float64) bool { return m.Get(key).AllowN(n) }

// Len returns the number of keys currently tracked.
func (m *Manager) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.buckets)
}

// Delete removes key's limiter, closing it first if it holds background
// resources (that is, if it implements ratelimiter.Closer). Use this to evict
// keys that have gone idle and keep the map from growing without bound.
func (m *Manager) Delete(key string) {
	m.mu.Lock()
	b, ok := m.buckets[key]
	delete(m.buckets, key)
	m.mu.Unlock()
	if ok {
		if c, isCloser := b.(ratelimiter.Closer); isCloser {
			_ = c.Close()
		}
	}
}

// Close removes every key, closing any limiters that hold background resources.
// After Close the Manager may still be reused; new keys will be created on
// demand.
func (m *Manager) Close() error {
	m.mu.Lock()
	old := m.buckets
	m.buckets = make(map[string]ratelimiter.Limiter)
	m.mu.Unlock()
	for _, b := range old {
		if c, ok := b.(ratelimiter.Closer); ok {
			_ = c.Close()
		}
	}
	return nil
}
