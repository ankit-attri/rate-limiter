// Command demo shows the rate limiter working live.
//
//	go run ./examples/demo
package main

import (
	"fmt"
	"time"

	"github.com/attriankit19/rate-limiter/tokenbucket"
)

func main() {
	fmt.Println("== Burst then refill (capacity 5, 2 tokens/sec) ==")
	lb := tokenbucket.NewLazy(5, 2)

	// Capacity is 5, so the first 5 back-to-back requests pass, the rest fail.
	for i := 1; i <= 8; i++ {
		fmt.Printf("req %d: %v\n", i, verdict(lb.Allow()))
	}

	// Wait 1 second: at 2 tokens/sec, ~2 tokens come back.
	fmt.Println("...waiting 1s for refill...")
	time.Sleep(1 * time.Second)
	for i := 1; i <= 3; i++ {
		fmt.Printf("after wait, req %d: %v\n", i, verdict(lb.Allow()))
	}

	fmt.Println("\n== Per-key limiting (2 tokens each, no refill) ==")
	m := tokenbucket.NewLazyManager(2, 0)
	for _, key := range []string{"alice", "alice", "alice", "bob"} {
		fmt.Printf("%-6s: %v\n", key, verdict(m.Allow(key)))
	}

	fmt.Println("\n== Weighted cost (capacity 10) ==")
	w := tokenbucket.NewLazy(10, 0)
	fmt.Printf("AllowN(7)  -> %v (10 -> 3 tokens)\n", verdict(w.AllowN(7)))
	fmt.Printf("AllowN(7)  -> %v (only 3 left)\n", verdict(w.AllowN(7)))
	fmt.Printf("AllowN(3)  -> %v (exactly 3)\n", verdict(w.AllowN(3)))
}

func verdict(ok bool) string {
	if ok {
		return "ALLOWED"
	}
	return "denied"
}
