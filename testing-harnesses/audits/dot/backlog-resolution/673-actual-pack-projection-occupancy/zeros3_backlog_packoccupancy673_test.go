package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type projection673Counters struct {
	hits, scans, records, active, transitions, nanos atomic.Int64
	bins                                             [11]atomic.Int64
}

var backlogProjection673 projection673Counters

func (c *projection673Counters) observe(n, a int, d time.Duration) {
	c.scans.Add(1)
	c.records.Add(int64(n))
	c.active.Add(int64(a))
	c.nanos.Add(d.Nanoseconds())
	bin := 0
	if n > 0 {
		bin = a * 10 / n
	}
	c.bins[bin].Add(1)
}
func (c *projection673Counters) reset() {
	for _, p := range []*atomic.Int64{&c.hits, &c.scans, &c.records, &c.active, &c.transitions, &c.nanos} {
		p.Store(0)
	}
	for i := range c.bins {
		c.bins[i].Store(0)
	}
}
func TestBacklogNativePackOccupancy673(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_673_ROOT")
	var goBodies, elfBodies [][]byte
	for i, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "acf2bf82de896654b4f975ba9620f85de9106e7e", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		goBodies = append(goBodies, b)
		if i != 2 {
			f, e := os.Open(filepath.Join(root, "exe71", id, "zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			b = make([]byte, 4<<20)
			if _, e = f.ReadAt(b, 0); e != nil {
				t.Fatal(e)
			}
			f.Close()
			elfBodies = append(elfBodies, b)
		}
	}
	panel := func(t *testing.T, label string, bodies [][]byte) {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		for i, b := range bodies {
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
			if e == nil {
				_, e = s.commitIngested("b", fmt.Sprintf("versions/%03d", i), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		backlogProjection673.reset()
		var graph *rgGraph
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, Candidates: 3, Workers: 2, MinSaving: .01, ReserveFreeBytes: 128 << 20}, Profile: "mixed", Algorithm: "global", Discovery: "sketch", JointPlacement: true, observeDiscovery: func(g *rgGraph, v int32, found rgCandSet) { graph = g }}
		start := time.Now()
		rep, e := s.AuthorityOptimize(t.Context(), pol)
		wall := time.Since(start)
		if e != nil || rep.Failed != 0 || graph == nil {
			t.Fatal("native optimize", e, rep)
		}
		c := &backlogProjection673
		var bins [11]int64
		for i := range bins {
			bins[i] = c.bins[i].Load()
		}
		if c.scans.Load() == 0 || c.records.Load() == 0 {
			t.Fatal("no actual projection trials")
		}
		t.Logf("native_pack_occupancy family=%s nodes=%d components=%d scans=%d hits=%d scanned=%d active=%d transitions=%d occupancy=%.5f bins=%v instrumented_projected_time=%s optimize_wall=%s plan_bytes=%d", label, len(graph.nodes), len(graph.layoutOrder), c.scans.Load(), c.hits.Load(), c.records.Load(), c.active.Load(), c.transitions.Load(), float64(c.active.Load())/float64(c.records.Load()), bins, time.Duration(c.nanos.Load()), wall, rep.Planned.Bytes)
		for i, want := range bodies {
			_, m, e := s.headServed("b", fmt.Sprintf("versions/%03d", i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, int64(len(want)))
			if e != nil || !bytes.Equal(want, got) {
				t.Fatal("exact body", i, e)
			}
		}
		if r, e := s.Verify(true); e != nil || !r.OK() {
			t.Fatal("deep", e, r.Issues)
		}
	}
	t.Run("Go-complete-history", func(t *testing.T) { panel(t, "Go-complete-history", goBodies) })
	t.Run("ELF-bounded-window", func(t *testing.T) { panel(t, "ELF-bounded-window", elfBodies) })
}
