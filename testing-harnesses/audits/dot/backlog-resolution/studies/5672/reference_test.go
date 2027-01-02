package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type triple5672 struct {
	a, b uint64
	typ  uint32
}

func cmp5672(a, b triple5672) int {
	if a.a < b.a {
		return -1
	}
	if a.a > b.a {
		return 1
	}
	if a.typ < b.typ {
		return -1
	}
	if a.typ > b.typ {
		return 1
	}
	if a.b < b.b {
		return -1
	}
	if a.b > b.b {
		return 1
	}
	return 0
}
func load5672(t *testing.T, path string) []triple5672 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []triple5672
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		a := strings.Fields(v)
		if len(a) != 3 {
			t.Fatal("source")
		}
		u, e := strconv.ParseUint(a[0], 10, 64)
		w, e2 := strconv.ParseUint(a[1], 10, 64)
		l, e3 := strconv.ParseInt(a[2], 10, 32)
		if e != nil || e2 != nil || e3 != nil || l < -1 || l > 2 {
			t.Fatal("source triple")
		}
		out = append(out, triple5672{u, w, uint32(l + 2)})
	}
	if s.Err() != nil {
		t.Fatal(s.Err())
	}
	slices.SortFunc(out, cmp5672)
	if len(slices.Compact(out)) != len(out) {
		t.Fatal("duplicate triple")
	}
	return out
}

func rankMap5672(t *testing.T, s *Store, r *RecordsRoot) map[uint64]float64 {
	t.Helper()
	rd, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	sel, e := rd.pick(nil, false)
	if e != nil {
		t.Fatal(e)
	}
	it := rd.rd.view.iter(typedPartRow)
	var row TypedRow
	m := map[uint64]float64{}
	for it.next() {
		if e = sel.row(it.key, it.val, &row); e != nil {
			t.Fatal(e)
		}
		m[row.Values[0].Num.lo] = row.Values[1].F
	}
	if e = it.err(); e != nil {
		t.Fatal(e)
	}
	return m
}
func check5672(t *testing.T, s *Store, c, w *AnalyticsResult, seed *RecordsRoot) {
	t.Helper()
	if c.Seed != nil || w.Seed == nil || *w.Seed != anaBinding(seed) || c.Source != w.Source {
		t.Fatal("seed/source binding", c.Seed, w.Seed)
	}
	for _, a := range []*AnalyticsResult{c, w} {
		p, e := s.AnalyticsVerify(t.Context(), a.Root.ID, a.Root.Gen, AnalyticsOptions{Memory: 96 << 20})
		if e != nil || p == nil || p.Error > a.Def.Tolerance*1.01 {
			t.Fatal("proof", e, p)
		}
		if a.Seed == nil {
			if p.Seed != nil || p.SeedAvailable {
				t.Fatal("cold seed metadata")
			}
		} else if p.Seed == nil || *p.Seed != *a.Seed || !p.SeedAvailable {
			t.Fatal("retained seed binding proof")
		}
	}
	a, b := rankMap5672(t, s, c.Root), rankMap5672(t, s, w.Root)
	if len(a) != len(b) {
		t.Fatal("rank count")
	}
	var l1, sa, sb float64
	for id, x := range a {
		y, ok := b[id]
		if !ok || x < 0 || y < 0 {
			t.Fatal("rank vertex")
		}
		sa += x
		sb += y
		l1 += math.Abs(x - y)
	}
	if math.Abs(sa-1) > 1e-11 || math.Abs(sb-1) > 1e-11 || l1 > c.Outcome.Error+w.Outcome.Error+1e-11 {
		t.Fatal("rank bound", l1, sa, sb)
	}
	t.Logf("native ranks weighted=%d rows=%d cold/warm rounds=%d/%d visits=%d/%d certified_l1=%.12g allowable=%.12g", w.Def.Weight, len(a), c.Outcome.Rounds, w.Outcome.Rounds, c.Work.Visits, w.Work.Visits, l1, c.Outcome.Error+w.Outcome.Error)
}
func TestNativeWarm5672(t *testing.T) {
	raw := [][]triple5672{load5672(t, os.Getenv("ZS_FIRST5672")), load5672(t, os.Getenv("ZS_NEXT5672"))}
	set := map[uint64]bool{}
	for _, es := range raw {
		for _, x := range es {
			set[x.a] = true
			set[x.b] = true
		}
	}
	var ids []uint64
	for id := range set {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := GraphSchema{EdgeProperties: []typedFieldJSON{{Name: "weight", Type: TypedType{Kind: TypedFloat64}}}}
	for i := 1; i <= 4; i++ {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", i)})
	}
	g, e := s.GraphCreate(&schema, "two actual CAIDA adjacent snapshots, union vertex universe")
	if e != nil {
		t.Fatal(e)
	}
	gr, e := s.GraphOpen(g.ID, g.Gen)
	if e != nil {
		t.Fatal(e)
	}
	field, _ := gr.def.property(gphEdges)("weight")
	gr.Close()
	makeEdge := func(v triple5672) *GraphElement {
		return &GraphElement{From: GraphID(v.a), To: GraphID(v.b), Type: fmt.Sprintf("rel%d", v.typ), Set: []TypedCell{{field, TypedFloat(math.Ldexp(1, int(v.typ)-1))}}}
	}
	vi, ei := 0, 0
	z, e := s.GraphLoad(t.Context(), g.ID, func() (*GraphItem, error) {
		if vi < len(ids) {
			id := ids[vi]
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}
		if ei == len(raw[0]) {
			return nil, nil
		}
		v := raw[0][ei]
		ei++
		return &GraphItem{Edge: makeEdge(v)}, nil
	}, GraphLoadOptions{Expect: g.Gen, Memory: 96 << 20})
	if e != nil || !z.Committed {
		t.Fatal("load", e)
	}
	g = z.Root
	o := AnalyticsOptions{Workers: 2, Memory: 96 << 20}
	var seeds, colds []*AnalyticsResult
	for _, weight := range []string{"", "weight"} {
		q := &AnalyticsRequest{Graph: g.ID, Generation: g.Gen, Algorithm: anaPagerank, Weight: weight, Tolerance: 1e-7, Iterations: 300, AnalyticsOptions: o}
		a, e := s.AnalyticsCreate(t.Context(), q)
		if e != nil {
			t.Fatal(e)
		}
		b, e := s.AnalyticsCreate(t.Context(), q)
		if e != nil {
			t.Fatal(e)
		}
		if a.Root.tree != b.Root.tree || a.Seed != nil {
			t.Fatal("ordinary determinism")
		}
		seeds = append(seeds, a)
		colds = append(colds, b)
	}
	gr, e = s.GraphOpen(g.ID, g.Gen)
	if e != nil {
		t.Fatal(e)
	}
	old := map[triple5672]uint64{}
	e = gr.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error { old[triple5672{x.From, x.To, x.Type}] = x.ID; return nil })
	gr.Close()
	if e != nil || len(old) != len(raw[0]) {
		t.Fatal("old edge map", e)
	}
	next := map[triple5672]bool{}
	for _, x := range raw[1] {
		next[x] = true
	}
	batch := &GraphBatch{Expect: g.Gen}
	for _, x := range raw[0] {
		if !next[x] {
			id := old[x]
			batch.Ops = append(batch.Ops, GraphOp{Op: "delete", Edge: &GraphElement{ID: &id}})
		}
	}
	for _, x := range raw[1] {
		if _, ok := old[x]; !ok {
			batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Edge: makeEdge(x)})
		}
	}
	z, e = s.GraphCommit(g.ID, batch)
	if e != nil || !z.Committed || z.Edges != uint64(len(raw[1])) {
		t.Fatal("delta", e, z)
	}
	g = z.Root
	p, e := s.GraphCheck(g.ID, g.Gen)
	if e != nil || p.Edges != z.Edges {
		t.Fatal("graph proof", e)
	}
	gr, e = s.GraphOpen(g.ID, g.Gen)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	e = gr.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
		if !next[triple5672{x.From, x.To, x.Type}] {
			return fmt.Errorf("unexpected source edge")
		}
		n++
		return nil
	})
	gr.Close()
	if e != nil || n != len(raw[1]) {
		t.Fatal("new edge source", e, n)
	}
	for i, a := range seeds {
		start := time.Now()
		c, e := s.AnalyticsRefresh(t.Context(), colds[i].Root.ID, g.Gen, o)
		cold := time.Since(start)
		if e != nil {
			t.Fatal(e)
		}
		start = time.Now()
		w, e := s.AnalyticsRefreshWarm(t.Context(), a.Root.ID, g.Gen, o)
		warm := time.Since(start)
		if e != nil {
			t.Fatal(e)
		}
		check5672(t, s, c, w, a.Root)
		t.Logf("source delta %d cold/warm elapsed %s/%s", len(batch.Ops), cold, warm)
		same, e := s.AnalyticsRefreshWarm(t.Context(), a.Root.ID, g.Gen, o)
		if e != nil || same.Committed || same.Root.Gen != w.Root.Gen {
			t.Fatal("no-op refresh", e)
		}
		if _, e = s.AnalyticsVerify(t.Context(), a.Root.ID, a.Root.Gen, o); e != nil {
			t.Fatal("historical proof", e)
		}
		if _, e = s.AnalyticsRefreshWarm(t.Context(), a.Root.ID, a.Source.Gen, o); e == nil {
			t.Fatal("backward accepted")
		}
	}
}
func TestWarmControls5672(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	g, e := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "r"}}}, "small sparse topology")
	if e != nil {
		t.Fatal(e)
	}
	id1, id2, id3 := uint64(11), uint64(1000000), uint64(2000000)
	add := func(id *uint64) GraphOp { return GraphOp{Op: "insert", Vertex: &GraphElement{ID: id}} }
	edge := func(a, b uint64) GraphOp {
		return GraphOp{Op: "insert", Edge: &GraphElement{From: GraphID(a), To: GraphID(b), Type: "r"}}
	}
	r, e := s.GraphCommit(g.ID, &GraphBatch{Expect: g.Gen, Ops: []GraphOp{add(&id1), add(&id2), edge(id1, id2)}})
	if e != nil {
		t.Fatal(e)
	}
	g = r.Root
	o := AnalyticsOptions{Memory: 16 << 20, Workers: 1}
	q := &AnalyticsRequest{Graph: g.ID, Algorithm: anaPagerank, Tolerance: 1e-8, AnalyticsOptions: o}
	a, e := s.AnalyticsCreate(t.Context(), q)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.AnalyticsCreate(t.Context(), q)
	if e != nil {
		t.Fatal(e)
	}
	r, e = s.GraphCommit(g.ID, &GraphBatch{Expect: g.Gen, Ops: []GraphOp{{Op: "delete", Vertex: &GraphElement{ID: &id2}, Cascade: true}, add(&id3), edge(id1, id3), edge(id3, id1)}})
	if e != nil {
		t.Fatal(e)
	}
	g = r.Root
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e = s.AnalyticsRefreshWarm(ctx, a.Root.ID, g.Gen, o); e == nil {
		t.Fatal("canceled refresh")
	}
	c, e := s.AnalyticsRefresh(t.Context(), b.Root.ID, g.Gen, o)
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.AnalyticsRefreshWarm(t.Context(), a.Root.ID, g.Gen, o)
	if e != nil {
		t.Fatal(e)
	}
	check5672(t, s, c, w, a.Root)
	m := rankMap5672(t, s, w.Root)
	if _, ok := m[id2]; ok || len(m) != 2 || m[id3] <= 0 {
		t.Fatal("deleted/added rank IDs")
	}
	if e = s.RecordsDeleteGeneration(a.Root.ID, a.Root.Gen); e != nil {
		t.Fatal("seed prune", e)
	}
	p, e := s.AnalyticsVerify(t.Context(), w.Root.ID, w.Root.Gen, o)
	if e != nil || p.Seed == nil || *p.Seed != *w.Seed || p.SeedAvailable || p.Error > w.Def.Tolerance*1.01 {
		t.Fatal("independent final proof after seed prune", e, p)
	}
}
