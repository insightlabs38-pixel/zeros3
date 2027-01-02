package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func actualMeta5576(a *gtEdges) int64 {
	n := a.verts.size() + a.names.size() + 25*int64(cap(a.lists)) + 8*int64(len(a.names.end))
	if a.ids != nil {
		n += a.ids.size()
	}
	return n
}
func TestNativeGraphLedger5576(t *testing.T) {
	m, e := bagMemory(t.Context(), 64<<20, "", 0)
	if e != nil {
		t.Fatal(e)
	}
	defer m.close()
	base := m.used
	a := &gtEdges{x: &sqlExec{m: m, ctx: t.Context()}, st: &BagStats{}}
	for i := uint64(0); i < 32; i++ {
		a.vertex(gtNumber(nil, i))
	}
	if e = a.charge(); e != nil {
		t.Fatal(e)
	}
	meta := actualMeta5576(a)
	if a.held != meta || m.used != base+meta {
		t.Fatal("initial metadata ledger")
	}
	near := make([]int32, 8192)
	outs := make([]gtOut, len(near))
	for j := range near {
		near[j] = int32(j % 32)
		outs[j] = gtOut{to: int32((j + 1) % 32), e: int32(j)}
	}
	if e = a.settle(near, outs, false); e != nil {
		t.Fatal(e)
	}
	list := 8 * int64(len(outs))
	if a.listHeld != list || a.held != meta+list || m.used != base+a.held {
		t.Fatal("first retained list charge")
	}
	// Grow only metadata, while retained list bytes remain large. The totals
	// must account for both independent categories.
	for i := uint64(32); i < 128; i++ {
		a.vertex(gtNumber(nil, i))
	}
	meta2 := actualMeta5576(a)
	if meta2 <= meta || meta2 >= meta+list {
		t.Fatal("control geometry", meta, meta2, list)
	}
	if e = a.charge(); e != nil || a.held != meta2+list || m.used != base+a.held {
		t.Fatal("independent metadata growth", e, a.held, meta2, list, m.used)
	}
	nextNear := []int32{0, 2, 2, 127}
	nextOut := []gtOut{{1, 10}, {3, 11}, {4, 12}, {0, 13}}
	// Whole promotion must account for new lists and scratch before releasing
	// the old backing arrays; too small a budget leaves the previous state.
	before := m.used
	hold := a.held
	need := 8*int64(len(nextOut)) + 8*(int64(len(a.lists))+1)
	m.limit = before + need - 1
	if e = a.settle(nextNear, nextOut, true); !errors.Is(e, errBagMemory) || a.held != hold || a.listHeld != list || m.used != before {
		t.Fatal("refusal preserves native state", e, a.held, m.used)
	}
	m.limit = before + need
	if e = a.settle(nextNear, nextOut, true); e != nil {
		t.Fatal(e)
	}
	if a.listHeld != 8*int64(len(nextOut)) || a.held != meta2+a.listHeld || m.used != base+a.held {
		t.Fatal("released replaced lists", a.held, a.listHeld, m.used)
	}
	if len(a.lists[0]) != 1 || len(a.lists[2]) != 2 || len(a.lists[127]) != 1 || len(a.lists[1]) != 0 {
		t.Fatal("whole list contents")
	}
	a.close()
	if a.held != 0 || a.listHeld != 0 || m.used != base {
		t.Fatal("close ledger", m.used, base)
	}
}
func TestNativeGraphPatternLedger5576(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, ids, _ := buildRoad5568(t, s, filepath.Join(os.Getenv("ZS_ROAD5556"), "roadNet-PA.txt.gz.subset"), 0)
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	adj := make([][]int, len(ids))
	e = g.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
		a, b := int(x.From), int(x.To)
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
		return nil
	})
	g.Close()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{}); e != nil {
		t.Fatal(e)
	}
	type trip struct{ a, b, n int }
	cmp := func(a, b trip) int {
		if a.a != b.a {
			return a.a - b.a
		}
		if a.b != b.b {
			return a.b - b.b
		}
		return a.n - b.n
	}
	old := gtForce
	defer func() { gtForce = old }()
	for _, limit := range []int{32, 256, 1024} {
		var want []trip
		for a := 0; a < limit; a++ {
			by := map[int]int{}
			for _, b := range adj[a] {
				by[b] = 1
			}
			for _, b := range adj[a] {
				for _, c := range adj[b] {
					if by[c] == 0 {
						by[c] = 2
					}
				}
			}
			for b, n := range by {
				want = append(want, trip{a, b, n})
			}
		}
		slices.SortFunc(want, cmp)
		sql := fmt.Sprintf(`SELECT * FROM GRAPH_TABLE (g MATCH p = ANY SHORTEST (a)-[e]->{1,2}(b) WHERE a._id < %d COLUMNS (a._id AS src, b._id AS dst, path_length(p) AS n))`, limit)
		q := &SQLRequest{Version: 1, SQL: sql, From: map[string]SQLFrom{"g": {Records: r.ID, Generation: r.Gen}}, Memory: 64 << 20}
		for _, force := range []int{0, 4, 8} {
			gtForce = force
			var got []trip
			end, e := s.SQL(t.Context(), q, func(*SQLHead) error { return nil }, func(b []byte) error {
				var v []int
				if e := json.Unmarshal(b, &v); e != nil {
					return e
				}
				if len(v) != 3 {
					return fmt.Errorf("row")
				}
				got = append(got, trip{v[0], v[1], v[2]})
				return nil
			})
			if e != nil {
				t.Fatal("native SQL", limit, force, e)
			}
			slices.SortFunc(got, cmp)
			if !slices.Equal(got, want) || int(end.Rows) != len(want) {
				t.Fatal("independent exact pattern", limit, force, len(got), len(want))
			}
			t.Logf("actual native road pattern starts%d force%d exactRows%d", limit, force, len(got))
		}
	}
}
