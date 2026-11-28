package ratelimit

import (
	"testing"
	"time"
)

func newTest(n int, window time.Duration) (*Budget, *time.Time) {
	t := time.Unix(0, 0)
	b := New(n, window)
	b.now = func() time.Time { return t }
	return b, &t
}

func TestAllowsUpToBudgetThenRefuses(t *testing.T) {
	b, _ := newTest(2, time.Hour)
	if !b.Allow("k") || !b.Allow("k") {
		t.Fatal("refused within budget")
	}
	if b.Allow("k") {
		t.Fatal("allowed past budget")
	}
}

func TestWindowResets(t *testing.T) {
	b, now := newTest(1, time.Hour)
	b.Allow("k")
	*now = now.Add(time.Hour)
	if !b.Allow("k") {
		t.Fatal("refused after the window passed")
	}
}

func TestKeysAreIndependent(t *testing.T) {
	b, _ := newTest(1, time.Hour)
	b.Allow("a")
	if !b.Allow("b") {
		t.Fatal("one key's budget limited another")
	}
}

// TestRefusalsDoNotCount: retrying while limited must not extend the limit.
func TestRefusalsDoNotCount(t *testing.T) {
	b, now := newTest(1, time.Hour)
	b.Allow("k")
	*now = now.Add(30 * time.Minute)
	b.Allow("k") // refused
	*now = now.Add(30 * time.Minute)
	if !b.Allow("k") {
		t.Fatal("a refused attempt pushed the window back")
	}
}
