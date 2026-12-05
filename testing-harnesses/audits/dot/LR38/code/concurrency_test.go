package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

// Force true same-content in-flight sharing and concurrent, tightly bounded eviction.
// The phase captures deliberately count rather than assume joins occurred.
func TestLR38CompactConcurrency(t *testing.T) {
	type row struct {
		n            int
		sha          [32]byte
		base, target []byte
		want         []dwDcoreOp
	}
	p := dwDcoreDefaultParams()
	a := make([]row, 7)
	for i := range a {
		base := b5Text(uint64(4830+i), 128<<10)
		target := b5Mutate(base, uint64(5830+i), 22)
		x, e := dwDcoreBuildIndex([][]byte{base}, p)
		mustOK(t, e)
		a[i] = row{i, sha256.Sum256(base), base, target, x.MatchLocal(target, 32)}
	}
	c := &authIdxCache{budget: 10 << 20, m: map[[32]byte]*authIdxEnt{}}
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	found := make(chan *dwDcoreIndex, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			x, e := c.get(a[0].sha, a[0].base, p)
			if e != nil {
				errs <- e
				return
			}
			if !reflect.DeepEqual(x.MatchLocal(a[0].target, 32), a[0].want) {
				errs <- fmt.Errorf("shared index changed the exact program")
				return
			}
			found <- x
		}()
	}
	close(start)
	wg.Wait()
	close(found)
	var first *dwDcoreIndex
	for x := range found {
		if first == nil {
			first = x
		}
		if first != x {
			t.Fatal("same content did not share an immutable table")
		}
	}
	select {
	case e := <-errs:
		t.Fatal(e)
	default:
	}
	if first == nil {
		t.Fatal("no table returned")
	}
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range 16 {
				r := a[(w+k)%len(a)]
				x, e := c.get(r.sha, r.base, p)
				if e != nil {
					errs <- e
					return
				}
				if !reflect.DeepEqual(x.MatchLocal(r.target, 32), r.want) {
					errs <- fmt.Errorf("entry %d changed after eviction", r.n)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var charged int64
	for _, k := range c.order {
		e := c.m[k]
		if e == nil || e.x == nil {
			t.Fatal("dangling resident entry")
		}
		charged += e.cost
	}
	if charged != c.used || c.used > c.budget || len(c.m) != len(c.order) || len(c.m) >= len(a) {
		t.Fatalf("cache residency mismatch: charge=%d used=%d cap=%d entries=%d order=%d", charged, c.used, c.budget, len(c.m), len(c.order))
	}
	t.Logf("LR38CONCURRENT workers=8 mixed_accesses=128 resident=%d used=%d cap=%d", len(c.order), c.used, c.budget)
}
