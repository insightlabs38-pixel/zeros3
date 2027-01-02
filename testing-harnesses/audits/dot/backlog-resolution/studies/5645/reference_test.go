package main

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type arc struct {
	to  int
	typ int
}
type graph struct {
	g     [][]arc
	out   [][]int
	ids   []int
	edges int
}
type triple struct{ a, b, l int }

func load(p string) graph {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	var s *bufio.Scanner
	if strings.HasSuffix(p, ".gz") {
		z, e := gzip.NewReader(f)
		if e != nil {
			panic(e)
		}
		defer z.Close()
		s = bufio.NewScanner(z)
	} else {
		s = bufio.NewScanner(f)
	}
	m := map[int]bool{}
	var es []triple
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		a := strings.Fields(v)
		if len(a) < 2 || len(a) > 3 {
			panic(v)
		}
		u, e := strconv.Atoi(a[0])
		w, e2 := strconv.Atoi(a[1])
		l := 0
		if len(a) == 3 {
			q, e := strconv.Atoi(a[2])
			if e != nil {
				panic(e)
			}
			l = q + 2
		}
		if e != nil || e2 != nil {
			panic("source")
		}
		m[u], m[w] = true, true
		es = append(es, triple{u, w, l})
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	var ids []int
	for v := range m {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	at := map[int]int{}
	for i, v := range ids {
		at[v] = i
	}
	g := graph{g: make([][]arc, len(ids)), out: make([][]int, len(ids)), ids: ids, edges: len(es)}
	for _, e := range es {
		a, b := at[e.a], at[e.b]
		g.g[a] = append(g.g[a], arc{b, e.l})
	}
	for i, a := range g.g {
		slices.SortFunc(a, func(x, y arc) int {
			if x.to != y.to {
				return x.to - y.to
			}
			return x.typ - y.typ
		})
		for _, e := range a {
			if len(g.out[i]) == 0 || g.out[i][len(g.out[i])-1] != e.to {
				g.out[i] = append(g.out[i], e.to)
			}
		}
	}
	return g
}

type degree5634 struct{ o, i, n int64 }
type source5634 struct {
	r, typed *RecordsRoot
	rows     map[uint64]degree5634
}

func TestTemporalRelationLab5645(t *testing.T) {
	old := tqTemporalLab5634
	defer func() { tqTemporalLab5634 = old }()
	tqTemporalLab5634 = true
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	paths := []string{os.Getenv("ZS_FIRST5634"), os.Getenv("ZS_LAST5634")}
	var src []source5634
	for _, p := range paths {
		g := load(p)
		n := len(g.ids)
		wanted := map[uint64]degree5634{}
		near := map[uint64]map[uint64]bool{}
		add := func(a, b uint64) {
			if near[a] == nil {
				near[a] = map[uint64]bool{}
			}
			near[a][b] = true
		}
		for a, es := range g.g {
			for _, b := range es {
				x, y := uint64(g.ids[a]), uint64(g.ids[b.to])
				v := wanted[x]
				v.o++
				wanted[x] = v
				v = wanted[y]
				v.i++
				wanted[y] = v
				if x != y {
					add(x, y)
					add(y, x)
				}
			}
		}
		for k, v := range wanted {
			v.n = int64(len(near[k]))
			wanted[k] = v
		}
		schema := GraphSchema{}
		for i := 1; i <= 4; i++ {
			schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", i)})
		}
		r, e := s.GraphCreate(&schema, "actual temporal result source")
		if e != nil {
			t.Fatal(e)
		}
		var vi, a, at int
		next := func() (*GraphItem, error) {
			if vi < n {
				id := uint64(g.ids[vi])
				vi++
				return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
			}
			for a < n {
				if at == len(g.g[a]) {
					a++
					at = 0
					continue
				}
				b := g.g[a][at]
				at++
				return &GraphItem{Edge: &GraphElement{Type: fmt.Sprintf("rel%d", b.typ), From: GraphID(uint64(g.ids[a])), To: GraphID(uint64(g.ids[b.to]))}}, nil
			}
			return nil, nil
		}
		res, e := s.GraphLoad(t.Context(), r.ID, next, GraphLoadOptions{Expect: r.Gen, Memory: 96 << 20})
		if e != nil || !res.Committed || res.Edges != uint64(g.edges) {
			t.Fatal(e)
		}
		r = res.Root
		ch, e := s.GraphCheck(r.ID, r.Gen)
		if e != nil || ch.Edges != uint64(g.edges) {
			t.Fatal("graph proof", e)
		}
		note := fmt.Sprintf("temporal-lab-v1:%s@%d:%x:%s", r.ID, r.Gen, r.Commitment(), p)
		cr, e := s.RecordsCreate("compact temporal result reference")
		if e != nil {
			t.Fatal(e)
		}
		b := &RecordBatch{Expect: cr.Gen, Note: note}
		var ids []uint64
		for k := range wanted {
			ids = append(ids, k)
		}
		slices.Sort(ids)
		for _, id := range ids {
			v := wanted[id]
			a := binary.AppendUvarint(nil, uint64(v.o))
			a = binary.AppendUvarint(a, uint64(v.i))
			a = binary.AppendUvarint(a, uint64(v.n))
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: string(gphAppendID([]byte("\x30"), id)), Value: a})
		}
		st := time.Now()
		cres, e := s.RecordsCommit(cr.ID, b)
		compactNs := time.Since(st).Nanoseconds()
		if e != nil || !cres.Committed {
			t.Fatal("compact", e)
		}
		cr = cres.Root
		ts := &TypedSchema{}
		if e = ts.UnmarshalJSON([]byte(`{"fields":[{"name":"id","type":"uint64"},{"name":"outdegree","type":"int64"},{"name":"indegree","type":"int64"},{"name":"neighbours","type":"int64"}],"key":["id"]}`)); e != nil {
			t.Fatal(e)
		}
		tr, e := s.TypedCreate(ts, "typed materialized reference")
		if e != nil {
			t.Fatal(e)
		}
		var f [3]uint32
		for i, k := range []string{"outdegree", "indegree", "neighbours"} {
			p, ok := ts.Field(k)
			if !ok {
				t.Fatal("field")
			}
			f[i] = p.ID
		}
		tb := &TypedBatch{Expect: tr.Gen, Note: "typed-reference:" + note}
		for _, id := range ids {
			v := wanted[id]
			tb.Ops = append(tb.Ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(id)}, Set: []TypedCell{{f[0], TypedInt(v.o)}, {f[1], TypedInt(v.i)}, {f[2], TypedInt(v.n)}}})
		}
		st = time.Now()
		tres, e := s.TypedCommit(tr.ID, tb)
		typedNs := time.Since(st).Nanoseconds()
		if e != nil || !tres.Committed {
			t.Fatal("typed", e)
		}
		tr = tres.Root
		src = append(src, source5634{cr, tr, wanted})
		t.Logf("actual graph vertices%d edges%d resultRows%d compactNodeB%d compactValueB%d typedNodeB%d typedValueB%d compactNs%d typedNs%d", n, g.edges, len(wanted), cres.NodeBytes, cr.ValueBytes, tres.NodeBytes, tr.ValueBytes, compactNs, typedNs)
	}
	var count, sum, delta int64
	for id, a := range src[0].rows {
		if b, ok := src[1].rows[id]; ok {
			count++
			sum += a.o
			delta += b.o - a.o
		}
	}
	var first uint64
	for id := range src[0].rows {
		if first == 0 || id < first {
			first = id
		}
	}
	a0 := src[0].rows[first]
	query := func(sql string, from map[string]SQLFrom) ([][]int64, int64, error) {
		q := &SQLRequest{Version: 1, SQL: sql, From: from, Memory: 64 << 20}
		var rows [][]int64
		st := time.Now()
		_, e := s.SQL(t.Context(), q, func(*SQLHead) error { return nil }, func(b []byte) error {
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
					return fmt.Errorf("non-exact integral SQL cell %s", x)
				}
				v[i] = p.Num().Int64()
			}
			rows = append(rows, v)
			return nil
		})
		return rows, time.Since(st).Nanoseconds(), e
	}
	for _, compact := range []bool{false, true} {
		from := map[string]SQLFrom{}
		for i, x := range src {
			r := x.typed
			if compact {
				r = x.r
			}
			from[[]string{"a", "b"}[i]] = SQLFrom{Records: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment())}
		}
		for i, tc := range []struct {
			sql  string
			want []int64
		}{
			{"SELECT COUNT(*), SUM(a.outdegree), SUM(b.outdegree-a.outdegree) FROM a JOIN b ON a.id=b.id", []int64{count, sum, delta}},
			{fmt.Sprintf("SELECT id,outdegree,indegree,neighbours FROM a WHERE id=%d", first), []int64{int64(first), a0.o, a0.i, a0.n}},
		} {
			rows, ns, e := query(tc.sql, from)
			if e != nil || len(rows) != 1 || !slices.Equal(rows[0], tc.want) {
				t.Fatal("exact temporal relation", compact, i, rows, tc.want, e)
			}
			t.Logf("compact%t query%d result%v ns%d exact", compact, i, rows[0], ns)
		}
		bad := from["a"]
		bad.Commitment = strings.Repeat("0", 64)
		from["a"] = bad
		if _, _, e := query("SELECT COUNT(*) FROM a", from); e == nil {
			t.Fatal("wrong source commitment")
		}
	}
}
