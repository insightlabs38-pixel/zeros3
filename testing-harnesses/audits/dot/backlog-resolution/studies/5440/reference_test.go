package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"slices"
	"testing"
	"time"
)

type pred5440 struct {
	name      string
	low, high int64
}
type key5440 struct {
	leaf      [32]byte
	id        qpID
	part      string
	low, high int64
}
type mask5440 struct {
	n     int
	words []uint64
}
type cache5440 struct {
	values      map[key5440]mask5440
	used, limit int64
}
type met5440 struct{ leaves, hits, misses, predicateLeaves, predicateRows, projectionLeaves, projectionRows, logical, emptyLeaves, fullLeaves, mixedLeaves int64 }

func (c *cache5440) put(k key5440, v mask5440) {
	charge := int64(128 + len(k.part) + len(v.words)*8)
	if c.limit-c.used < charge {
		return
	}
	if _, ok := c.values[k]; !ok {
		c.values[k] = v
		c.used += charge
	}
}
func query5440(ctx context.Context, s *Store, root *RecordsRoot, c *cache5440, preds []pred5440, union, project bool) (int64, []int64, met5440, error) {
	var m met5440
	var count int64
	var idsOut []int64
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		return 0, nil, m, e
	}
	defer rd.Close()
	if rd.root.Commitment() != root.Commitment() {
		return 0, nil, m, fmt.Errorf("root identity")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return 0, nil, m, e
	}
	ids, all, e := qpIDs(src)
	if e != nil {
		return 0, nil, m, e
	}
	fs := src.fields()
	var want []int
	for _, p := range preds {
		f := slices.IndexFunc(fs, func(f tqField) bool { return f.Name == p.name && f.Type.Kind == TypedInt64 })
		if f < 0 {
			return 0, nil, m, fmt.Errorf("predicate field")
		}
		want = append(want, f)
	}
	id := slices.IndexFunc(fs, func(f tqField) bool { return f.Name == "id" && f.Type.Kind == TypedInt64 })
	if id < 0 {
		return 0, nil, m, fmt.Errorf("projection field")
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	defer s.beginRead()()
	e = l.walk(part, func(g *qpGroupAt, from, to int) error {
		for j := from; j < to; j++ {
			if e := ctx.Err(); e != nil {
				return e
			}
			m.leaves++
			ref := g.node.kids[j]
			masks := make([]mask5440, len(preds))
			keys := make([]key5440, len(preds))
			var needs []int
			n := -1
			for i, p := range preds {
				keys[i] = key5440{ref.sum, ids[want[i]], part.lo, p.low, p.high}
				if v, ok := c.values[keys[i]]; ok {
					m.hits++
					masks[i] = v
					if n >= 0 && n != v.n {
						return fmt.Errorf("mask row identity")
					}
					n = v.n
				} else {
					m.misses++
					if !slices.Contains(needs, want[i]) {
						needs = append(needs, want[i])
					}
				}
			}
			var sample *qpSample
			open := func() error {
				if sample != nil {
					return nil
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
				if n >= 0 && n != z-a {
					return fmt.Errorf("row span")
				}
				n = z - a
				m.logical += int64(ref.n)
				sample = &qpSample{ids: all, large: map[int][2]int64{}}
				sample.b = tqBatch{keys: node.keys[a:z], rows: node.vals[a:z], cols: make([]tqCol, len(fs)), have: make([]bool, len(fs))}
				return nil
			}
			if len(needs) > 0 {
				if e := open(); e != nil {
					return e
				}
				m.predicateLeaves++
				m.predicateRows += int64(n)
				if e := sample.decode(src, needs); e != nil {
					return e
				}
				for i, p := range preds {
					if masks[i].words != nil {
						continue
					}
					v := mask5440{n: n, words: make([]uint64, (n+63)/64)}
					col := &sample.b.cols[want[i]]
					for k := 0; k < n; k++ {
						if col.state[k] == TypedUnread {
							return fmt.Errorf("unread value")
						}
						if col.state[k] != TypedPresent {
							continue
						}
						x := int64(col.n[k].lo)
						if x >= p.low && x <= p.high {
							v.words[k/64] |= 1 << uint(k%64)
						}
					}
					masks[i] = v
					c.put(keys[i], v)
				}
			}
			if n < 0 {
				return fmt.Errorf("absent mask")
			}
			selected := make([]uint64, (n+63)/64)
			if len(masks) > 0 {
				copy(selected, masks[0].words)
			}
			for _, v := range masks[1:] {
				if v.n != n {
					return fmt.Errorf("length")
				}
				for k, w := range v.words {
					if union {
						selected[k] |= w
					} else {
						selected[k] &= w
					}
				}
			}
			local := 0
			for _, w := range selected {
				local += bits.OnesCount64(w)
			}
			count += int64(local)
			if local == 0 {
				m.emptyLeaves++
			} else if local == n {
				m.fullLeaves++
			} else {
				m.mixedLeaves++
			}
			if project && local > 0 {
				if e := open(); e != nil {
					return e
				}
				m.projectionLeaves++
				m.projectionRows += int64(n)
				if e := sample.decode(src, []int{id}); e != nil {
					return e
				}
				col := &sample.b.cols[id]
				for k := 0; k < n; k++ {
					if selected[k/64]&(1<<uint(k%64)) == 0 {
						continue
					}
					if col.state[k] != TypedPresent {
						return fmt.Errorf("projection state")
					}
					idsOut = append(idsOut, int64(col.n[k].lo))
				}
			}
		}
		return nil
	})
	return count, idsOut, m, e
}
func TestActualNativePredicateMasks5440(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5440"))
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
	var events []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		events = append(events, x)
	}
	if sc.Err() != nil || len(events) != 21559 {
		t.Fatal("data", len(events), sc.Err())
	}
	var tv, vv []int64
	for _, x := range events {
		tv = append(tv, x.T)
		vv = append(vv, x.V)
	}
	slices.Sort(tv)
	slices.Sort(vv)
	a := pred5440{"v", vv[len(vv)/10], vv[len(vv)*9/10]}
	b := pred5440{"t", tv[len(tv)/4], tv[len(tv)*3/4]}
	c := pred5440{"v", vv[len(vv)/2], vv[len(vv)/2+63]}
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64","nullable":true},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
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
	root, e := s.TypedCreate(&schema, "predicate leaf masks")
	if e != nil {
		t.Fatal(e)
	}
	op := func(i, j int, kind string) json.RawMessage {
		x := events[j]
		var u, v any = x.T, x.V
		if i%89 == 0 {
			u = nil
		}
		if i%97 == 0 {
			v = nil
		}
		z, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": i, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": u, "v": v}})
		if e != nil {
			t.Fatal(e)
		}
		return z
	}
	for i := 0; i < len(events); i += 256 {
		q := &TypedBatch{}
		for j := i; j < min(i+256, len(events)); j++ {
			q.Raw = append(q.Raw, op(j, j, "insert"))
		}
		if _, e = s.TypedCommit(root.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsRootAt(root.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	base := head
	ctx := context.Background()
	cache := &cache5440{values: map[key5440]mask5440{}, limit: 1 << 20}
	type profile struct {
		name           string
		p              []pred5440
		union, project bool
	}
	profiles := []profile{{"a", []pred5440{a}, false, false}, {"b", []pred5440{b}, false, false}, {"and", []pred5440{a, b}, false, false}, {"or", []pred5440{a, b}, true, false}, {"narrow", []pred5440{c, b}, false, false}, {"project", []pred5440{c, b}, false, true}}
	run := func(epoch string, h *RecordsRoot, p profile) {
		t.Helper()
		st := time.Now()
		got, ids, m, e := query5440(ctx, s, h, cache, p.p, p.union, p.project)
		elapsed := time.Since(st)
		if e != nil {
			t.Fatal(epoch, p.name, e)
		}
		where := ""
		for i, q := range p.p {
			if i > 0 {
				if p.union {
					where += " or "
				} else {
					where += " and "
				}
			}
			where += fmt.Sprintf("(%s >= %d and %s <= %d)", q.name, q.low, q.name, q.high)
		}
		q := "select count(*) from p where " + where
		if p.project {
			q = "select id from p where " + where + " order by id"
		}
		var actual []int64
		st = time.Now()
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: q, From: map[string]SQLFrom{"p": {Records: h.ID, Generation: h.Gen, Commitment: fmt.Sprintf("%x", h.Commitment())}}}, func(*SQLHead) error { return nil }, func(b []byte) error {
			var v []int64
			if e := json.Unmarshal(b, &v); e != nil {
				return e
			}
			if len(v) != 1 {
				return fmt.Errorf("arity")
			}
			actual = append(actual, v[0])
			return nil
		})
		native := time.Since(st)
		if e != nil || end.Rows != int64(len(actual)) {
			t.Fatal("native SQL", e)
		}
		if p.project {
			if int64(len(ids)) != got || !slices.Equal(ids, actual) {
				t.Fatal("projection", len(ids), len(actual), got)
			}
		} else if len(actual) != 1 || actual[0] != got {
			t.Fatal("count", actual, got)
		}
		if cache.used > cache.limit {
			t.Fatal("cache budget")
		}
		t.Logf("epoch%s query%s count%d groupsLeaves%d hits%d misses%d predicateLeaves%d predicateRows%d projectionLeaves%d projectionRows%d logical%d cacheEntries%d cacheCharge%d empty%d full%d mixed%d maskNs%d nativeNs%d", epoch, p.name, got, m.leaves, m.hits, m.misses, m.predicateLeaves, m.predicateRows, m.projectionLeaves, m.projectionRows, m.logical, len(cache.values), cache.used, m.emptyLeaves, m.fullLeaves, m.mixedLeaves, elapsed.Nanoseconds(), native.Nanoseconds())
	}
	for _, p := range profiles {
		run("initial", head, p)
	}
	for _, p := range profiles {
		run("warm", head, p)
	}
	for epoch := 0; epoch < 2; epoch++ {
		q := &TypedBatch{}
		for i := 0; i < 32; i++ {
			j := i
			if epoch == 1 {
				j = i * 659 % len(events)
			}
			q.Raw = append(q.Raw, op(j, (j+1234)%len(events), "put"))
		}
		if _, e = s.TypedCommit(root.ID, q); e != nil {
			t.Fatal(e)
		}
		head, e = s.RecordsRootAt(root.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		for _, p := range profiles {
			run(fmt.Sprintf("edit%d", epoch), head, p)
		}
	}
	for _, p := range profiles {
		run("historical", base, p)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(db)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range profiles {
		run("reopen", head, p)
	}
}
