package main

import (
	"bytes"
	"runtime"
	"sync"
	"testing"
)

func TestAstraLongScratch(t *testing.T) {
	// A frame can extend a nominal 1 MiB window. Extra capacity is
	// optional. Track the reservation across growth and repeated close.
	df127Idle(t)
	var windows authScratch
	windows.put(make([]byte, 1536<<10))
	for _, busy := range []bool{true, false} {
		r := &authObjReader{ctx: new(authCtx), x: new(authLong), win: authLongFree}
		if busy {
			authLongHeld.Add(authLongBudget)
		}
		b := windows.output(r, 1200<<10, 1536<<10)
		if busy {
			authLongHeld.Add(-authLongBudget)
			if len(b) != 1200<<10 || r.held != 0 {
				t.Fatal("loan above budget")
			}
		} else {
			if len(b) != 1536<<10 || r.held != 1<<20 || authLongHeld.Load() != r.held {
				t.Fatal("loan not charged")
			}
			if !r.coverWindows(2<<20, 2<<20) || r.held != 2<<20 || authLongHeld.Load() != r.held {
				t.Fatal("growth double charged")
			}
		}
		r.buf = b
		r.close()
		r.close()
		df127Idle(t)
	}
	var sizes authScratch
	for _, n := range []int{128 << 10, 256 << 10, 200 << 10, 240 << 10} {
		sizes.put(bytes.Repeat([]byte{1}, n))
	}
	// Cross a class boundary, leave oversized buffers available for
	// later windows and keep the exact-only base path separate.
	for _, tc := range [][3]int64{
		{127, 199, 128}, {129, 199, 129}, {129, 241, 200}, {201, 240, 240}, {256, 256, 256},
	} {
		b := sizes.borrow(tc[0]<<10, tc[1]<<10)
		if int64(len(b)) != tc[2]<<10 || bytes.Count(b, []byte{0}) != len(b) {
			t.Fatalf("loan %v got %d", tc, len(b))
		}
	}
	var pool authScratch
	// Interleaved lengths must find the exact allocation. Write through
	// both ends, and make sure a subsequent loan has fresh-slice semantics.
	for _, n := range []int{64 << 10, 128 << 10, 128<<10 + 1, authLongFree, authLongWindow} {
		b := pool.get(int64(n))
		b[0], b[n-1] = 1, 2
		first := &b[0]
		pool.put(b)
		if n < authLongWindow {
			pool.put(make([]byte, n+1))
		}
		got := pool.get(int64(n))
		if &got[0] != first || len(got) != n || cap(got) != n || got[0]|got[n-1] != 0 {
			t.Fatalf("bad loan for %d bytes", n)
		}
	}
	pool.put(make([]byte, 64<<10, 1<<20))
	pool.put(make([]byte, (64<<10)-1))
	pool.put(make([]byte, authLongWindow+1))
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for j := range 64 {
				n := int64(65536 + (j%5)*32768)
				b := pool.get(n)
				if int64(len(b)) != n || b[0] != 0 {
					t.Errorf("unexpected loan for %d", n)
					return
				}
				for i := range b {
					b[i] = byte(g + 1)
				}
				if bytes.Count(b, []byte{byte(g + 1)}) != len(b) {
					t.Error("aliased loans")
					return
				}
				pool.put(b)
			}
		})
	}
	wg.Wait()
	for i := range pool {
		c := &pool[i]
		limit := (128 << 10) << i
		for range (len(c.free) >> i) + 2 {
			pool.put(make([]byte, limit))
		}
		if c.count != len(c.free)>>i {
			t.Fatalf("class %d holds %d", i, c.count)
		}
		for j, b := range c.free {
			if (j < c.count) != (b != nil) || cap(b) > limit || len(b) != cap(b) || b != nil && len(b) < 64<<10 {
				t.Fatalf("class %d slot %d length %d cap %d", i, j, len(b), cap(b))
			}
		}
	}
	// The caller has joined the reader before close. A second close
	// must not publish the same buffer twice.
	x := &authLong{pool: new(authScratch), kept: map[authLongKey][]byte{
		{b: new(authDeltaBody)}: make([]byte, 128<<10),
		{b: new(authWinBody)}:   make([]byte, 128<<10),
	}}
	x.close()
	x.close()
	if x.kept != nil {
		t.Fatal("closed reader retains units")
	}
}

// Live readers share the same bank even across GC. Idle reclamation
// is optional, so test a cold start directly instead of relying on when
// the runtime clears weak references.
func TestAstraScratchLifetime(t *testing.T) {
	var source authScratchSource
	p := source.acquire()
	r := &authObjReader{x: &authLong{pool: p}, ctx: new(authCtx)}
	r.buf = p.get(128 << 10)
	r.buf[11] = 37
	ptr := &r.buf[0]
	runtime.GC()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if source.acquire() != p {
				t.Error("lost active bank")
			}
		})
	}
	wg.Wait()
	r.close()
	r.close()
	if r.buf != nil || r.spare != nil || r.x.pool != nil {
		t.Fatal("strong reference after close")
	}
	b := p.get(128 << 10)
	if &b[0] != ptr || b[11] != 0 {
		t.Fatal("loan not cleared and reused")
	}
	if next := p.get(128 << 10); &next[0] == ptr {
		t.Fatal("double release")
	}
	var cold authScratchSource
	if cold.acquire() == p {
		t.Fatal("independent sources alias")
	}
}
