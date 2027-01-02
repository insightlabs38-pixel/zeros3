package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type triple5668 struct {
	a, b uint64
	typ  uint32
}

func cmp5668(a, b triple5668) int {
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
func load5668(t *testing.T, path string) []triple5668 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []triple5668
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
		out = append(out, triple5668{u, w, uint32(l + 2)})
	}
	if s.Err() != nil {
		t.Fatal(s.Err())
	}
	slices.SortFunc(out, cmp5668)
	if len(slices.Compact(out)) != len(out) {
		t.Fatal("duplicate triple")
	}
	return out
}

type degrees5668 struct {
	out, in int64
	near    map[uint64]bool
}

func oracle5668(es []triple5668) map[uint64]*degrees5668 {
	m := map[uint64]*degrees5668{}
	get := func(i uint64) *degrees5668 {
		d := m[i]
		if d == nil {
			d = &degrees5668{near: map[uint64]bool{}}
			m[i] = d
		}
		return d
	}
	for _, e := range es {
		a, b := get(e.a), get(e.b)
		a.out++
		b.in++
		if e.a != e.b {
			a.near[e.b] = true
			b.near[e.a] = true
		}
	}
	return m
}
func sql5668(t *testing.T, s *Store, sql string, from map[string]SQLFrom) ([][]int64, error) {
	var rows [][]int64
	_, e := s.SQL(t.Context(), &SQLRequest{Version: 1, SQL: sql, From: from, Memory: 96 << 20}, func(*SQLHead) error { return nil }, func(b []byte) error {
		var raw []json.RawMessage
		if e := json.Unmarshal(b, &raw); e != nil {
			return e
		}
		v := make([]int64, len(raw))
		for i, x := range raw {
			a := string(x)
			if len(a) > 0 && a[0] == '"' {
				if e := json.Unmarshal(x, &a); e != nil {
					return e
				}
			}
			p, ok := new(big.Rat).SetString(a)
			if !ok || !p.IsInt() || !p.Num().IsInt64() {
				return fmt.Errorf("non-exact SQL cell %s", x)
			}
			v[i] = p.Num().Int64()
		}
		rows = append(rows, v)
		return nil
	})
	return rows, e
}
func ref5668(r *RecordsRoot) SQLFrom {
	return SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
}
func TestNativeTemporalRelation5668(t *testing.T) {
	raw := [][]triple5668{load5668(t, os.Getenv("ZS_FIRST5668")), load5668(t, os.Getenv("ZS_LAST5668"))}
	want := []map[uint64]*degrees5668{oracle5668(raw[0]), oracle5668(raw[1])}
	verts := map[uint64]bool{}
	for _, m := range want {
		for v := range m {
			verts[v] = true
		}
	}
	ids := make([]uint64, 0, len(verts))
	for v := range verts {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := GraphSchema{EdgeProperties: []typedFieldJSON{{Name: "valid_from", Type: TypedType{Kind: TypedInt64}}, {Name: "valid_to", Type: TypedType{Kind: TypedInt64}}}}
	for i := 1; i <= 4; i++ {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", i)})
	}
	r, e := s.GraphCreate(&schema, "actual CAIDA observations")
	if e != nil {
		t.Fatal(e)
	}
	g, e := s.GraphOpen(r.ID, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f1, _ := g.def.property(gphEdges)("valid_from")
	f2, _ := g.def.property(gphEdges)("valid_to")
	g.Close()
	if f1 == 0 || f2 == 0 {
		t.Fatal("fields")
	}
	vi, at, epoch := 0, 0, 0
	res, e := s.GraphLoad(t.Context(), r.ID, func() (*GraphItem, error) {
		if vi < len(ids) {
			id := ids[vi]
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}
		for epoch < 2 && at == len(raw[epoch]) {
			epoch++
			at = 0
		}
		if epoch == 2 {
			return nil, nil
		}
		x := raw[epoch][at]
		at++
		return &GraphItem{Edge: &GraphElement{From: GraphID(x.a), To: GraphID(x.b), Type: fmt.Sprintf("rel%d", x.typ), Set: []TypedCell{{f1, TypedInt(int64(epoch))}, {f2, TypedInt(int64(epoch + 1))}}}}, nil
	}, GraphLoadOptions{Expect: r.Gen, Memory: 96 << 20})
	if e != nil || !res.Committed || res.Edges != uint64(len(raw[0])+len(raw[1])) {
		t.Fatal("graph load", e)
	}
	r = res.Root
	p, e := s.GraphCheck(r.ID, r.Gen)
	if e != nil || p.Edges != res.Edges {
		t.Fatal("graph proof", e)
	}
	a, e := s.TemporalCreate(t.Context(), r.ID, r.Gen, TemporalDef{Kind: "result", Measures: []string{"degrees"}}, "0")
	if e != nil {
		t.Fatal(e)
	}
	root0 := a.Root
	b, e := s.TemporalRefresh(t.Context(), root0.ID, TemporalRefreshOptions{Generation: r.Gen, At: "1", Expect: root0.Gen})
	if e != nil {
		t.Fatal(e)
	}
	root1 := b.Root
	full, e := s.TemporalCreate(t.Context(), r.ID, r.Gen, TemporalDef{Kind: "result"}, "1")
	if e != nil {
		t.Fatal(e)
	}
	rootFull := full.Root
	var roots = [2]*RecordsRoot{root0, root1}
	for epoch, z := range roots {
		ch, e := s.TemporalVerify(t.Context(), z.ID, z.Gen)
		if e != nil || ch == nil {
			t.Fatal("temporal verify", e)
		}
		rd, e := s.TemporalOpen(z.ID, z.Gen)
		if e != nil {
			t.Fatal(e)
		}
		seen := 0
		e = rd.Vertices(nil, func(v *TemporalVertex) error {
			w, ok := want[epoch][v.ID]
			if !ok || w.out != v.Out || w.in != v.In || int64(len(w.near)) != v.Neighbours {
				return fmt.Errorf("native source oracle")
			}
			seen++
			return nil
		})
		rd.Close()
		if e != nil || seen != len(want[epoch]) {
			t.Fatal("temporal rows", e, seen, len(want[epoch]))
		}
		// Existing schema-declared opaque key queries are a supported legacy path,
		// including temporal metadata/index keys and binary vertex values.
		legacy := &RecordsQuery{Version: 1, From: RecordsAt{z.ID, z.Gen, fmt.Sprintf("%x", z.Commitment())}, Fields: []tqField{{Name: "rawkey", Type: TypedType{Kind: TypedBinary}, Key: 1}}, Select: []string{"rawkey"}, Limit: 13}
		seenLegacy := 0
		_, e = s.RecordsQuery(t.Context(), legacy, func(_ *QueryResult, row *QueryRow) (bool, error) {
			if len(row.vals) != 1 || row.vals[0].State != TypedPresent || len(row.vals[0].B) == 0 {
				return true, fmt.Errorf("legacy raw key")
			}
			seenLegacy++
			return false, nil
		})
		if e != nil || seenLegacy != 13 {
			t.Fatal("legacy declared raw key query", e, seenLegacy)
		}
		f := ref5668(z)
		f.Fields = legacy.Fields
		rows, e := sql5668(t, s, "SELECT COUNT(*) FROM x", map[string]SQLFrom{"x": f})
		if e != nil || len(rows) != 1 || len(rows[0]) != 1 || rows[0][0] != z.Records {
			t.Fatal("legacy declared SQL count", rows, e, z.Records)
		}
		q := &RecordsQuery{Version: 1, From: RecordsAt{z.ID, z.Gen, fmt.Sprintf("%x", z.Commitment())}, Select: []string{"id", "outdegree"}, Order: []QueryOrder{{Field: "id", Desc: true}}, Limit: 17}
		sorted := make([]uint64, 0, len(want[epoch]))
		for v := range want[epoch] {
			sorted = append(sorted, v)
		}
		slices.Sort(sorted)
		slices.Reverse(sorted)
		var got []uint64
		for range 2 {
			v, e := s.RecordsQuery(t.Context(), q, func(_ *QueryResult, row *QueryRow) (bool, error) {
				if len(row.vals) != 2 {
					return false, fmt.Errorf("row shape")
				}
				id := row.vals[0].Uint()
				if w := want[epoch][id]; w == nil || w.out != row.vals[1].Int() {
					return false, fmt.Errorf("selected value")
				}
				got = append(got, id)
				return false, nil
			})
			if e != nil || v.Next == "" {
				t.Fatal("page", e)
			}
			q.After = v.Next
		}
		if !slices.Equal(got, sorted[:34]) {
			t.Fatal("ordered pages")
		}
		q = &RecordsQuery{Version: 1, From: RecordsAt{z.ID, z.Gen, fmt.Sprintf("%x", z.Commitment())}, Aggregate: []QueryAggregate{{Op: "count"}}}
		v, e := s.RecordsQuery(t.Context(), q, func(_ *QueryResult, _ *QueryRow) (bool, error) { return false, fmt.Errorf("aggregate row") })
		if e != nil || v.Stats.Selected != int64(len(want[epoch])) || v.Stats.Path != "count" {
			t.Fatal("exact metadata count", v, e)
		}
	}
	var count, sum, delta int64
	for v, a := range want[0] {
		if b := want[1][v]; b != nil {
			count++
			sum += a.out
			delta += b.out - a.out
		}
	}
	from := map[string]SQLFrom{"a": ref5668(root0), "b": ref5668(root1)}
	rows, e := sql5668(t, s, "SELECT COUNT(*), SUM(a.outdegree), SUM(b.outdegree-a.outdegree) FROM a JOIN b ON a.id=b.id", from)
	if e != nil || len(rows) != 1 || !slices.Equal(rows[0], []int64{count, sum, delta}) {
		t.Fatal("native temporal SQL join", rows, e, count, sum, delta)
	}
	var first uint64 = ^uint64(0)
	for id := range want[1] {
		first = min(first, id)
	}
	fr, e := s.TemporalOpen(rootFull.ID, rootFull.Gen)
	if e != nil {
		t.Fatal(e)
	}
	v, ok, e := fr.Vertex(first)
	fr.Close()
	if e != nil || !ok {
		t.Fatal(e)
	}
	ch, e := s.TemporalVerify(t.Context(), rootFull.ID, rootFull.Gen)
	if e != nil || ch == nil {
		t.Fatal("full measures verify", e)
	}
	f := map[string]SQLFrom{"x": ref5668(rootFull)}
	rows, e = sql5668(t, s, fmt.Sprintf("SELECT id,outdegree,indegree,neighbours,triangles,component FROM x WHERE id=%d", first), f)
	if e != nil || len(rows) != 1 || !slices.Equal(rows[0], []int64{int64(first), v.Out, v.In, v.Neighbours, v.Triangles, int64(v.Component)}) {
		t.Fatal("optional columns", rows, e, v)
	}
	if _, e = sql5668(t, s, "SELECT triangles FROM x", map[string]SQLFrom{"x": ref5668(root0)}); e == nil {
		t.Fatal("uncomputed optional field exposed")
	}
	bad := ref5668(root0)
	bad.Commitment = strings.Repeat("0", 64)
	if _, e = sql5668(t, s, "SELECT COUNT(*) FROM x", map[string]SQLFrom{"x": bad}); e == nil {
		t.Fatal("wrong result commitment accepted")
	}
	// Existing ordinary opaque JSON remains unchanged.
	j, e := s.RecordsCreate("ordinary JSON")
	if e != nil {
		t.Fatal(e)
	}
	jr, e := s.RecordsCommit(j.ID, &RecordBatch{Expect: j.Gen, Ops: []RecordOp{{Op: "put", Key: "x", Value: []byte("{\"v\":3}")}}})
	if e != nil || !jr.Committed {
		t.Fatal(e)
	}
	q := &RecordsQuery{Version: 1, From: RecordsAt{jr.Root.ID, jr.Root.Gen, fmt.Sprintf("%x", jr.Root.Commitment())}, Fields: []tqField{{Name: "v", Type: TypedType{Kind: TypedInt64}}}}
	var value int64
	_, e = s.RecordsQuery(t.Context(), q, func(_ *QueryResult, r *QueryRow) (bool, error) { value = r.vals[0].Int(); return false, nil })
	if e != nil || value != 3 {
		t.Fatal("ordinary row", e, value)
	}
	t.Logf("actual source edges%d resultRows%d/%d joins%v optional native measures exact historical paging/metadata count/ordinary JSON/refusal", res.Edges, len(want[0]), len(want[1]), []int64{count, sum, delta})
}
