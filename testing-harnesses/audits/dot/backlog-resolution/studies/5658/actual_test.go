package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

type arc5658 struct{ a, b, l int }
type count5658 map[int]uint64
type entry5658 struct {
	v int
	n uint64
}

func load5658(t *testing.T, p string) ([]arc5658, int, int) {
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = 9
	ids, ls := map[int]int{}, map[int]int{}
	var es []arc5658
	seen := map[arc5658]bool{}
	skip := 0
	for {
		v, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		a, e1 := strconv.Atoi(v[3])
		b, e2 := strconv.Atoi(v[5])
		l, e3 := strconv.Atoi(v[1])
		h, e4 := strconv.Atoi(v[7])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || a == b || h != 0 {
			skip++
			continue
		}
		for _, v := range []int{a, b} {
			if _, ok := ids[v]; !ok {
				ids[v] = len(ids)
			}
		}
		if _, ok := ls[l]; !ok {
			ls[l] = len(ls)
		}
		x := arc5658{ids[a], ids[b], ls[l]}
		if seen[x] {
			t.Fatal("source duplicate")
		}
		seen[x] = true
		es = append(es, x)
	}
	if len(es) != 66753 || len(ids) != 3246 || len(ls) != 547 || skip != 910 {
		t.Fatal("source geometry")
	}
	return es, len(ids), len(ls)
}
func cmp5658(a, b arc5658) int {
	if a.l != b.l {
		return a.l - b.l
	}
	if a.a != b.a {
		return a.a - b.a
	}
	return a.b - b.b
}
func setup5658(t *testing.T) (*Store, *RecordsRoot, *AdjResult, []arc5658, int, int) {
	t.Helper()
	es, n, L := load5658(t, os.Getenv("ZS_ROUTE5658"))
	schema := GraphSchema{}
	for i := range L {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("air%04d", i)})
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	g, e := s.GraphCreate(&schema, "actual airline rare types")
	if e != nil {
		t.Fatal(e)
	}
	vi, ei := 0, 0
	res, e := s.GraphLoad(t.Context(), g.ID, func() (*GraphItem, error) {
		if vi < n {
			id := uint64(vi)
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}
		if ei == len(es) {
			return nil, nil
		}
		v := es[ei]
		ei++
		return &GraphItem{Edge: &GraphElement{From: GraphID(uint64(v.a)), To: GraphID(uint64(v.b)), Type: fmt.Sprintf("air%04d", v.l)}}, nil
	}, GraphLoadOptions{Expect: g.Gen, Memory: 96 << 20})
	if e != nil || !res.Committed || res.Edges != uint64(len(es)) {
		t.Fatal("graph", e)
	}
	g = res.Root
	p, e := s.GraphCheck(g.ID, g.Gen)
	if e != nil || p.Edges != uint64(len(es)) {
		t.Fatal("graph proof", e)
	}
	ix, e := s.AdjCreate(AdjacencyDef{Source: g.ID}, AdjRefreshOptions{})
	if e != nil {
		t.Fatal(e)
	}
	pr, e := s.AdjVerify(t.Context(), ix.ID, ix.Root.Gen)
	if e != nil || pr.Edges != int64(len(es)) {
		t.Fatal("adj proof", e)
	}
	return s, g, ix, es, n, L
}
func counts5658(es []arc5658, n, L int) (in, out []count5658, by [][]arc5658) {
	in = make([]count5658, n)
	out = make([]count5658, n)
	by = make([][]arc5658, L)
	for i := range n {
		in[i] = count5658{}
		out[i] = count5658{}
	}
	for _, v := range es {
		in[v.b][v.l]++
		out[v.a][v.l]++
		by[v.l] = append(by[v.l], v)
	}
	return
}
func rareQueries5658(es []arc5658, n, L int) [][4]int {
	in, out, by := counts5658(es, n, L)
	var q [][4]int
	for l, rows := range by {
		if len(rows) > 3 || len(rows) == 0 {
			continue
		}
		v := rows[0]
		a, b := L, L
		for k := range in[v.a] {
			a = min(a, k)
		}
		for k := range out[v.b] {
			b = min(b, k)
		}
		if a == L || b == L {
			continue
		}
		var w uint64
		for _, v := range rows {
			w += in[v.a][a] * out[v.b][b]
		}
		if w > 0 && w < 5000 {
			q = append(q, [4]int{a, l, b, int(w)})
			if len(q) == 16 {
				break
			}
		}
	}
	return q
}
func runQueries5658(t *testing.T, s *Store, g *RecordsRoot, qs [][4]int) (int64, int) {
	t.Helper()
	old := mwForce
	mwForce = 2
	defer func() { mwForce = old }()
	st := time.Now()
	count := 0
	for _, q := range qs {
		sql := fmt.Sprintf("SELECT COUNT(*) FROM GRAPH_TABLE (g MATCH p = WALK (a)-[e IS air%04d]->(b)-[f IS air%04d]->(c)-[h IS air%04d]->(d) COLUMNS (a._id AS id))", q[0], q[1], q[2])
		var got []int64
		end, e := s.SQL(t.Context(), &SQLRequest{Version: 1, SQL: sql, From: map[string]SQLFrom{"g": {Records: g.ID, Generation: g.Gen, Commitment: fmt.Sprintf("%x", g.Commitment())}}, Memory: 96 << 20}, func(*SQLHead) error { return nil }, func(b []byte) error { return json.Unmarshal(b, &got) })
		if e != nil || len(got) != 1 || got[0] != int64(q[3]) {
			t.Fatal("exact query", q, got, e)
		}
		if end != nil && len(end.Stats) > 0 && bytesContains5658(end.Stats, []byte("by variable")) {
			count++
		}
	}
	return time.Since(st).Nanoseconds(), count
}
func bytesContains5658(b, p []byte) bool { return strings.Contains(string(b), string(p)) }
func TestRareTypePlan5658(t *testing.T) {
	s, g, _, es, n, L := setup5658(t)
	defer s.Close()
	qs := rareQueries5658(es, n, L)
	if len(qs) != 16 {
		t.Fatal("rare coverage", len(qs))
	}
	var times [3]int64
	var meets [3]int
	for i := range 3 {
		times[i], meets[i] = runQueries5658(t, s, g, qs)
	}
	t.Logf("actual queries%d coldNs%d warmNs%d/%d meetStats%d/%d/%d exact", len(qs), times[0], times[1], times[2], meets[0], meets[1], meets[2])
}
