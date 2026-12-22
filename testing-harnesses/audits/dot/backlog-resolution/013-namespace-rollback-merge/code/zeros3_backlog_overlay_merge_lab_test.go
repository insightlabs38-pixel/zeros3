//go:build backloglab

package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func TestBacklogOverlayMerge(t *testing.T) {
	for _, p := range []struct{ base, top int }{{10000, 100}, {10000, 3000}, {100000, 1000}, {100000, 12500}, {100000, 75000}, {500000, 100000}} {
		t.Run(fmt.Sprintf("%d-%d", p.base, p.top), func(t *testing.T) {
			base, top := newBulkOverlay[*objectEntry](), newBulkOverlay[*objectEntry]()
			want := map[string]*objectEntry{}
			for i := range p.base {
				k := fmt.Sprintf("b\x00%09d", i*2)
				v := &objectEntry{size: int64(i)}
				base.set(k, v)
				want[k] = v
			}
			for i := range p.top {
				k := fmt.Sprintf("b\x00%09d", (i*13001)%(2*p.base))
				var v *objectEntry
				if i%3 != 0 {
					v = &objectEntry{size: int64(i + p.base)}
				}
				top.set(k, v)
				want[k] = v
			}
			base.seal()
			top.seal()
			oldBase, oldTop := base.snapshot(), top.snapshot()
			runtime.GC()
			var pre, post runtime.MemStats
			runtime.ReadMemStats(&pre)
			start := time.Now()
			out := nsMergeOver(base, top)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&post)
			t.Logf("base=%d top=%d merged=%d elapsed=%s allocated=%d mallocs=%d", base.n, top.n, out.n, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs)
			if out.n != len(want) {
				t.Fatalf("count %d want %d", out.n, len(want))
			}
			prefix := ""
			count := 0
			for _, block := range out.blocks {
				for _, row := range block {
					v, ok := want[row.k]
					if !ok || v != row.v || row.k <= prefix {
						t.Fatal("merge mismatch", row.k)
					}
					prefix = row.k
					count++
				}
			}
			if count != len(want) {
				t.Fatal("iterator count")
			}
			// New merged overlays own their mutable blocks: editing one cannot
			// move either captured input, even for overlapping/tombstone rows.
			for i := 0; i < p.top; i += 101 {
				k := fmt.Sprintf("b\x00%09d", (i*13001)%(2*p.base))
				out.set(k, &objectEntry{size: -1})
			}
			for _, blocks := range [][][]nsKV[*objectEntry]{oldBase, oldTop} {
				for _, block := range blocks {
					for _, row := range block {
						if row.v != nil && row.v.size == -1 {
							t.Fatal("old view changed")
						}
					}
				}
			}
		})
	}
}

func TestBacklogOverlayMergeConcurrentViews(t *testing.T) {
	base, top := newBulkOverlay[*objectEntry](), newBulkOverlay[*objectEntry]()
	const n = 10000
	for i := range n {
		key := fmt.Sprintf("b\x00%09d", i)
		base.set(key, &objectEntry{size: int64(i)})
		if i%2 == 0 {
			top.set(key, &objectEntry{size: int64(n + i)})
		}
	}
	oldBase, oldTop := base.snapshot(), top.snapshot()
	stop, ready := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		check := func(blocks [][]nsKV[*objectEntry], start, step int) error {
			at := start
			for _, block := range blocks {
				for _, row := range block {
					if row.v == nil || row.v.size != int64(at) {
						return fmt.Errorf("captured value %d differs", at)
					}
					at += step
				}
			}
			return nil
		}
		close(ready)
		for {
			if e := check(oldBase, 0, 1); e != nil {
				done <- e
				return
			}
			if e := check(oldTop, n, 2); e != nil {
				done <- e
				return
			}
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
		}
	}()
	<-ready
	for round := range 16 {
		merged := nsMergeOver(base, top)
		for i := 0; i < n; i += 31 {
			merged.set(fmt.Sprintf("b\x00%09d", i), &objectEntry{size: int64(-round - 1)})
		}
	}
	close(stop)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}
