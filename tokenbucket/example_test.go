package tokenbucket_test

import (
	"fmt"
	"time"

	"github.com/attriankit19/rate-limiter/tokenbucket"
)

// ExampleLazyBucket shows the default, on-demand limiter: capacity 3 means the
// first three back-to-back requests pass and the fourth is denied. (At 1
// token/sec, the microseconds these calls take refill effectively nothing.)
func ExampleLazyBucket() {
	lb := tokenbucket.NewLazy(3, 1) // capacity 3, refill 1/sec

	for i := 1; i <= 4; i++ {
		fmt.Printf("request %d: %v\n", i, lb.Allow())
	}
	// Output:
	// request 1: true
	// request 2: true
	// request 3: true
	// request 4: false
}

// ExampleEagerBucket shows the background-ticker limiter. A one-minute interval
// keeps the example deterministic (no tick fires during it). Note the required
// Close to release the refill goroutine.
func ExampleEagerBucket() {
	eb := tokenbucket.NewEager(2, 10, tokenbucket.WithInterval(time.Minute))
	defer eb.Close() // required: otherwise the background goroutine leaks

	fmt.Println(eb.Allow()) // 2 -> 1
	fmt.Println(eb.Allow()) // 1 -> 0
	fmt.Println(eb.Allow()) // empty
	// Output:
	// true
	// true
	// false
}

// ExampleManager shows per-key limiting: each key gets its own independent
// budget, so draining alice does not affect bob.
func ExampleManager() {
	m := tokenbucket.NewLazyManager(1, 0) // 1 token per key, no refill

	fmt.Println("alice:", m.Allow("alice"))
	fmt.Println("alice:", m.Allow("alice"))
	fmt.Println("bob:  ", m.Allow("bob"))
	// Output:
	// alice: true
	// alice: false
	// bob:   true
}

// ExampleLazyBucket_weighted shows charging different costs against one bucket
// with AllowN.
func ExampleLazyBucket_weighted() {
	lb := tokenbucket.NewLazy(10, 0) // capacity 10, no refill

	fmt.Println(lb.AllowN(7)) // 10 -> 3
	fmt.Println(lb.AllowN(7)) // only 3 left -> denied
	fmt.Println(lb.AllowN(3)) // exactly 3 -> ok
	// Output:
	// true
	// false
	// true
}
