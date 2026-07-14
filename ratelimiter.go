// Package ratelimiter defines the common contract shared by every rate-limiter
// implementation in this module.
//
// Concrete algorithms live in subpackages (for example
// github.com/attriankit19/rate-limiter/tokenbucket). Each algorithm may offer
// several variants — the token bucket ships both a lazy (on-demand refill) and
// an eager (background ticker) implementation — but all of them satisfy the
// Limiter interface defined here, so callers can depend on the interface and
// swap implementations freely.
package ratelimiter

// Limiter is the minimal contract every rate limiter satisfies.
//
// Implementations must be safe for concurrent use by multiple goroutines.
type Limiter interface {
	// Allow reports whether a single unit of work may proceed right now,
	// consuming one token if so. It is shorthand for AllowN(1).
	Allow() bool

	// AllowN reports whether n units of work may proceed right now,
	// consuming n tokens if so. It returns false without consuming anything
	// when fewer than n tokens are available. A non-positive n consumes
	// nothing and returns true.
	AllowN(n float64) bool
}

// Inspector is an optional interface implemented by limiters that can report
// their current available capacity. Callers can type-assert a Limiter to
// Inspector for metrics or debugging.
type Inspector interface {
	// Tokens returns the number of tokens currently available. The value is a
	// snapshot and may be stale the moment it is returned.
	Tokens() float64
}

// Closer is an optional interface implemented by limiters that hold background
// resources (goroutines, tickers) and must be released when no longer needed.
// Lazy implementations do not implement Closer; eager ones do.
type Closer interface {
	// Close releases any background resources held by the limiter. It is safe
	// to call multiple times.
	Close() error
}
