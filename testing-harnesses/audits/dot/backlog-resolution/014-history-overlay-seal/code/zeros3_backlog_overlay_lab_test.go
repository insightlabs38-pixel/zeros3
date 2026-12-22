//go:build backloglab

package main

import (
	"fmt"
	"runtime"
	"testing"
	"time"
)

func backlogOverlayMeasure[V any](t *testing.T, n int, makeValue func(i int) V, check func(V, int) bool) {
	t.Helper()
	o := newBulkOverlay[V]()
	// Distinct ordered keys inserted in pseudorandom permutation. Every
	// value remains owned by the map before the measured native seal.
	for i := 0; i < n; i++ {
		k := (i * 13001) % n
		o.set(fmt.Sprintf("bucket%04d\x00object-%09d", k/10000, k), makeValue(k))
	}
	if len(o.m) != n {
		t.Fatalf("fixture size %d", len(o.m))
	}
	runtime.GC()
	var pre, post runtime.MemStats
	runtime.ReadMemStats(&pre)
	start := time.Now()
	o.seal()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&post)
	t.Logf("n=%d elapsed=%s allocated=%d mallocs=%d blocks=%d", n, elapsed, post.TotalAlloc-pre.TotalAlloc, post.Mallocs-pre.Mallocs, len(o.blocks))
	if o.n != n || o.m != nil {
		t.Fatal("seal count")
	}
	at := 0
	for _, block := range o.blocks {
		for _, row := range block {
			if row.k != fmt.Sprintf("bucket%04d\x00object-%09d", at/10000, at) || !check(row.v, at) {
				t.Fatalf("row %d", at)
			}
			at++
		}
	}
	if at != n {
		t.Fatal("rows")
	}
	old := o.snapshot()
	for i := 0; i < n; i += 101 {
		key := fmt.Sprintf("bucket%04d\x00object-%09d", i/10000, i)
		o.set(key, makeValue(i+n))
	}
	for i := 0; i < n; i += 101 {
		key := fmt.Sprintf("bucket%04d\x00object-%09d", i/10000, i)
		v, ok := o.find(key)
		if !ok || !check(v, i+n) {
			t.Fatal("new snapshot")
		}
		view := nsOverlay[V]{blocks: old}
		block, row := view.locate(key)
		if !check(old[block][row].v, i) {
			t.Fatal("old snapshot")
		}
	}
}
func TestBacklogOverlaySeal(t *testing.T) {
	for _, n := range []int{10000, 100000, 500000} {
		t.Run(fmt.Sprintf("objects-%d", n), func(t *testing.T) {
			backlogOverlayMeasure(t, n, func(i int) *objectEntry { return &objectEntry{size: int64(i)} }, func(v *objectEntry, i int) bool { return v.size == int64(i) })
		})
		t.Run(fmt.Sprintf("history-%d", n), func(t *testing.T) {
			backlogOverlayMeasure(t, n, func(i int) []*historyVersionEntry { return []*historyVersionEntry{{size: int64(i)}} }, func(v []*historyVersionEntry, i int) bool { return len(v) == 1 && v[0].size == int64(i) })
		})
	}
}
