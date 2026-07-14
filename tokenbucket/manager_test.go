package tokenbucket

import "testing"

func TestManager_KeysAreIndependent(t *testing.T) {
	m := NewLazyManager(2, 0) // 2 tokens, no refill

	// Drain key "a".
	if !m.Allow("a") || !m.Allow("a") {
		t.Fatal("first two requests for a should pass")
	}
	if m.Allow("a") {
		t.Fatal("third request for a should be denied")
	}
	// Key "b" has its own budget, untouched.
	if !m.Allow("b") || !m.Allow("b") {
		t.Fatal("b should have its own full budget")
	}
}

func TestManager_LenAndDelete(t *testing.T) {
	m := NewLazyManager(5, 1)
	m.Allow("x")
	m.Allow("y")
	if got := m.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
	m.Delete("x")
	if got := m.Len(); got != 1 {
		t.Fatalf("Len() after delete = %d, want 1", got)
	}
}

func TestManager_GetReturnsSameBucket(t *testing.T) {
	m := NewLazyManager(5, 1)
	if m.Get("k") != m.Get("k") {
		t.Fatal("Get returned different buckets for the same key")
	}
	if got := m.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
}
