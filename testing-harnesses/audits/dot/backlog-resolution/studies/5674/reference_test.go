package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math/bits"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type triple5674 struct {
	a, b uint64
	typ  uint32
}

func cmp5674(a, b triple5674) int {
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
func load5674(t *testing.T, path string) []triple5674 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []triple5674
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
		out = append(out, triple5674{u, w, uint32(l + 2)})
	}
	if s.Err() != nil {
		t.Fatal(s.Err())
	}
	slices.SortFunc(out, cmp5674)
	if len(slices.Compact(out)) != len(out) {
		t.Fatal("duplicate triple")
	}
	return out
}

func spans5674(m uint64, n int) []TemporalInterval {
	var a []TemporalInterval
	for i := 0; i < n; {
		if m>>i&1 == 0 {
			i++
			continue
		}
		j := i + 1
		for j < n && m>>j&1 != 0 {
			j++
		}
		a = append(a, TemporalInterval{int64(i), int64(j)})
		i = j
	}
	return a
}
func selection5674(x triple5674) bool {
	return (x.a*0x9e3779b97f4a7c15^bits.RotateLeft64(x.b*0xc2b2ae3d27d4eb4f, 23)^uint64(x.typ)*0x165667b19e3779f9)&15 == 0
}
func point5674(t *testing.T, s *Store, r *RecordsRoot, rule TemporalRule, index string, at int, want map[triple5674]uint64, vertex uint64, dir string) {
	t.Helper()
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	q := &TemporalQuery{TemporalRule: rule, At: fmt.Sprint(at), Bare: true, Dir: dir}
	if index != "" {
		q.TemporalRule = TemporalRule{}
	}
	if vertex != 0 {
		q.Vertex = GraphID(vertex)
	}
	seen := map[triple5674]bool{}
	_, e = s.TemporalEdges(t.Context(), g, q, index, func(x *TemporalEdge, _ string) error {
		k := triple5674{x.From, x.To, x.Type}
		if want[k]>>at&1 == 0 || seen[k] || !tgrHolds(x.Valid, int64(at)) {
			return fmt.Errorf("wrong temporal point relation")
		}
		seen[k] = true
		return nil
	})
	if e != nil {
		t.Fatal(index, at, vertex, dir, e)
	}
	n := 0
	for k, m := range want {
		if m>>at&1 == 0 {
			continue
		}
		if vertex != 0 && !(dir == "in" && k.b == vertex || dir != "in" && k.a == vertex) {
			continue
		}
		n++
		if !seen[k] {
			t.Fatal("missing actual relation", index, at, vertex, k)
		}
	}
	if len(seen) != n {
		t.Fatal("point count", len(seen), n)
	}
}
func verifyDegrees5674(t *testing.T, s *Store, r *RecordsRoot, want map[triple5674]uint64, at int) {
	t.Helper()
	type deg struct {
		in, out int64
		near    map[uint64]bool
	}
	m := map[uint64]*deg{}
	get := func(id uint64) *deg {
		a := m[id]
		if a == nil {
			a = &deg{near: map[uint64]bool{}}
			m[id] = a
		}
		return a
	}
	for k, v := range want {
		if v>>at&1 == 0 {
			continue
		}
		a, b := get(k.a), get(k.b)
		a.out++
		b.in++
		if k.a != k.b {
			a.near[k.b] = true
			b.near[k.a] = true
		}
	}
	rd, e := s.TemporalOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	n := 0
	e = rd.Vertices(nil, func(v *TemporalVertex) error {
		a := m[v.ID]
		if a == nil || a.in != v.In || a.out != v.Out || int64(len(a.near)) != v.Neighbours {
			return fmt.Errorf("native degree oracle")
		}
		n++
		return nil
	})
	if e != nil || n != len(m) {
		t.Fatal("degree proof", e, n, len(m))
	}
}
func TestNativeTemporalIntervalLists5674(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZS_WINDOWS5674"))
	if e != nil {
		t.Fatal(e)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 14 {
		t.Fatal("expected actual14 windows")
	}
	masks := map[triple5674]uint64{}
	vertices := map[uint64]bool{}
	for i, l := range lines {
		f := strings.Fields(l)
		if len(f) != 2 {
			t.Fatal("fixture receipt")
		}
		for _, k := range load5674(t, f[1]) {
			if !selection5674(k) {
				continue
			}
			masks[k] |= 1 << i
			vertices[k.a] = true
			vertices[k.b] = true
		}
	}
	var ids []uint64
	for v := range vertices {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	var rel []triple5674
	for k := range masks {
		rel = append(rel, k)
	}
	slices.SortFunc(rel, cmp5674)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	rule := TemporalRule{Intervals: "intervals", IntervalTime: "integer"}
	var roots [2]*RecordsRoot
	var indices [2]*TemporalMade
	var results [2]*TemporalMade
	var fields [2]uint32
	for k := range roots {
		schema := GraphSchema{}
		if k == 0 {
			schema.EdgeProperties = []typedFieldJSON{{Name: "valid_from", Type: TypedType{Kind: TypedInt64}}, {Name: "valid_to", Type: TypedType{Kind: TypedInt64}}}
		} else {
			schema.EdgeProperties = []typedFieldJSON{{Name: "intervals", Type: TypedType{Kind: TypedBinary}}}
		}
		for i := 1; i <= 4; i++ {
			schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", i)})
		}
		root, e := s.GraphCreate(&schema, "actual temporal relation list comparison")
		if e != nil {
			t.Fatal(e)
		}
		gr, e := s.GraphOpen(root.ID, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		f1, f2 := uint32(0), uint32(0)
		if k == 0 {
			f1, _ = gr.def.property(gphEdges)("valid_from")
			f2, _ = gr.def.property(gphEdges)("valid_to")
		} else {
			f1, _ = gr.def.property(gphEdges)("intervals")
		}
		fields[k] = f1
		gr.Close()
		vi, at, span := 0, 0, 0
		z, e := s.GraphLoad(t.Context(), root.ID, func() (*GraphItem, error) {
			if vi < len(ids) {
				id := ids[vi]
				vi++
				return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
			}
			if at == len(rel) {
				return nil, nil
			}
			v := rel[at]
			sp := spans5674(masks[v], 14)
			el := &GraphElement{Type: fmt.Sprintf("rel%d", v.typ), From: GraphID(v.a), To: GraphID(v.b)}
			if k == 0 {
				a := sp[span]
				el.Set = []TypedCell{{f1, TypedInt(a.From)}, {f2, TypedInt(a.To)}}
				span++
				if span == len(sp) {
					span = 0
					at++
				}
			} else {
				b, e := EncodeTemporalIntervals(sp)
				if e != nil {
					return nil, e
				}
				el.Set = []TypedCell{{f1, TypedBytes(b)}}
				at++
			}
			return &GraphItem{Edge: el}, nil
		}, GraphLoadOptions{Expect: root.Gen, Memory: 96 << 20})
		if e != nil || !z.Committed {
			t.Fatal("native layout", k, e)
		}
		roots[k] = z.Root
		p, e := s.GraphCheck(z.Root.ID, z.Root.Gen)
		if e != nil || p.Edges != z.Edges {
			t.Fatal("graph proof", e)
		}
		opt := TemporalRule{}
		if k == 1 {
			opt = rule
		}
		ix, e := s.TemporalCreate(t.Context(), z.Root.ID, z.Root.Gen, TemporalDef{Kind: "index", TemporalRule: opt, Vertices: true}, "")
		if e != nil {
			t.Fatal("native temporal index", k, e)
		}
		indices[k] = ix
		if _, e = s.TemporalVerify(t.Context(), ix.Root.ID, ix.Root.Gen); e != nil {
			t.Fatal("index verification", k, e)
		}
		v, e := s.TemporalCreate(t.Context(), z.Root.ID, z.Root.Gen, TemporalDef{Kind: "result", TemporalRule: opt, Measures: []string{"degrees"}}, "7")
		if e != nil {
			t.Fatal("native result", e)
		}
		results[k] = v
		if _, e = s.TemporalVerify(t.Context(), v.Root.ID, v.Root.Gen); e != nil {
			t.Fatal("result verification", e)
		}
		verifyDegrees5674(t, s, v.Root, masks, 7)
		ch, e := s.TemporalCheck(t.Context(), z.Root.ID, z.Root.Gen, &TemporalRules{TemporalRule: opt, Disjoint: true})
		if e != nil || ch.Broken != 0 {
			t.Fatal("disjoint temporal source", e, ch)
		}
		t.Logf("layout=%d real vertices=%d graphEdges=%d graphNodeB=%d indexRows=%d indexNodeB=%d", k, z.Vertices, z.Edges, z.NodeBytes, ix.Rows, ix.NodeBytes)
		for i := range 14 {
			point5674(t, s, z.Root, opt, "", i, masks, 0, "")
			point5674(t, s, z.Root, opt, ix.Root.ID, i, masks, 0, "")
		}
		for _, v := range ids[:min(len(ids), 8)] {
			for _, dir := range []string{"in", "out"} {
				point5674(t, s, z.Root, opt, ix.Root.ID, 7, masks, v, dir)
			}
		}
	}
	gr, e := s.GraphOpen(roots[1].ID, roots[1].Gen)
	if e != nil {
		t.Fatal(e)
	}
	var choose triple5674
	var id uint64
	e = gr.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
		v := triple5674{x.From, x.To, x.Type}
		if id == 0 && len(spans5674(masks[v], 14)) > 1 {
			choose, id = v, x.ID
		}
		return nil
	})
	gr.Close()
	if e != nil || id == 0 {
		t.Fatal("actual discontinuous relation", e)
	}
	old := roots[1]
	m := masks[choose]
	at := bits.TrailingZeros64(m)
	nextMask := m ^ (1 << at)
	payload, e := EncodeTemporalIntervals(spans5674(nextMask, 14))
	if e != nil {
		t.Fatal(e)
	}
	res, e := s.GraphCommit(old.ID, &GraphBatch{Expect: old.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{ID: &id, Set: []TypedCell{{fields[1], TypedBytes(payload)}}}}}})
	if e != nil || !res.Committed {
		t.Fatal("interval source mutation", e)
	}
	g2 := res.Root
	ix, e := s.TemporalRefresh(t.Context(), indices[1].Root.ID, TemporalRefreshOptions{Generation: g2.Gen, Expect: indices[1].Root.Gen})
	if e != nil || ix.Root.Gen <= indices[1].Root.Gen {
		t.Fatal("native interval index refresh", e)
	}
	if _, e = s.TemporalVerify(t.Context(), ix.Root.ID, ix.Root.Gen); e != nil {
		t.Fatal("refreshed interval proof", e)
	}
	point5674(t, s, old, rule, indices[1].Root.ID, at, masks, 0, "")
	masks[choose] = nextMask
	point5674(t, s, g2, rule, ix.Root.ID, at, masks, 0, "")
	v, e := s.TemporalRefresh(t.Context(), results[1].Root.ID, TemporalRefreshOptions{Generation: g2.Gen, At: fmt.Sprint(at), Index: ix.Root.ID, Expect: results[1].Root.Gen})
	if e != nil {
		t.Fatal("native interval result refresh", e)
	}
	if _, e = s.TemporalVerify(t.Context(), v.Root.ID, v.Root.Gen); e != nil {
		t.Fatal("refreshed result proof", e)
	}
	verifyDegrees5674(t, s, v.Root, masks, at)
	h, e := s.TemporalHistory(t.Context(), g2.ID, gphEdges, GraphID(id), &rule)
	if e != nil || len(h) < 2 {
		t.Fatal("interval history", e, h)
	}
	if bytes.Equal(h[len(h)-2].Valid, h[len(h)-1].Valid) {
		t.Fatal("history lost changed interval")
	}
	g, e := s.GraphOpen(g2.ID, g2.Gen)
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.TemporalEdges(t.Context(), g, &TemporalQuery{TemporalRule: rule, At: "0", Bare: true}, ix.Root.ID, func(*TemporalEdge, string) error { return nil })
	g.Close()
	if e == nil {
		t.Fatal("explicit rule ignored by index")
	}
	t.Logf("actual14 windows complete selected relation keys=%d stable edge mutation id=%d indexRefresh=%s resultRefresh=%s exact", len(rel), id, ix.How, v.How)
}
func TestTemporalIntervalListControls5674(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, a := range [][]TemporalInterval{{{2, 1}}, {{0, 4}, {4, 6}}, {{3, 5}, {1, 2}}} {
		if _, e := EncodeTemporalIntervals(a); e == nil {
			t.Fatal("invalid list encoded")
		}
	}
	schema := GraphSchema{VertexProperties: []typedFieldJSON{{Name: "valid_from", Type: TypedType{Kind: TypedInt64}}, {Name: "valid_to", Type: TypedType{Kind: TypedInt64}}}, EdgeProperties: []typedFieldJSON{{Name: "intervals", Type: TypedType{Kind: TypedBinary}}}, Types: []GraphType{{Name: "r"}}}
	r, e := s.GraphCreate(&schema, "interval clip and refusal")
	if e != nil {
		t.Fatal(e)
	}
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, _ := g.def.property(gphVertices)("valid_from")
	to, _ := g.def.property(gphVertices)("valid_to")
	p, _ := g.def.property(gphEdges)("intervals")
	g.Close()
	a, b := uint64(1), uint64(2)
	payload, e := EncodeTemporalIntervals([]TemporalInterval{{0, 4}, {6, 10}})
	if e != nil {
		t.Fatal(e)
	}
	res, e := s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "insert", Vertex: &GraphElement{ID: &a, Set: []TypedCell{{f, TypedInt(2)}, {to, TypedInt(7)}}}}, {Op: "insert", Vertex: &GraphElement{ID: &b, Set: []TypedCell{{f, TypedInt(3)}, {to, TypedInt(9)}}}}, {Op: "insert", Edge: &GraphElement{From: GraphID(a), To: GraphID(b), Type: "r", Set: []TypedCell{{p, TypedBytes(payload)}}}}}})
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	rule := TemporalRule{Intervals: "intervals", IntervalTime: "integer"}
	g, e = s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	var id uint64
	var got []tgrSpan
	_, e = s.TemporalEdges(t.Context(), g, &TemporalQuery{TemporalRule: rule, Since: "0", Until: "10", Bare: true}, "", func(x *TemporalEdge, _ string) error { id = x.ID; got = append(got, x.Valid...); return nil })
	g.Close()
	if e != nil || !slices.Equal(got, []tgrSpan{{3, 4}, {6, 7}}) {
		t.Fatal("clip", e, got)
	}
	check, e := s.TemporalCheck(t.Context(), r.ID, r.Gen, &TemporalRules{TemporalRule: rule, Within: true})
	if e != nil || check.Broken != 1 {
		t.Fatal("within list check", e, check)
	}
	if _, e = s.TemporalApply(t.Context(), r.ID, &TemporalRules{TemporalRule: rule}, nil, r.Gen, ""); e == nil {
		t.Fatal("one-pair event model accepted list")
	}
	for _, bad := range [][]byte{{1, 2, 3}, make([]byte, 16)} {
		z, e := s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{ID: &id, Set: []TypedCell{{p, TypedBytes(bad)}}}}}})
		if e != nil {
			t.Fatal(e)
		}
		r = z.Root
		if _, e = s.TemporalCreate(t.Context(), r.ID, r.Gen, TemporalDef{Kind: "index", TemporalRule: rule}, ""); e == nil {
			t.Fatal("bad interval published")
		}
	}
	z, e := s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{ID: &id, Set: []TypedCell{{p, TypedBytes([]byte{})}}}}}})
	if e != nil {
		t.Fatal(e)
	}
	r = z.Root
	check, e = s.TemporalCheck(t.Context(), r.ID, r.Gen, &TemporalRules{TemporalRule: rule})
	if e != nil || check.Never != 1 {
		t.Fatal("explicit empty list", e, check)
	}
}
func TestTemporalIntervalTimeAndPeriods5674(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := GraphSchema{EdgeProperties: []typedFieldJSON{{Name: "intervals", Type: TypedType{Kind: TypedBinary}}}, Types: []GraphType{{Name: "r"}, {Name: "period"}}}
	r, e := s.GraphCreate(&schema, "microsecond intervals and vertex periods")
	if e != nil {
		t.Fatal(e)
	}
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	p, _ := g.def.property(gphEdges)("intervals")
	g.Close()
	a, b := uint64(1), uint64(2)
	elem := func(kind string, a, b uint64, sp []TemporalInterval) GraphOp {
		v, e := EncodeTemporalIntervals(sp)
		if e != nil {
			t.Fatal(e)
		}
		return GraphOp{Op: "insert", Edge: &GraphElement{Type: kind, From: GraphID(a), To: GraphID(b), Set: []TypedCell{{p, TypedBytes(v)}}}}
	}
	z, e := s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "insert", Vertex: &GraphElement{ID: &a}}, {Op: "insert", Vertex: &GraphElement{ID: &b}}, elem("period", a, a, []TemporalInterval{{1, 4}, {6, 9}}), elem("period", b, b, []TemporalInterval{{2, 8}}), elem("r", a, b, []TemporalInterval{{0, 5}, {7, 10}})}})
	if e != nil {
		t.Fatal(e)
	}
	r = z.Root
	rule := TemporalRule{Intervals: "intervals", IntervalTime: "timestamp", Periods: "period"}
	g, e = s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	for _, x := range []struct {
		at string
		n  int
	}{{"1970-01-01T00:00:00.000002Z", 1}, {"1970-01-01T00:00:00.000006Z", 0}, {"1970-01-01T00:00:00.000007Z", 1}, {"1970-01-01T00:00:00.000008Z", 0}} {
		n := 0
		_, e = s.TemporalEdges(t.Context(), g, &TemporalQuery{TemporalRule: rule, At: x.at, Bare: true}, "", func(*TemporalEdge, string) error { n++; return nil })
		if e != nil || n != x.n {
			t.Fatal("timestamp/period clip", x, n, e)
		}
	}
}
