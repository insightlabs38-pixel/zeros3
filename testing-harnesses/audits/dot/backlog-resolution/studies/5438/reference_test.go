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

type met5438 struct{ groups, leaves, full, empty, decoded, rows, logical int64 }
type result5438 struct{ count, lo, hi int64 }

func (a *result5438) add(n, lo, hi int64) {
	if n == 0 {
		return
	}
	if a.count == 0 || lo < a.lo {
		a.lo = lo
	}
	if a.count == 0 || hi > a.hi {
		a.hi = hi
	}
	a.count += n
}
func rangeFact5438(ctx context.Context, s *Store, root *RecordsRoot, low, high int64) (result5438, met5438, error) {
	var a result5438
	var m met5438
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		return a, m, e
	}
	defer rd.Close()
	if rd.root.Commitment() != root.Commitment() {
		return a, m, fmt.Errorf("root identity")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return a, m, e
	}
	ids, all, e := qpIDs(src)
	if e != nil {
		return a, m, e
	}
	fs := src.fields()
	v := slices.IndexFunc(fs, func(f tqField) bool { return f.Name == "v" && f.Type.Kind == TypedInt64 })
	if v < 0 {
		return a, m, fmt.Errorf("field")
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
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
		for j := from; j < to; j++ {
			m.leaves++
			if low > high {
				m.empty++
				continue
			}
			if facts != nil {
				f := facts.leaves[j]
				if !f.open {
					if f.n[TypedPresent] == 0 {
						m.empty++
						continue
					}
					lo, tail, ok := typedReadOrder([]byte(f.lo), fs[v].Type)
					hi, tail2, ok2 := typedReadOrder([]byte(f.hi), fs[v].Type)
					if ok && ok2 && len(tail) == 0 && len(tail2) == 0 && lo.State == TypedPresent && hi.State == TypedPresent && lo.Int() <= hi.Int() {
						if hi.Int() < low || lo.Int() > high {
							m.empty++
							continue
						}
						if lo.Int() >= low && hi.Int() <= high {
							m.full++
							a.add(int64(f.n[TypedPresent]), lo.Int(), hi.Int())
							continue
						}
					}
				}
			}
			ref := g.node.kids[j]
			node, e := s.mapNode(recMap, ref)
			if e != nil {
				return e
			}
			x, _ := slices.BinarySearch(node.keys, part.lo)
			z := len(node.keys)
			if part.hi != "" {
				z, _ = slices.BinarySearch(node.keys, part.hi)
			}
			z = max(x, z)
			m.decoded++
			m.rows += int64(z - x)
			m.logical += int64(ref.n)
			sample := &qpSample{ids: all, large: map[int][2]int64{}}
			sample.b = tqBatch{keys: node.keys[x:z], rows: node.vals[x:z], cols: make([]tqCol, len(fs)), have: make([]bool, len(fs))}
			if e = sample.decode(src, []int{v}); e != nil {
				return e
			}
			for i := 0; i < z-x; i++ {
				if sample.b.cols[v].state[i] != TypedPresent {
					continue
				}
				w := int64(sample.b.cols[v].n[i].lo)
				if w >= low && w <= high {
					a.add(1, w, w)
				}
			}
		}
		return nil
	})
	return a, m, e
}
func TestNativeRangeAggregate5438(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5438"))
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
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"pos","type":"int64"},{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"v","type":"int64","nullable":true}],"key":["pos"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	candidate := os.Getenv("ZS_CANDIDATE5438") != ""
	var promoted int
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
	type bounds struct {
		name   string
		lo, hi int64
	}
	cs := []bounds{{"all", rows[sorted[0]].V, rows[sorted[len(rows)-1]].V}, {"broad", rows[sorted[len(rows)/10]].V, rows[sorted[len(rows)*9/10]].V}, {"middle", rows[sorted[len(rows)/2]].V, rows[sorted[len(rows)/2+63]].V}, {"one", rows[sorted[len(rows)/3]].V, rows[sorted[len(rows)/3]].V}, {"none", -2, -1}, {"inverted", 10, 9}}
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
		base := root
		for epoch := 0; epoch < 4; epoch++ {
			if epoch == 1 {
				if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}, nil); e != nil {
					t.Fatal(e)
				}
			}
			if epoch == 2 {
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
			if epoch == 3 {
				root = base
			}
			for _, c := range cs {
				st := time.Now()
				got, m, e := rangeFact5438(ctx, s, root, c.lo, c.hi)
				elapsed := time.Since(st)
				if e != nil {
					t.Fatal(layout, epoch, c.name, e)
				}
				var vals []any
				if got.count == 0 {
					vals = []any{int64(0), int64(0), nil, nil}
				} else {
					vals = []any{got.count, got.count, got.lo, got.hi}
				}
				want, e := json.Marshal(vals)
				if e != nil {
					t.Fatal(e)
				}
				var actual []byte
				st = time.Now()
				end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: fmt.Sprintf("select count(*),count(v),min(v),max(v) from p where v >= %d and v <= %d", c.lo, c.hi), From: map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { actual = bytes.Clone(b); return nil })
				full := time.Since(st)
				if e != nil || end.Rows != 1 || !bytes.Equal(actual, want) {
					t.Fatal("exact range", layout, epoch, c.name, string(actual), string(want), e)
				}
				var stat struct {
					Plan  *BagStats
					Scans []*sqlScanned
				}
				if e = json.Unmarshal(end.Stats, &stat); e != nil {
					t.Fatal(e)
				}
				var factPath func(*BagStats) bool
				factPath = func(b *BagStats) bool {
					if b == nil {
						return false
					}
					if b.How == "range-facts" {
						return true
					}
					for _, x := range b.Inputs {
						if factPath(x) {
							return true
						}
					}
					return false
				}
				actualPath := factPath(stat.Plan)
				if actualPath {
					promoted++
					if !candidate || len(stat.Scans) != 0 {
						t.Fatal("unexpected fast path", layout, epoch, c.name)
					}
				}
				must := candidate && epoch == 1 && layout == "ordered-value" && (c.name == "all" || c.name == "broad" || c.name == "middle" || c.name == "one")
				if must && !actualPath {
					t.Fatal("missing selective path", layout, epoch, c.name)
				}
				if actualPath && ((layout == "natural" && epoch == 1 && (c.name == "broad" || c.name == "middle")) || (epoch == 2 && c.name == "all")) {
					t.Fatal("expensive case admitted", layout, epoch, c.name)
				}
				// Same query with an independently evaluated expression aggregate forces ordinary execution.
				var ordinary []byte
				stock, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: fmt.Sprintf("select count(*),count(v),min(v),max(v),count(v+0) from p where v >= %d and v <= %d", c.lo, c.hi), From: map[string]SQLFrom{"p": {Records: root.ID, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error { ordinary = bytes.Clone(b); return nil })
				var ordered []json.RawMessage
				var ordinaryStat struct{ Plan *BagStats }
				if e != nil || stock.Rows != 1 || json.Unmarshal(ordinary, &ordered) != nil || len(ordered) != 5 || json.Unmarshal(stock.Stats, &ordinaryStat) != nil || factPath(ordinaryStat.Plan) {
					t.Fatal("ordinary query", e, string(ordinary))
				}
				check, e := json.Marshal(ordered[:4])
				if e != nil || !bytes.Equal(check, want) {
					t.Fatal("ordinary result", string(check), string(want), e)
				}
				t.Logf("case layout%s epoch%d cohort%s path%t scans%d groups%d leaves%d full%d empty%d decoded%d rows%d logical%d matching%d factNs%d nativeNs%d", layout, epoch, c.name, actualPath, len(stat.Scans), m.groups, m.leaves, m.full, m.empty, m.decoded, m.rows, m.logical, got.count, elapsed.Nanoseconds(), full.Nanoseconds())
			}
		}
	}
	if candidate && promoted == 0 {
		t.Fatal("no native range plan")
	}
	t.Log("promoted", promoted)
}
