package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func ma450Receipt(t *testing.T, v map[string]any) {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	fmt.Printf("MA450 %s\n", b)
}

func TestMA450NativeRebuildAllocation(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	s, _ := df48Store(t)
	defer s.Close()
	const n = 4096
	for i := range n {
		var raw [128]byte
		binary.LittleEndian.PutUint64(raw[:], uint64(i))
		_, e := s.PutObject("b", fmt.Sprintf("reb/%05d", i), raw[:], "application/octet-stream", nil)
		mustOK(t, e)
	}
	for i := range 4 {
		s.maintMu.Lock()
		s.graphDrop()
		s.maintMu.Unlock()
		runtime.GC()
		var a, z runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		rr, r := df49Mark(t, s, false)
		elapsed := time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&z)
		if !rr.OK() || s.graph == nil || s.graph.mans.live != n || s.graph.chunks.live != n {
			t.Fatal("full rebuild did not produce expected graph", r.GraphMark)
		}
		df49Check(t, s, "mark reserve", rr)
		ma450Receipt(t, map[string]any{"lane": "mark", "pass": i, "manifests": s.graph.mans.live, "chunks": s.graph.chunks.live, "manifest_cap": cap(s.graph.mans.keys), "graph_B": r.GraphBytes, "alloc_B": z.TotalAlloc - a.TotalAlloc, "ns": elapsed})
	}
}

func TestMA450BuilderAllocation(t *testing.T) {
	for _, r := range []struct {
		kind      string
		n, unique int
	}{{"uniform", 65536, 65536}, {"above-cap", 262144, 262144}, {"shared-basis", 131072, 4096}} {
		t.Run(r.kind, func(t *testing.T) {
			type row struct {
				k    [32]byte
				name string
				part [32]byte
			}
			f := make([]row, r.n)
			lens := []int64{3072}
			for i := range f {
				var b [16]byte
				binary.BigEndian.PutUint64(b[8:], uint64(i+1))
				f[i].name = string(nsAppendUUID(nil, b[:]))
				f[i].k = sha256.Sum256(b[:])
				binary.BigEndian.PutUint64(b[8:], uint64(i%r.unique+1))
				binary.BigEndian.PutUint64(b[:8], 1)
				f[i].part = sha256.Sum256(b[:])
			}
			for p := range 3 {
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				b := &graphBuilder{g: newLiveGraph(0)}
				if h, ok := any(b).(interface{ reserveManifests(int) }); ok {
					h.reserveManifests(len(f))
				}
				v := reachManifest{ok: true, total: 3072, ends: lens}
				for i := range f {
					x := &f[i]
					v.sums = x.part[:]
					b.root(x.k, x.name, &v)
				}
				dt := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&z)
				if b.bad != "" || b.g.mans.live != r.n || b.g.chunks.live != r.unique || len(b.g.uuids) != r.n || b.g.roots != int64(r.n) {
					t.Fatal("unexpected graph", b.bad)
				}
				for i := range f {
					x := &f[i]
					c, n := b.g.chunks.count(x.part)
					expect := (r.n + r.unique - 1 - i%r.unique) / r.unique
					if int(c) != expect || n != 3072 || !b.g.mans.has(x.k) || !b.g.refUUID(x.name) {
						t.Fatal("graph entry differs", i, c, n, expect)
					}
				}
				ma450Receipt(t, map[string]any{"lane": r.kind, "pass": p, "manifests": r.n, "chunks": r.unique, "manifest_cap": cap(b.g.mans.keys), "graph_B": b.g.bytes(), "alloc_B": z.TotalAlloc - a.TotalAlloc, "ns": dt})
			}
		})
	}
}
