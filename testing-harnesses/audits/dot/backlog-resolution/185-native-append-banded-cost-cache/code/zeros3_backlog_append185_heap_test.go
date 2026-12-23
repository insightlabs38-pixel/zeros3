package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"sync"
	"testing"
)

func TestBacklogAppend185Heap(t *testing.T) {
	var c appendStateCache
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var prev [32]byte
			for i := 0; i < 1024; i++ {
				id := sha256.Sum256([]byte(fmt.Sprintf("%d/%d", w, i)))
				if i > 0 {
					if st := c.get(prev); st == nil || st.sum != prev {
						t.Error("cache identity unexpectedly absent")
					}
				}
				st := &appendState{sum: id, size: int64(32<<10) + int64(i*1024)}
				c.put(st, prev)
				prev = id
			}
		}()
	}
	wg.Wait()
	c.mu.Lock()
	if len(c.q) != len(c.idx) || len(c.q) != 8 {
		t.Fatal("heap length", len(c.q), len(c.idx))
	}
	for i, e := range c.q {
		if e.index != i || c.idx[e.st.sum] != e {
			t.Fatal("heap map mismatch", i)
		}
		if i > 0 && c.q.Less(i, (i-1)/2) {
			t.Fatal("heap order", i)
		}
	}
	// Explicit age normalization preserves comparisons, not just arithmetic.
	c.age = math.MaxUint64 - 1024
	for i, e := range c.q {
		e.priority = c.age + uint64(i)
	}
	a := c.rank(64 << 10)
	if c.age != 0 || a != 64<<10 {
		t.Fatal("rank normalization")
	}
	for i, e := range c.q {
		if e.priority != uint64(i) {
			t.Fatal("relative rank", i)
		}
	}
	c.mu.Unlock()
}
