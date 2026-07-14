# ratelimiter

Small, dependency-free rate limiters for Go. Import the algorithm you need and
go — every limiter satisfies one common interface, so you can swap
implementations without touching call sites.

```
go get github.com/attriankit19/rate-limiter
```

## Layout

```
github.com/attriankit19/rate-limiter       # Limiter interface (the contract)
└── tokenbucket                            # token-bucket algorithm
    ├── LazyBucket    – on-demand refill (default)
    ├── EagerBucket   – background-ticker refill
    └── Manager       – one bucket per key (per user / IP / API key)
```

More algorithms (leaky bucket, sliding window, …) can be added as sibling
subpackages later; they will implement the same `Limiter` interface.

## The contract

```go
type Limiter interface {
    Allow() bool          // may one unit proceed now? consume 1 if so
    AllowN(n float64) bool // may n units proceed now? consume n if so
}
```

`AllowN` takes a cost so a single bucket can price operations differently — a
cheap call spends `1`, an expensive one spends `10`, an upload spends its byte
count. A non-positive `n` consumes nothing and returns `true`. Limiters that
expose their level implement `Inspector` (`Tokens() float64`); limiters that
hold background resources implement `Closer` (`Close() error`).

## Lazy vs. eager

Both enforce the same limit; they differ in *when* refill happens.

**LazyBucket** credits tokens on demand, computing how many accrued since the
last call. It runs no goroutines, costs nothing while idle, is precise to the
nanosecond, and needs no cleanup. This is the right default — and the only
sensible choice when you have many buckets (per user/IP).

```go
import "github.com/attriankit19/rate-limiter/tokenbucket"

// capacity 50, refill 10 tokens/sec
lb := tokenbucket.NewLazy(50, 10)

if lb.Allow() {
    // handle request
} else {
    // 429 Too Many Requests
}
```

**EagerBucket** refills from a background ticker on a fixed interval. It owns a
goroutine for its whole lifetime, so reserve it for a small, fixed set of
long-lived limiters — and always `Close()` it.

```go
eb := tokenbucket.NewEager(500, 100, tokenbucket.WithInterval(50*time.Millisecond))
defer eb.Close() // required — otherwise the goroutine leaks

eb.Allow()
```

Rule of thumb: reach for `NewLazy` unless you specifically want timer-driven
refills for a handful of global limiters.

## Per-user / per-IP limiting

`Manager` hands each key its own bucket, created on first use:

```go
// 20 tokens, 1/sec, per key
m := tokenbucket.NewLazyManager(20, 1)

func handle(w http.ResponseWriter, r *http.Request) {
    ip := clientIP(r)
    if !m.Allow(ip) {
        http.Error(w, "rate limited", http.StatusTooManyRequests)
        return
    }
    // ...
}
```

`m.Delete(key)` evicts an idle key (and closes it if needed) so the map does not
grow without bound. Pass your own factory to `NewManager` for full control over
what each key receives.

## Weighted requests

```go
lb.AllowN(1)                      // cheap endpoint
lb.AllowN(10)                     // expensive endpoint
lb.AllowN(float64(len(payload)))  // one token per byte
```

## Examples

- Runnable demo: `go run ./examples/demo` — burst/deny, refill, per-key, and
  weighted costs printed live.
- Godoc examples: see `tokenbucket/example_test.go`; run them with
  `go test -run Example -v ./tokenbucket/`. They also render on the package's
  pkg.go.dev page.

## Develop

```
gofmt -l .            # formatting (should print nothing)
go vet ./...          # static checks
go build ./...        # compile
go test -race ./...   # tests, race detector on
```

Tests use an injectable clock, so timing behaviour is verified deterministically
rather than with sleeps.
