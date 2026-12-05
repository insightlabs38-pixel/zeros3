package main

import (
	"fmt"
	"testing"
	"unsafe"
)

func BenchmarkMA68ActiveReload(b *testing.B) {
	for _, count := range []int{64, 513, 1200, 1450, 2048, 2901} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			s := ma68Store(b, 16<<20)
			want := ma68Frames(b, count, 1, 1)
			ma68OK(b, s.agAppend(want, nil))
			x := &s.auth.ag
			b.ReportAllocs()
			for b.Loop() {
				x.mu.Lock()
				e := s.agReloadLocked()
				x.mu.Unlock()
				ma68OK(b, e)
			}
			g := x.groups[x.last]
			if g.sealed || len(g.ents) != count {
				b.Fatal("reload no longer contains the active rows")
			}
			b.ReportMetric(float64(cap(g.ents))*float64(unsafe.Sizeof(agEnt{})), "resident_extent_B")
			ma68Verify(b, s, want)
		})
	}
}
