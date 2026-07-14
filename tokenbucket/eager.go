package tokenbucket

import (
	"math"
	"sync"
	"time"
)

// DefaultInterval is the refill tick interval used by EagerBucket when no
// WithInterval option is supplied. Finer intervals give smoother refills at the
// cost of more frequent wakeups.
const DefaultInterval = 100 * time.Millisecond

// EagerBucket is a token bucket refilled by a background goroutine on a fixed
// interval, rather than on demand.
//
// Unlike LazyBucket it owns a live goroutine and ticker for its entire
// lifetime, so it is best reserved for a small, fixed set of long-lived buckets
// (for example a handful of global or per-service limiters). Every EagerBucket
// MUST be released with Close when no longer needed, or its goroutine leaks.
//
// It is safe for concurrent use. The zero value is not usable; construct one
// with NewEager.
type EagerBucket struct {
	mu      sync.Mutex
	tokens  float64 // guarded by mu
	max     float64
	perTick float64 // tokens added on each tick

	interval time.Duration
	stopOnce sync.Once
	stop     chan struct{}
	done     chan struct{}
}

// Option configures an EagerBucket.
type Option func(*EagerBucket)

// WithInterval sets the refill tick interval. It panics if d <= 0.
func WithInterval(d time.Duration) Option {
	return func(b *EagerBucket) {
		if d <= 0 {
			panic("tokenbucket: interval must be > 0")
		}
		b.interval = d
	}
}

// NewEager returns a started EagerBucket with the given capacity (maxTokens)
// and refill rate (refillRate, in tokens per second). The bucket starts full
// and immediately begins refilling in the background.
//
// It panics if maxTokens <= 0 or refillRate < 0. Remember to call Close.
func NewEager(maxTokens, refillRate float64, opts ...Option) *EagerBucket {
	b := newEager(maxTokens, refillRate, opts...)
	b.start()
	return b
}

// newEager builds the bucket without starting the background loop, so tests can
// drive ticks deterministically via tick().
func newEager(maxTokens, refillRate float64, opts ...Option) *EagerBucket {
	if maxTokens <= 0 {
		panic("tokenbucket: maxTokens must be > 0")
	}
	if refillRate < 0 {
		panic("tokenbucket: refillRate must be >= 0")
	}
	b := &EagerBucket{
		tokens:   maxTokens,
		max:      maxTokens,
		interval: DefaultInterval,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
	for _, opt := range opts {
		opt(b)
	}
	b.perTick = refillRate * b.interval.Seconds()
	return b
}

func (b *EagerBucket) start() {
	ticker := time.NewTicker(b.interval)
	go func() {
		defer close(b.done)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				b.tick()
			case <-b.stop:
				return
			}
		}
	}()
}

// tick credits one interval's worth of tokens, capped at capacity.
func (b *EagerBucket) tick() {
	b.mu.Lock()
	b.tokens = math.Min(b.tokens+b.perTick, b.max)
	b.mu.Unlock()
}

// Allow reports whether one token is available, consuming it if so.
func (b *EagerBucket) Allow() bool { return b.AllowN(1) }

// AllowN reports whether n tokens are available, consuming them if so.
// A non-positive n consumes nothing and returns true.
func (b *EagerBucket) AllowN(n float64) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if n <= b.tokens {
		b.tokens -= n
		return true
	}
	return false
}

// Tokens returns the number of tokens currently available. The value is a
// snapshot.
func (b *EagerBucket) Tokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens
}

// Close stops the background refill goroutine and releases the ticker. It is
// safe to call multiple times and always returns nil.
func (b *EagerBucket) Close() error {
	b.stopOnce.Do(func() {
		close(b.stop)
		<-b.done
	})
	return nil
}
