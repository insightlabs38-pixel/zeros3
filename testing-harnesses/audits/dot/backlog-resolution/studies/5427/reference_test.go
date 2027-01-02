package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type agg5427 struct {
	count, present int64
	lo, hi         int64
}
type met5427 struct{ groups, reused, rebuilt, leaves, rows, logical int64 }

func add5427(a *agg5427, f qpFact, typ TypedType) error {
	if f.open {
		return fmt.Errorf("unbounded facts")
	}
	a.count += int64(f.n[0]) + int64(f.n[1]) + int64(f.n[2])
	if f.n[TypedPresent] == 0 {
		return nil
	}
	lo, tail, ok := typedReadOrder([]byte(f.lo), typ)
	if !ok || len(tail) != 0 || lo.State != TypedPresent {
		return fmt.Errorf("lower order code")
	}
	hi, tail, ok := typedReadOrder([]byte(f.hi), typ)
	if !ok || len(tail) != 0 || hi.State != TypedPresent {
		return fmt.Errorf("upper order code")
	}
	if a.present == 0 || lo.Int() < a.lo {
		a.lo = lo.Int()
	}
	if a.present == 0 || hi.Int() > a.hi {
		a.hi = hi.Int()
	}
	a.present += int64(f.n[TypedPresent])
	return nil
}
func factAgg5427(ctx context.Context, s *Store, root *RecordsRoot, names []string) ([]agg5427, met5427, error) {
	var m met5427
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		return nil, m, e
	}
	defer rd.Close()
	if rd.root.Commitment() != root.Commitment() {
		return nil, m, fmt.Errorf("root identity")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return nil, m, e
	}
	ids, all, e := qpIDs(src)
	if e != nil {
		return nil, m, e
	}
	fs := src.fields()
	want := []int{}
	for _, name := range names {
		f := slices.IndexFunc(fs, func(f tqField) bool { return f.Name == name })
		if f < 0 || fs[f].Type.Kind != TypedInt64 {
			return nil, m, fmt.Errorf("integer profile")
		}
		want = append(want, f)
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	out := make([]agg5427, len(want))
	defer s.beginRead()()
	e = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		m.groups++
		groups := make([]*qpGroup, len(want))
		var need []int
		for i, f := range want {
			if g.facts {
				groups[i] = s.qpGroupOf(qpFactKey{g.sum, ids[f]}, len(g.node.kids))
			}
			if groups[i] == nil {
				need = append(need, f)
				groups[i] = &qpGroup{leaves: make([]qpFact, len(g.node.kids))}
			}
		}
		if len(need) == 0 {
			m.reused++
		} else {
			m.rebuilt++
			for j := from; j < to; j++ {
				if e := ctx.Err(); e != nil {
					return e
				}
				ref := g.node.kids[j]
				node, e := s.mapNode(recMap, ref)
				if e != nil {
					return e
				}
				a, _ := slices.BinarySearch(node.keys, part.lo)
				z := len(node.keys)
				if part.hi != "" {
					z, _ = slices.BinarySearch(node.keys, part.hi)
				}
				whole := (a == 0 || node.keys[a-1] < l.part) && (z == len(node.keys) || !bytes.HasPrefix([]byte(node.keys[z]), []byte(l.part)))
				if !whole {
					return fmt.Errorf("nonwhole row leaf")
				}
				z = max(a, z)
				m.leaves++
				m.rows += int64(z - a)
				m.logical += int64(ref.n)
				sample := &qpSample{ids: all, large: map[int][2]int64{}}
				sample.b = tqBatch{keys: node.keys[a:z], rows: node.vals[a:z], cols: make([]tqCol, len(fs)), have: make([]bool, len(fs))}
				if e = sample.decode(src, need); e != nil {
					return e
				}
				for _, f := range need {
					i := slices.Index(want, f)
					groups[i].leaves[j] = qpFactOf(fs[f].Type, fs[f].class, &sample.b.cols[f], 0, z-a)
				}
			}
			if g.facts {
				for _, f := range need {
					i := slices.Index(want, f)
					s.qpGroupPut(qpFactKey{g.sum, ids[f]}, groups[i])
				}
			}
		}
		for i, f := range want {
			for j := from; j < to; j++ {
				if e := add5427(&out[i], groups[i].leaves[j], fs[f].Type); e != nil {
					return e
				}
			}
		}
		return nil
	})
	return out, m, e
}
func TestNativeHistoricalFactAggregate5427(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5427"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct {
		Project, Filename, Key, SHA256 string
		T, V                           int64
	}
	var rows []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("source", len(rows), e)
	}
	db := t.TempDir()
	s, e := OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64","nullable":true},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "historical facts ref")
	if e != nil {
		t.Fatal(e)
	}
	op := func(i, at int, kind string, makeNull bool) json.RawMessage {
		x := rows[at]
		var tv, vv any = x.T, x.V
		if makeNull {
			tv = nil
			vv = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": i, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": tv, "v": vv}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < len(rows); i += 256 {
		q := &TypedBatch{}
		for j := i; j < min(len(rows), i+256); j++ {
			q.Raw = append(q.Raw, op(j, j, "insert", j%97 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	check := func(name string, root *RecordsRoot) {
		t.Helper()
		st := time.Now()
		out, m, e := factAgg5427(ctx, s, root, []string{"t", "v"})
		delta := time.Since(st)
		if e != nil {
			t.Fatal(name, e)
		}
		want := []any{}
		if len(out) != 2 || out[0].count != out[1].count {
			t.Fatal("facts counts")
		}
		want = append(want, out[0].count)
		for _, a := range out {
			want = append(want, a.present)
			if a.present > 0 {
				want = append(want, a.lo, a.hi)
			} else {
				want = append(want, nil, nil)
			}
		}
		expected, e := json.Marshal(want)
		if e != nil {
			t.Fatal(e)
		}
		var got []byte
		st = time.Now()
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select count(*),count(t),min(t),max(t),count(v),min(v),max(v) from a", From: map[string]SQLFrom{"a": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { got = bytes.Clone(b); return nil })
		full := time.Since(st)
		if e != nil || end.Rows != 1 || !bytes.Equal(got, expected) || out[0].count != root.Rows {
			t.Fatal("native SQL facts exact", name, string(got), string(expected), e)
		}
		t.Logf("case%s generation%d rows%d groups%d reused%d rebuilt%d decodedLeaves%d decodedRows%d logicalBytes%d factNs%d fullNs%d", name, root.Gen, root.Rows, m.groups, m.reused, m.rebuilt, m.leaves, m.rows, m.logical, delta.Nanoseconds(), full.Nanoseconds())
	}
	check("cold-learn", head)
	check("warm", head)
	base := head
	for epoch := 0; epoch < 3; epoch++ {
		q := &TypedBatch{}
		for i := 0; i < 32; i++ {
			j := i + epoch*64
			if epoch == 2 {
				j = i * 659 % len(rows)
			}
			q.Raw = append(q.Raw, op(j, (j+1234)%len(rows), "put", i%7 == 0))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
		head, e = s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		check(fmt.Sprintf("changed-%d", epoch), head)
		check(fmt.Sprintf("warm-%d", epoch), head)
	}
	check("historical", base)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	check("reopened", head)
	check("historical-reopened", base)
}
