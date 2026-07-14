package tokenbucket

import (
	"sync"
	"testing"
	"time"
)

// fakeClock is a deterministic clock for tests.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{t: time.Unix(0, 0)} }

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func TestLazy_StartsFull(t *testing.T) {
	b := newLazy(10, 1, newFakeClock())
	if got := b.Tokens(); got != 10 {
		t.Fatalf("Tokens() = %v, want 10", got)
	}
}

func TestLazy_DrainThenDeny(t *testing.T) {
	b := newLazy(3, 1, newFakeClock())
	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("request %d denied, want allowed", i)
		}
	}
	if b.Allow() {
		t.Fatal("4th request allowed, want denied")
	}
}

func TestLazy_RefillsOverTime(t *testing.T) {
	c := newFakeClock()
	b := newLazy(10, 2, c) // 2 tokens/sec
	for i := 0; i < 10; i++ {
		b.Allow()
	}
	if b.Allow() {
		t.Fatal("request allowed while empty")
	}
	c.advance(2 * time.Second) // +4 tokens
	if got := b.Tokens(); got != 4 {
		t.Fatalf("Tokens() = %v, want 4", got)
	}
}

func TestLazy_RefillCapsAtMax(t *testing.T) {
	c := newFakeClock()
	b := newLazy(5, 100, c)
	b.AllowN(5)
	c.advance(time.Hour) // would add far more than capacity
	if got := b.Tokens(); got != 5 {
		t.Fatalf("Tokens() = %v, want capped at 5", got)
	}
}

func TestLazy_AllowN_Weighted(t *testing.T) {
	b := newLazy(10, 1, newFakeClock())
	if !b.AllowN(7) {
		t.Fatal("AllowN(7) denied with 10 tokens")
	}
	if b.AllowN(7) {
		t.Fatal("AllowN(7) allowed with 3 tokens")
	}
	if !b.AllowN(3) {
		t.Fatal("AllowN(3) denied with 3 tokens")
	}
}

func TestLazy_NonPositiveN_NoOp(t *testing.T) {
	b := newLazy(5, 1, newFakeClock())
	if !b.AllowN(0) || !b.AllowN(-3) {
		t.Fatal("non-positive n should return true")
	}
	if got := b.Tokens(); got != 5 {
		t.Fatalf("Tokens() = %v, want 5 (nothing consumed)", got)
	}
}

// TestLazy_Concurrent freezes the clock so no tokens accrue, then hammers the
// bucket from many goroutines. Exactly capacity requests must succeed, which
// only holds if the critical section is correctly locked. Run with -race.
func TestLazy_Concurrent(t *testing.T) {
	const capacity = 200
	const goroutines = 2000
	b := newLazy(capacity, 0, newFakeClock())

	var allowed int64
	var wg sync.WaitGroup
	var mu sync.Mutex
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			if b.Allow() {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if allowed != capacity {
		t.Fatalf("allowed = %d, want exactly %d", allowed, capacity)
	}
}
