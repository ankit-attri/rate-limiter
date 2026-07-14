package tokenbucket

import ratelimiter "github.com/attriankit19/rate-limiter"

// Compile-time assertions that the bucket types satisfy the module's interfaces.
var (
	_ ratelimiter.Limiter   = (*LazyBucket)(nil)
	_ ratelimiter.Limiter   = (*EagerBucket)(nil)
	_ ratelimiter.Inspector = (*LazyBucket)(nil)
	_ ratelimiter.Inspector = (*EagerBucket)(nil)
	_ ratelimiter.Closer    = (*EagerBucket)(nil)
)
