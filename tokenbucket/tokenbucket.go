// Package tokenbucket implements the token-bucket rate-limiting algorithm.
//
// A bucket holds up to a fixed capacity of tokens and refills at a steady rate.
// Each request draws tokens from the bucket; if enough are present the request
// is allowed and the tokens are consumed, otherwise it is denied. Tokens
// regenerate over time, which lets the bucket absorb short bursts (up to its
// capacity) while enforcing a long-run average rate.
//
// Two implementations are provided:
//
//   - LazyBucket refills on demand: it computes how many tokens have accrued
//     since the last access whenever a request arrives. It runs no background
//     goroutines, costs nothing while idle, and is the right default —
//     especially when you create many buckets (for example one per user).
//
//   - EagerBucket refills from a background ticker on a fixed interval. It suits
//     a small, fixed set of long-lived buckets and must be closed to release
//     its goroutine.
//
// Both satisfy github.com/attriankit19/rate-limiter.Limiter and are safe for
// concurrent use.
package tokenbucket

import "time"

// clock abstracts time so tests can supply a deterministic source. Production
// code uses realClock, which is backed by time.Now and therefore carries a
// monotonic reading — durations stay correct across wall-clock adjustments.
type clock interface {
	now() time.Time
}

type realClock struct{}

func (realClock) now() time.Time { return time.Now() }
