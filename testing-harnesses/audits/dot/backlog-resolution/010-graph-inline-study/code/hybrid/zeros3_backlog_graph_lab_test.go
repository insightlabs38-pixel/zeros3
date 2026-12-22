//go:build backloglab

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"runtime/metrics"
	"testing"
)

func backlogGraphRecord(pieces, bases int) *authRecord {
	r := &authRecord{Size: int64(pieces * 4096), Form: authFormPin, Pieces: make([]authPiece, pieces), Bases: make([]xdBaseRef, bases)}
	if bases != 0 {
		r.Form = authFormDelta
		r.Depth = 1
	}
	for i := range r.Pieces {
		r.Pieces[i] = authPiece{SHA: sha256.Sum256([]byte(fmt.Sprintf("piece-%d", i))), Len: 4096}
	}
	for i := range r.Bases {
		r.Bases[i] = xdBaseRef{SHA: sha256.Sum256([]byte(fmt.Sprintf("base-%d", i))), Size: 65536}
	}
	return r
}

var backlogGraphSink *graphBody

func BenchmarkBacklogGraphBody(b *testing.B) {
	for _, c := range []struct{ p, d int }{{1, 0}, {1, 1}, {4, 2}, {32, 4}} {
		b.Run(fmt.Sprintf("%d-%d", c.p, c.d), func(b *testing.B) {
			s := new(Store)
			r := backlogGraphRecord(c.p, c.d)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				v, e := s.graphBodyOf(r)
				if e != nil {
					b.Fatal(e)
				}
				backlogGraphSink = v
			}
		})
	}
}

func TestBacklogGraphHeap(t *testing.T) {
	for _, n := range []int{10000, 100000, 250000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s := new(Store)
			records := []*authRecord{backlogGraphRecord(1, 0), backlogGraphRecord(1, 1), backlogGraphRecord(4, 2), backlogGraphRecord(32, 4)}
			// Synthetic exact geometry (not a store mark). The incumbent
			// graph map and actual constructor retain every node.
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			scan := []metrics.Sample{{Name: "/gc/scan/heap:bytes"}}
			metrics.Read(scan)
			priorScan := scan[0].Value.Uint64()
			g := newLiveGraph(0)
			var buf [8]byte
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint64(buf[:], uint64(i))
				key := sha256.Sum256(buf[:])
				r := records[i%len(records)]
				v, e := s.graphBodyOf(r)
				if e != nil {
					t.Fatal(e)
				}
				v.nMan = 1
				g.bodies.set(key, graphView(v))
			}
			runtime.GC()
			runtime.ReadMemStats(&after)
			metrics.Read(scan)
			if g.bodies.len() != n {
				t.Fatal("count")
			}
			t.Logf("nodes=%d live-heap=%d graph-est=%d mallocs=%d scan-heap=%d", n, int64(after.HeapAlloc)-int64(before.HeapAlloc), g.bytes(), after.Mallocs-before.Mallocs, int64(scan[0].Value.Uint64())-int64(priorScan))
			runtime.KeepAlive(g)
		})
	}
}
