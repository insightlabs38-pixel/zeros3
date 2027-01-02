package main

import (
	"context"
	"testing"
	"time"
)

func checkMoments5658(t *testing.T, x *AdjReader, p *adjGraphTypeMoments, es []arc5658, n, L int) {
	t.Helper()
	in, out, by := counts5658(es, n, L)
	if p == nil || p.rows != uint64(len(es)) {
		t.Fatal("count", p)
	}
	for l := range L {
		ls := x.Labels([]IndexValue{IndexInt(false, uint64(l+1))})
		if len(by[l]) == 0 {
			if len(ls) == 0 {
				continue
			}
		}
		if len(ls) != 1 {
			t.Fatal("label", l)
		}
		i := ls[0]
		var want [2]adjGraphTypeMoment
		for k, ds := range [][]count5658{out, in} {
			for _, d := range ds {
				c := d[l]
				if c != 0 {
					want[k].rows += c
					want[k].lists++
					want[k].squares += c * c
				}
			}
		}
		for k := range 2 {
			if p.dirs[k][i] != want[k] {
				t.Fatal("exact moment", l, k, p.dirs[k][i], want[k])
			}
		}
	}
}
func TestGraphTypeMoments5658(t *testing.T) {
	s, g, ir, es, n, L := setup5658(t)
	defer s.Close()
	x, e := s.AdjOpen(ir.ID, ir.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer x.Close()
	k, ok := x.graphTypeMomentKey()
	if !ok {
		t.Fatal("key")
	}
	if p, e := x.graphTypeMoments(t.Context(), false); e != nil || p != nil {
		t.Fatal("no cold build", e)
	}
	qs := rareQueries5658(es, n, L)
	if len(qs) != 16 {
		t.Fatal("coverage")
	}
	qns, meets := runQueries5658(t, s, g, qs)
	cached, ok := s.vols.adj.get(k).(*adjGraphTypeMoments)
	if !ok {
		t.Fatal("ordinary native query did not populate optional rare-type stats")
	}
	checkMoments5658(t, x, cached, es, n, L)
	x2, e := s.AdjOpen(ir.ID, ir.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	before := x2.Pages.Load()
	p, e := x2.graphTypeMoments(t.Context(), false)
	if e != nil || p != cached || x2.Pages.Load() != before {
		t.Fatal("cache hit", e)
	}
	x2.Close()
	gr, e := s.GraphOpen(g.ID, g.Gen)
	if e != nil {
		t.Fatal(e)
	}
	var victim GraphEdge
	seen := false
	if e = gr.Edges(GraphScan{Bare: true}, func(e *GraphEdge) error {
		if !seen {
			victim = *e
			seen = true
		}
		return nil
	}); e != nil || !seen {
		t.Fatal(e)
	}
	gr.Close()
	id := victim.ID
	changed, e := s.GraphCommit(g.ID, &GraphBatch{Expect: g.Gen, Ops: []GraphOp{{Op: "delete", Edge: &GraphElement{ID: &id}}}})
	if e != nil || !changed.Committed {
		t.Fatal("source update", e)
	}
	// A temporary bridged index must not reuse the old-root type moments.
	b, e := s.adjIfAny(t.Context(), ir.ID, changed.Root)
	if e == nil && b != nil {
		if b.bridged != nil {
			if p, e := b.graphTypeMoments(t.Context(), true); e != nil || p != nil {
				t.Fatal("bridged stats", e)
			}
		}
		b.Close()
	}
	fresh, e := s.AdjRefresh(ir.ID, AdjRefreshOptions{})
	if e != nil || !fresh.State.Complete {
		t.Fatal("refresh", e)
	}
	y, e := s.AdjOpen(ir.ID, fresh.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer y.Close()
	ky, ok := y.graphTypeMomentKey()
	if !ok || ky == k {
		t.Fatal("generation identity")
	}
	es2 := make([]arc5658, 0, len(es)-1)
	v := arc5658{int(victim.From), int(victim.To), int(victim.Type) - 1}
	removed := false
	for _, a := range es {
		if a == v && !removed {
			removed = true
			continue
		}
		es2 = append(es2, a)
	}
	if !removed {
		t.Fatal("actual victim")
	}
	st := time.Now()
	p, e = y.graphTypeMoments(t.Context(), true)
	elapsed := time.Since(st).Nanoseconds()
	if e != nil {
		t.Fatal(e)
	}
	checkMoments5658(t, y, p, es2, n, L)
	checkMoments5658(t, x, cached, es, n, L)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = y.graphTypeMoments(ctx, true); e == nil {
		t.Fatal("cancel")
	}
	t.Logf("actual labels%d originalRows%d updatedRows%d queryNs%d meets%d newRootCensusNs%d exact old and new, bridge refusal/cache hit", L, cached.rows, p.rows, qns, meets, elapsed)
}
