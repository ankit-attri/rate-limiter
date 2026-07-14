package tokenbucket

import (
	"math"
	"testing"
	"time"
)

func approxEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestEager_StartsFull(t *testing.T) {
	b := newEager(10, 1) // not started; no goroutine
	if got := b.Tokens(); got != 10 {
		t.Fatalf("Tokens() = %v, want 10", got)
	}
}

func TestEager_TickRefills(t *testing.T) {
	// 1 token/sec at a 1s interval => exactly 1 token per tick.
	b := newEager(10, 1, WithInterval(time.Second))
	if !approxEqual(b.perTick, 1) {
		t.Fatalf("perTick = %v, want 1", b.perTick)
	}
	b.AllowN(10) // drain
	if b.Allow() {
		t.Fatal("allowed while empty")
	}
	b.tick()
	b.tick() // +2 tokens
	if got := b.Tokens(); !approxEqual(got, 2) {
		t.Fatalf("Tokens() = %v, want 2", got)
	}
}

func TestEager_TickCapsAtMax(t *testing.T) {
	b := newEager(3, 100, WithInterval(time.Second)) // perTick = 100
	b.tick()
	if got := b.Tokens(); got != 3 {
		t.Fatalf("Tokens() = %v, want capped at 3", got)
	}
}

func TestEager_PerTickFromInterval(t *testing.T) {
	// 20 tokens/sec at 50ms => ~1 token per tick.
	b := newEager(100, 20, WithInterval(50*time.Millisecond))
	if !approxEqual(b.perTick, 1) {
		t.Fatalf("perTick = %v, want ~1", b.perTick)
	}
}

// TestEager_BackgroundRefill exercises the real ticker path end to end.
func TestEager_BackgroundRefill(t *testing.T) {
	b := NewEager(100, 1000, WithInterval(10*time.Millisecond))
	defer b.Close()
	b.AllowN(100) // drain
	// 1000 tok/s should refill within a few ticks.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if b.Tokens() > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("bucket never refilled from background ticker")
}

func TestEager_CloseIdempotent(t *testing.T) {
	b := NewEager(10, 1)
	if err := b.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := b.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
