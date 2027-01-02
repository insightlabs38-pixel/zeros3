package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type triple5638 struct {
	a, b uint64
	typ  uint32
}

func cmp5638(a, b triple5638) int {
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
func load5638(t *testing.T, path string) []triple5638 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []triple5638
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
		out = append(out, triple5638{u, w, uint32(l + 2)})
	}
	if s.Err() != nil {
		t.Fatal(s.Err())
	}
	slices.SortFunc(out, cmp5638)
	if len(slices.Compact(out)) != len(out) {
		t.Fatal("duplicate triple")
	}
	return out
}

type arc5638 struct {
	a, b, id uint64
	typ      uint32
}
type history5638 [2]map[uint64][]arc5638

func order5638(a, b arc5638) int {
	if a.typ < b.typ {
		return -1
	}
	if a.typ > b.typ {
		return 1
	}
	if a.a < b.a {
		return -1
	}
	if a.a > b.a {
		return 1
	}
	if a.b < b.b {
		return -1
	}
	if a.b > b.b {
		return 1
	}
	if a.id < b.id {
		return -1
	}
	if a.id > b.id {
		return 1
	}
	return 0
}
func empty5638() history5638 { return history5638{map[uint64][]arc5638{}, map[uint64][]arc5638{}} }
func full5638(g *GraphReader) (history5638, error) {
	h := empty5638()
	e := g.Edges(GraphScan{Bare: true}, func(v *GraphEdge) error {
		a := arc5638{v.From, v.To, v.ID, v.Type}
		h[0][v.From] = append(h[0][v.From], a)
		h[1][v.To] = append(h[1][v.To], a)
		return nil
	})
	for _, m := range h {
		for _, v := range m {
			slices.SortFunc(v, order5638)
		}
	}
	return h, e
}
func wanted5638(old map[triple5638]uint64) history5638 {
	h := empty5638()
	for v, id := range old {
		a := arc5638{v.a, v.b, id, v.typ}
		h[0][v.a] = append(h[0][v.a], a)
		h[1][v.b] = append(h[1][v.b], a)
	}
	for _, m := range h {
		for _, v := range m {
			slices.SortFunc(v, order5638)
		}
	}
	return h
}
func compare5638(t *testing.T, a, b history5638) {
	for i := 0; i < 2; i++ {
		if len(a[i]) != len(b[i]) {
			t.Fatal("list number", i, len(a[i]), len(b[i]))
		}
		for k, v := range a[i] {
			if !slices.Equal(v, b[i][k]) {
				t.Fatal("exact native list", i, k)
			}
		}
	}
}
func TestNativeGraphDiffReuse5638(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("ZS_CAIDA5555"), "*.txt"))
	if e != nil || len(paths) != 14 {
		t.Fatal(e, len(paths))
	}
	slices.Sort(paths)
	var snaps [][]triple5638
	vertices := map[uint64]bool{}
	for _, p := range paths {
		v := load5638(t, p)
		snaps = append(snaps, v)
		for _, r := range v {
			vertices[r.a] = true
			vertices[r.b] = true
		}
	}
	var ids []uint64
	for v := range vertices {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := GraphSchema{}
	for i := 1; i <= 4; i++ {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", i), Unique: true})
	}
	root, e := s.GraphCreate(&schema, "actual CAIDA source-diff cache")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: root.Gen}
	for _, v := range ids {
		id := v
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &id}})
	}
	res, e := s.GraphCommit(root.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	root = res.Root
	old := map[triple5638]uint64{}
	var next uint64
	var cached history5638
	var prev *RecordsRoot
	for epoch, rows := range snaps {
		now := map[triple5638]uint64{}
		b := &GraphBatch{Expect: root.Gen}
		for _, r := range rows {
			id, ok := old[r]
			if !ok {
				id = next
				next++
				p := id
				b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{ID: &p, Type: fmt.Sprintf("rel%d", r.typ), From: GraphID(r.a), To: GraphID(r.b)}})
			}
			now[r] = id
		}
		for v, id := range old {
			if _, ok := now[v]; !ok {
				p := id
				b.Ops = append(b.Ops, GraphOp{Op: "delete", Edge: &GraphElement{ID: &p}})
			}
		}
		res, e = s.GraphCommit(root.ID, b)
		if e != nil || !res.Committed {
			t.Fatal("source revision", epoch, e)
		}
		root = res.Root
		proof, e := s.GraphCheck(root.ID, root.Gen)
		if e != nil || proof.Edges != uint64(len(rows)) {
			t.Fatal("source proof", e)
		}
		g, e := s.GraphOpen(root.ID, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		want := wanted5638(now)
		st := time.Now()
		fresh, e := full5638(g)
		freshNs := time.Since(st).Nanoseconds()
		if e != nil {
			t.Fatal(e)
		}
		compare5638(t, want, fresh)
		if epoch == 0 {
			cached = fresh
		} else {
			changed := [2]map[uint64]bool{map[uint64]bool{}, map[uint64]bool{}}
			st = time.Now()
			d := s.idxDiffFrom(prev.tree, root.tree, gphPartEdge)
			var edits int
			for {
				k, a, z, ok := d.next()
				if !ok || !strings.HasPrefix(k, gphPartEdge) {
					break
				}
				if a != nil && z != nil {
					continue
				} // unweighted topology unaffected by value-only edit
				l, e := gphLinkOf(k)
				if e != nil {
					t.Fatal(e)
				}
				changed[0][l.from] = true
				changed[1][l.to] = true
				edits++
			}
			if d.err != nil {
				t.Fatal(d.err)
			}
			diffNs := time.Since(st).Nanoseconds()
			var selected int64
			st = time.Now()
			for dir, m := range changed {
				var keys []uint64
				for k := range m {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				for _, v := range keys {
					var p []arc5638
					dv := GraphOut
					if dir == 1 {
						dv = GraphIn
					}
					e := g.Adjacent(v, GraphAdjacency{Dir: dv, GraphScan: GraphScan{Bare: true}}, func(e *GraphEdge, _ string) error {
						p = append(p, arc5638{e.From, e.To, e.ID, e.Type})
						selected++
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
					slices.SortFunc(p, order5638)
					if len(p) == 0 {
						delete(cached[dir], v)
					} else {
						cached[dir][v] = p
					}
				}
			}
			updateNs := time.Since(st).Nanoseconds()
			compare5638(t, fresh, cached)
			t.Logf("epoch%d sourceGen%d edges%d edits%d changedOut%d changedIn%d fullRows%d selectedRows%d diffNodes%d shared%d freshNs%d diffNs%d updateNs%d exact", epoch, root.Gen, len(rows), edits, len(changed[0]), len(changed[1]), 2*len(rows), selected, d.read, d.skip, freshNs, diffNs, updateNs)
		}
		g.Close()
		prev = root
		old = now
	}
}
