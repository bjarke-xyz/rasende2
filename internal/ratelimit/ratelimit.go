// Package ratelimit bounds how often a key may do something: a fixed window of
// n events per key. It guards the LLM-backed generators, where the point is to
// cap spend, not to be fair to bursty clients — so the simplest counter that
// holds the bound is enough. State is process-local and lost on restart.
package ratelimit

import (
	"sync"
	"time"
)

// Budget allows n events per window for each key. Safe for concurrent use.
type Budget struct {
	mu        sync.Mutex
	n         int
	window    time.Duration
	buckets   map[string]*bucket
	now       func() time.Time // injectable clock (tests)
	nextSweep time.Time
}

type bucket struct {
	start time.Time
	count int
}

// New builds a Budget of n events per window per key.
func New(n int, window time.Duration) *Budget {
	return &Budget{n: n, window: window, buckets: map[string]*bucket{}, now: time.Now}
}

// Allow records an event for key and reports whether it fits the budget. A
// refused event is not counted, so a client that keeps retrying does not push
// its own window back.
func (b *Budget) Allow(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	b.sweep(now)

	bk := b.buckets[key]
	if bk == nil || now.Sub(bk.start) >= b.window {
		bk = &bucket{start: now}
		b.buckets[key] = bk
	}
	if bk.count >= b.n {
		return false
	}
	bk.count++
	return true
}

// sweep drops expired buckets, at most once per window, so a spray of distinct
// keys cannot grow the map without bound. Caller holds b.mu.
func (b *Budget) sweep(now time.Time) {
	if now.Before(b.nextSweep) {
		return
	}
	b.nextSweep = now.Add(b.window)
	for k, bk := range b.buckets {
		if now.Sub(bk.start) >= b.window {
			delete(b.buckets, k)
		}
	}
}
