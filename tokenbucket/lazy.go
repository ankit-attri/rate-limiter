package tokenbucket

import (
	"math"
	"sync"
	"time"
)

// LazyBucket is a token bucket that refills on demand.
//
// It holds no background resources: each call to AllowN first credits the
// tokens that have accrued since the previous call, then decides. Because an
// idle bucket costs nothing, LazyBucket scales cleanly to large numbers of
// buckets (see Manager). It is safe for concurrent use.
//
// The zero value is not usable; construct one with NewLazy.
type LazyBucket struct {
	mu     sync.Mutex
	tokens float64   // current tokens; guarded by mu
	max    float64   // capacity
	rate   float64   // tokens added per second
	last   time.Time // time of last refill; guarded by mu
	clock  clock
}

// NewLazy returns a LazyBucket with the given capacity (maxTokens) and refill
// rate (refillRate, in tokens per second). The bucket starts full.
//
// It panics if maxTokens <= 0 or refillRate < 0.
func NewLazy(maxTokens, refillRate float64) *LazyBucket {
	return newLazy(maxTokens, refillRate, realClock{})
}

func newLazy(maxTokens, refillRate float64, c clock) *LazyBucket {
	if maxTokens <= 0 {
		panic("tokenbucket: maxTokens must be > 0")
	}
	if refillRate < 0 {
		panic("tokenbucket: refillRate must be >= 0")
	}
	return &LazyBucket{
		tokens: maxTokens,
		max:    maxTokens,
		rate:   refillRate,
		last:   c.now(),
		clock:  c,
	}
}

// refill credits tokens accrued since the last refill. Caller must hold mu.
func (b *LazyBucket) refill() {
	now := b.clock.now()
	elapsed := now.Sub(b.last).Seconds()
	if elapsed <= 0 {
		// Clock did not advance (or moved backwards); nothing to add, but keep
		// last monotonic so a later forward step measures from here.
		b.last = now
		return
	}
	b.tokens = math.Min(b.tokens+b.rate*elapsed, b.max)
	b.last = now
}

// Allow reports whether one token is available, consuming it if so.
func (b *LazyBucket) Allow() bool { return b.AllowN(1) }

// AllowN reports whether n tokens are available, consuming them if so.
// A non-positive n consumes nothing and returns true.
func (b *LazyBucket) AllowN(n float64) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if n <= b.tokens {
		b.tokens -= n
		return true
	}
	return false
}

// Tokens returns the number of tokens currently available, after crediting any
// that have accrued. The value is a snapshot.
func (b *LazyBucket) Tokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	return b.tokens
}
