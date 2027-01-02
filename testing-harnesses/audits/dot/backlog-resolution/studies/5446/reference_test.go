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

type agg5446 struct {
	count, present int64
	lo, hi         int64
}
type met5446 struct{ groups, parentMissing, parentLogical, leafHits, leafMisses, leaves, rows, logical int64 }
type leafFactKey5446 struct {
	node   [32]byte
	id     qpID
	lo, hi string
}
type leafCache5446 struct {
	v         map[leafFactKey5446]qpFact
	used, max int64
}

func (c *leafCache5446) put(k leafFactKey5446, f qpFact) {
	n := int64(176 + len(k.lo) + len(k.hi) + len(f.lo) + len(f.hi))
	if c.max-c.used < n {
		return
	}
	if _, ok := c.v[k]; !ok {
		c.v[k] = f
		c.used += n
	}
}

func add5446(a *agg5446, f qpFact, typ TypedType) error {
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
func factAgg5446(ctx context.Context, s *Store, root *RecordsRoot, names []string, cache *leafCache5446) ([]agg5446, met5446, error) {
	var m met5446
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
	var want []int
	for _, name := range names {
		f := slices.IndexFunc(fs, func(f tqField) bool { return f.Name == name && f.Type.Kind == TypedInt64 })
		if f < 0 {
			return nil, m, fmt.Errorf("field")
		}
		want = append(want, f)
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	out := make([]agg5446, len(want))
	defer s.beginRead()()
	e = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		m.groups++
		groups := make([]*qpGroup, len(want))
		missing := false
		for i, f := range want {
			if g.facts {
				groups[i] = s.qpGroupOf(qpFactKey{g.sum, ids[f]}, len(g.node.kids))
			}
			if groups[i] == nil {
				missing = true
			}
		}
		if missing {
			m.parentMissing++
			for j := from; j < to; j++ {
				m.parentLogical += int64(g.node.kids[j].n)
			}
		}
		for j := from; j < to; j++ {
			ref := g.node.kids[j]
			facts := make([]qpFact, len(want))
			keys := make([]leafFactKey5446, len(want))
			var need []int
			for i, f := range want {
				k := leafFactKey5446{ref.sum, ids[f], part.lo, part.hi}
				keys[i] = k
				if groups[i] != nil {
					facts[i] = groups[i].leaves[j]
					if old, ok := cache.v[k]; ok && old != facts[i] {
						return fmt.Errorf("parent and leaf fact mismatch")
					}
					cache.put(k, facts[i])
					m.leafHits++
					continue
				}
				if old, ok := cache.v[k]; ok {
					facts[i] = old
					m.leafHits++
				} else {
					need = append(need, f)
					m.leafMisses++
				}
			}
			if len(need) > 0 {
				if e := ctx.Err(); e != nil {
					return e
				}
				node, e := s.mapNode(recMap, ref)
				if e != nil {
					return e
				}
				a, _ := slices.BinarySearch(node.keys, part.lo)
				z := len(node.keys)
				if part.hi != "" {
					z, _ = slices.BinarySearch(node.keys, part.hi)
				}
				if a > z || !(a == 0 || node.keys[a-1] < l.part) || !(z == len(node.keys) || !bytes.HasPrefix([]byte(node.keys[z]), []byte(l.part))) {
					return fmt.Errorf("nonwhole leaf")
				}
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
					facts[i] = qpFactOf(fs[f].Type, fs[f].class, &sample.b.cols[f], 0, z-a)
					cache.put(keys[i], facts[i])
				}
			}
			for i, f := range want {
				if e = add5446(&out[i], facts[i], fs[f].Type); e != nil {
					return e
				}
			}
		}
		return nil
	})
	return out, m, e
}
func TestNativeLeafFactAggregate5446(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5446"))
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
	cache := &leafCache5446{v: map[leafFactKey5446]qpFact{}, max: 1 << 20}
	if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: head.ID, Generation: head.Gen, Commitment: fmt.Sprintf("%x", head.Commitment())}, nil); e != nil {
		t.Fatal(e)
	}
	check := func(name string, root *RecordsRoot) {
		t.Helper()
		st := time.Now()
		out, m, e := factAgg5446(ctx, s, root, []string{"t", "v"}, cache)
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
		t.Logf("case%s generation%d rows%d groups%d parentMissing%d parentLogical%d leafHits%d leafMisses%d decodedLeaves%d decodedRows%d logicalBytes%d cacheEntries%d cacheCharge%d factNs%d fullNs%d", name, root.Gen, root.Rows, m.groups, m.parentMissing, m.parentLogical, m.leafHits, m.leafMisses, m.leaves, m.rows, m.logical, len(cache.v), cache.used, delta.Nanoseconds(), full.Nanoseconds())
	}
	check("native-analyzed-seed", head)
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
