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

type met5428 struct{ groups, known, unknown, leaves, coarseSkip, exactSkip, decoded, rows, logical int64 }
type pair5428 struct {
	id int64
	n  int
}

func exactJoin5428(ctx context.Context, s *Store, root *RecordsRoot, held map[int64]int) ([]pair5428, met5428, error) {
	var m met5428
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		return nil, m, e
	}
	defer rd.Close()
	if rd.root.Commitment() != root.Commitment() {
		return nil, m, fmt.Errorf("root mismatch")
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
	id, v := -1, -1
	for i, f := range fs {
		switch f.Name {
		case "id":
			id = i
		case "v":
			v = i
		}
	}
	if id < 0 || v < 0 || fs[id].Type.Kind != TypedInt64 || fs[v].Type.Kind != TypedInt64 {
		return nil, m, fmt.Errorf("profile")
	}
	keys := make([]int64, 0, len(held))
	for k, n := range held {
		if n <= 0 {
			return nil, m, fmt.Errorf("held multiplicity")
		}
		keys = append(keys, k)
	}
	slices.Sort(keys)
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	var result []pair5428
	defer s.beginRead()()
	e = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		m.groups++
		var facts *qpGroup
		if g.facts {
			facts = s.qpGroupOf(qpFactKey{g.sum, ids[v]}, len(g.node.kids))
		}
		if facts == nil {
			m.unknown++
		} else {
			m.known++
		}
		for j := from; j < to; j++ {
			m.leaves++
			skip := len(keys) == 0
			coarse := skip
			if !skip && facts != nil {
				f := facts.leaves[j]
				if !f.open {
					if f.n[TypedPresent] == 0 {
						skip = true
						coarse = true
					} else {
						lo, tail, ok := typedReadOrder([]byte(f.lo), fs[v].Type)
						hi, tail2, ok2 := typedReadOrder([]byte(f.hi), fs[v].Type)
						if ok && ok2 && len(tail) == 0 && len(tail2) == 0 && lo.State == TypedPresent && hi.State == TypedPresent {
							a, b := lo.Int(), hi.Int()
							coarse = b < keys[0] || a > keys[len(keys)-1]
							at, _ := slices.BinarySearch(keys, a)
							skip = at == len(keys) || keys[at] > b
						}
					}
				}
			}
			if coarse {
				m.coarseSkip++
			}
			if skip {
				m.exactSkip++
				continue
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
			z = max(a, z)
			m.decoded++
			m.rows += int64(z - a)
			m.logical += int64(ref.n)
			sample := &qpSample{ids: all, large: map[int][2]int64{}}
			sample.b = tqBatch{keys: node.keys[a:z], rows: node.vals[a:z], cols: make([]tqCol, len(fs)), have: make([]bool, len(fs))}
			if e = sample.decode(src, []int{id, v}); e != nil {
				return e
			}
			for i := 0; i < z-a; i++ {
				if sample.b.cols[v].state[i] != TypedPresent {
					continue
				}
				a := int64(sample.b.cols[v].n[i].lo)
				if n := held[a]; n > 0 {
					result = append(result, pair5428{int64(sample.b.cols[id].n[i].lo), n})
				}
			}
		}
		return nil
	})
	slices.SortFunc(result, func(a, b pair5428) int {
		if a.id < b.id {
			return -1
		}
		if a.id > b.id {
			return 1
		}
		return 0
	})
	return result, m, e
}
func TestNativeDynamicJoinFactRange5428(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5428"))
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
		V                              int64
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
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema, hs TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"pos","type":"int64"},{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"v","type":"int64","nullable":true}],"key":["pos"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &hs); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	sorted := slices.Clone(order)
	slices.SortFunc(sorted, func(a, b int) int {
		if rows[a].V < rows[b].V {
			return -1
		}
		if rows[a].V > rows[b].V {
			return 1
		}
		return a - b
	})
	op := func(pos, id, at int, kind string) json.RawMessage {
		x := rows[at]
		var val any = x.V
		if id%97 == 0 {
			val = nil
		}
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"pos": pos, "id": id, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "v": val}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	type cohort struct {
		name string
		root *RecordsRoot
		held map[int64]int
	}
	var cs []cohort
	for _, name := range []string{"cluster", "scattered", "duplicate", "empty"} {
		r, e := s.TypedCreate(&hs, name)
		if e != nil {
			t.Fatal(e)
		}
		h := map[int64]int{}
		q := &TypedBatch{}
		if name != "empty" {
			for i := 0; i < 64; i++ {
				var at int
				switch name {
				case "cluster":
					at = sorted[len(rows)/2+i]
				case "scattered":
					at = sorted[i*(len(rows)-1)/63]
				case "duplicate":
					at = sorted[len(rows)/3+i%4]
				}
				v := rows[at].V
				h[v]++
				b, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "v": v}})
				if e != nil {
					t.Fatal(e)
				}
				q.Raw = append(q.Raw, b)
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
		}
		hr, e := s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		cs = append(cs, cohort{name, hr, h})
	}
	for _, layout := range []string{"natural", "ordered-value"} {
		ids := order
		if layout == "ordered-value" {
			ids = sorted
		}
		p, e := s.TypedCreate(&schema, layout)
		if e != nil {
			t.Fatal(e)
		}
		for at := 0; at < len(ids); at += 256 {
			q := &TypedBatch{}
			for j := at; j < min(at+256, len(ids)); j++ {
				q.Raw = append(q.Raw, op(j, ids[j], ids[j], "insert"))
			}
			if _, e = s.TypedCommit(p.ID, q); e != nil {
				t.Fatal(e)
			}
		}
		root, e := s.RecordsRootAt(p.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
			t.Fatal("native facts analyze", e)
		}
		for epoch := 0; epoch < 2; epoch++ {
			if epoch == 1 {
				q := &TypedBatch{}
				for i := 0; i < 32; i++ {
					j := i * 659 % len(ids)
					q.Raw = append(q.Raw, op(j, ids[j], (ids[j]+1234)%len(rows), "put"))
				}
				if _, e = s.TypedCommit(p.ID, q); e != nil {
					t.Fatal(e)
				}
				root, e = s.RecordsRootAt(p.ID, 0)
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, c := range cs {
				st := time.Now()
				got, m, e := exactJoin5428(ctx, s, root, c.held)
				elapsed := time.Since(st)
				if e != nil {
					t.Fatal("native facts", layout, c.name, e)
				}
				var want []pair5428
				st = time.Now()
				_, e = s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: "select p.id,count(*) n from p join h on p.v=h.v group by p.id order by p.id", From: map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, "h": {Records: c.root.ID, Generation: c.root.Gen, Commitment: fmt.Sprintf("%x", c.root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error {
					var v []int64
					if e := json.Unmarshal(b, &v); e != nil {
						return e
					}
					if len(v) != 2 {
						return fmt.Errorf("join row arity")
					}
					want = append(want, pair5428{v[0], int(v[1])})
					return nil
				})
				full := time.Since(st)
				if e != nil || !slices.Equal(got, want) {
					t.Fatal("join exact", layout, epoch, c.name, len(got), len(want), e)
				}
				t.Logf("layout%s epoch%d cohort%s groups%d known%d unknown%d leaves%d coarseSkip%d exactSkip%d decoded%d rows%d logical%d matching%d probeNs%d nativeJoinNs%d", layout, epoch, c.name, m.groups, m.known, m.unknown, m.leaves, m.coarseSkip, m.exactSkip, m.decoded, m.rows, m.logical, len(got), elapsed.Nanoseconds(), full.Nanoseconds())
			}
		}
	}
}
