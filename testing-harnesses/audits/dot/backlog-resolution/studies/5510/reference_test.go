package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type pair5504 struct {
	A, B uint64
	Rel  int
}
type link5504 struct {
	A, B, ID uint64
	Type     uint32
}
type window5504 struct {
	Quarter   string
	Snapshots []struct{ Name, SHA256 string }
}

func pairs5504(t *testing.T, p string, rem uint64) map[pair5504]bool {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	m := map[pair5504]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		v := strings.Fields(sc.Text())
		if len(v) == 0 || strings.HasPrefix(v[0], "#") {
			continue
		}
		if len(v) != 3 {
			t.Fatal(v)
		}
		a, e := strconv.ParseUint(v[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		b, e := strconv.ParseUint(v[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		r, e := strconv.Atoi(v[2])
		if e != nil {
			t.Fatal(e)
		}
		if (a%17 != rem) && (b%17 != rem) {
			continue
		}
		p := pair5504{a, b, r}
		if m[p] {
			t.Fatal("duplicate", p)
		}
		m[p] = true
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	return m
}
func sorted5504(m map[pair5504]bool) []pair5504 {
	r := make([]pair5504, 0, len(m))
	for p := range m {
		r = append(r, p)
	}
	slices.SortFunc(r, func(a, b pair5504) int {
		if a.A != b.A {
			if a.A < b.A {
				return -1
			}
			return 1
		}
		if a.B != b.B {
			if a.B < b.B {
				return -1
			}
			return 1
		}
		return a.Rel - b.Rel
	})
	return r
}
func type5504(r int) string              { return "r" + strconv.Itoa(r+10) }
func key5504(p pair5504) string          { return fmt.Sprintf("%d/%d/%d", p.A, p.B, p.Rel) }
func fromEdge5504(e *GraphEdge) link5504 { return link5504{e.From, e.To, e.ID, e.Type} }
func fromLink5504(l gphLink) link5504    { return link5504{l.from, l.to, l.id, l.typ} }

type changes5504 struct {
	Add, Del map[link5504]bool
	Calls    int
}

func newChanges5504() changes5504 { return changes5504{map[link5504]bool{}, map[link5504]bool{}, 0} }
func equal5504[T comparable](a, b map[T]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
func equalChanges5504(a, b changes5504) bool {
	return equal5504(a.Add, b.Add) && equal5504(a.Del, b.Del)
}
func topology5504(a, b *GraphReader) (changes5504, error) {
	r := newChanges5504()
	e := GraphTopologyDiff(a, b, "", func(c GraphTopologyChange) error {
		r.Calls++
		if c.Place != c.Edge.Place() || c.Edge.Key != "" || len(c.Edge.Values) != 0 {
			return fmt.Errorf("noncanonical topology change")
		}
		l := fromEdge5504(&c.Edge)
		if c.Added {
			r.Add[l] = true
		} else {
			r.Del[l] = true
		}
		return nil
	})
	return r, e
}
func extras5510(t *testing.T, a, b *GraphReader, want changes5504) {
	t.Helper()
	var places []string
	normal := newChanges5504()
	if e := GraphTopologyDiff(a, b, "", func(c GraphTopologyChange) error {
		if len(places) > 0 && places[len(places)-1] >= c.Place {
			t.Fatal("place ordering")
		}
		places = append(places, c.Place)
		l := fromEdge5504(&c.Edge)
		if c.Added {
			normal.Add[l] = true
		} else {
			normal.Del[l] = true
		}
		return nil
	}); e != nil || !equalChanges5504(normal, want) {
		t.Fatal("full direct", e)
	}
	if len(places) > 0 {
		var first string
		calls := 0
		if e := GraphTopologyDiff(a, b, "", func(c GraphTopologyChange) error { first = c.Place; calls++; return GraphStop() }); e != nil || calls != 1 || first != places[0] {
			t.Fatal("stop", e, calls)
		}
		var rest []string
		if e := GraphTopologyDiff(a, b, first, func(c GraphTopologyChange) error { rest = append(rest, c.Place); return nil }); e != nil || !slices.Equal(rest, places[1:]) {
			t.Fatal("resume", e)
		}
		marker := errors.New("callback failure")
		if e := GraphTopologyDiff(a, b, "", func(GraphTopologyChange) error { return marker }); !errors.Is(e, marker) {
			t.Fatal("callback", e)
		}
	}
	if e := GraphTopologyDiff(a, a, "", func(GraphTopologyChange) error { t.Fatal("same root emitted"); return nil }); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{gphPartIn, gphPartVertex, gphPartEdge, gphPartEdge + "invalid"} {
		if e := GraphTopologyDiff(a, b, bad, func(GraphTopologyChange) error { return nil }); e == nil {
			t.Fatal("malformed cursor")
		}
	}
}
func ordinary5504(a, b *GraphReader, edgeOnly bool) (changes5504, error) {
	r := newChanges5504()
	q := GraphScan{Bare: true}
	if edgeOnly {
		q.After = gphPartEdge
	}
	e := GraphDiff(a, b, q, func(c *GraphChange) error {
		r.Calls++
		if c.FromE == nil && c.ToE != nil {
			r.Add[fromEdge5504(c.ToE)] = true
		}
		if c.FromE != nil && c.ToE == nil {
			r.Del[fromEdge5504(c.FromE)] = true
		}
		return nil
	})
	return r, e
}
func full5504(t *testing.T, g *GraphReader, truth map[pair5504]bool, types map[uint32]int) map[link5504]bool {
	t.Helper()
	m := map[link5504]bool{}
	pairs := map[pair5504]bool{}
	if e := g.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error {
		rel, ok := types[x.Type]
		if !ok {
			return fmt.Errorf("unknown type")
		}
		p := pair5504{x.From, x.To, rel}
		if pairs[p] {
			return fmt.Errorf("duplicate pair")
		}
		pairs[p] = true
		l := fromEdge5504(x)
		m[l] = true
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if !equal5504(pairs, truth) {
		t.Fatal("native source topology mismatch", len(pairs), len(truth))
	}
	return m
}
func delta5504(a, b map[link5504]bool) changes5504 {
	r := newChanges5504()
	for k := range a {
		if !b[k] {
			r.Del[k] = true
		}
	}
	for k := range b {
		if !a[k] {
			r.Add[k] = true
		}
	}
	return r
}
func TestNativeGraphTopology5510(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZS_CAIDA_WINDOWS5485"))
	if e != nil {
		t.Fatal(e)
	}
	var ws []window5504
	if e = json.Unmarshal(raw, &ws); e != nil || len(ws) != 2 {
		t.Fatal(e)
	}
	for wi, w := range ws {
		var shots []map[pair5504]bool
		vertices := map[uint64]bool{}
		relset := map[int]bool{}
		for _, sh := range w.Snapshots {
			m := pairs5504(t, filepath.Join(os.Getenv("ZS_CAIDA_DIR5485"), sh.Name), uint64(wi))
			shots = append(shots, m)
			for p := range m {
				vertices[p.A] = true
				vertices[p.B] = true
				relset[p.Rel] = true
			}
		}
		if len(shots) != 7 || len(shots[0]) < 1000 {
			t.Fatal("underpowered source", wi, len(shots[0]))
		}
		var rels []int
		for r := range relset {
			rels = append(rels, r)
		}
		slices.Sort(rels)
		var schema GraphSchema
		if e = json.Unmarshal([]byte(`{"vertex_properties":[{"id":2,"name":"stamp","type":"int64"}],"edge_properties":[{"id":2,"name":"stamp","type":"int64"}]}`), &schema); e != nil {
			t.Fatal(e)
		}
		types := map[uint32]int{}
		for i, r := range rels {
			schema.Types = append(schema.Types, GraphType{Name: type5504(r), Unique: true})
			types[uint32(i+1)] = r
		}
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.GraphCreate(&schema, "actual CAIDA")
		if e != nil {
			t.Fatal(e)
		}
		var ids []uint64
		for v := range vertices {
			ids = append(ids, v)
		}
		slices.Sort(ids)
		batch := &GraphBatch{Expect: r.Gen}
		for _, v := range ids {
			x := v
			batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &x}})
		}
		q, e := s.GraphCommit(r.ID, batch)
		if e != nil {
			t.Fatal(e)
		}
		r = q.Root
		roots := []*RecordsRoot{}
		truths := []map[link5504]bool{}
		rawTruth := []map[pair5504]bool{}
		prev := map[pair5504]bool{}
		capture := func(m map[pair5504]bool) {
			g, e := s.GraphOpen(r.ID, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if g.Root().Commitment() != r.Commitment() {
				t.Fatal("root")
			}
			truths = append(truths, full5504(t, g, m, types))
			g.Close()
			roots = append(roots, r)
			rawTruth = append(rawTruth, m)
		}
		for si, m := range shots {
			batch = &GraphBatch{Expect: r.Gen, Note: w.Snapshots[si].Name}
			for _, p := range sorted5504(prev) {
				if !m[p] {
					batch.Ops = append(batch.Ops, GraphOp{Op: "delete", If: "present", Edge: &GraphElement{Key: key5504(p)}})
				}
			}
			for _, p := range sorted5504(m) {
				if !prev[p] {
					batch.Ops = append(batch.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Key: key5504(p), Type: type5504(p.Rel), From: GraphID(p.A), To: GraphID(p.B)}})
				}
			}
			q, e = s.GraphCommit(r.ID, batch)
			if e != nil {
				t.Fatal(si, e)
			}
			r = q.Root
			capture(m)
			prev = m
			if si == 2 {
				batch = &GraphBatch{Expect: r.Gen, Note: "property-only control"}
				for i, v := range ids {
					if i%5 == 0 {
						x := v
						batch.Ops = append(batch.Ops, GraphOp{Op: "update", Vertex: &GraphElement{ID: &x, Properties: json.RawMessage(`{"stamp":19}`)}})
					}
				}
				for i, p := range sorted5504(m) {
					if i%3 == 0 {
						batch.Ops = append(batch.Ops, GraphOp{Op: "update", Edge: &GraphElement{Key: key5504(p), Properties: json.RawMessage(`{"stamp":23}`)}})
					}
				}
				q, e = s.GraphCommit(r.ID, batch)
				if e != nil {
					t.Fatal(e)
				}
				r = q.Root
				capture(m)
			}
		}
		if _, e = s.GraphCheck(r.ID, r.Gen); e != nil {
			t.Fatal(e)
		}
		s.Close()
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		for i := range roots {
			g, e := s.GraphOpen(r.ID, roots[i].Gen)
			if e != nil {
				t.Fatal(e)
			}
			if roots[i].Commitment() != g.Root().Commitment() || !equal5504(full5504(t, g, rawTruth[i], types), truths[i]) {
				t.Fatal("reopen", i)
			}
			g.Close()
		}
		for i := 1; i < len(roots); i++ {
			for _, rev := range []bool{false, true} {
				a, b := i-1, i
				if rev {
					a, b = b, a
				}
				ga, e := s.GraphOpen(r.ID, roots[a].Gen)
				if e != nil {
					t.Fatal(e)
				}
				gb, e := s.GraphOpen(r.ID, roots[b].Gen)
				if e != nil {
					t.Fatal(e)
				}
				want := delta5504(truths[a], truths[b])
				extras5510(t, ga, gb, want)
				for _, kind := range []string{"full", "edge", "topology"} {
					var got changes5504
					var ms0, ms1 runtime.MemStats
					runtime.ReadMemStats(&ms0)
					st := time.Now()
					for rep := 0; rep < 1; rep++ {
						if kind == "topology" {
							got, e = topology5504(ga, gb)
						} else {
							got, e = ordinary5504(ga, gb, kind == "edge")
						}
						if e != nil || !equalChanges5504(got, want) {
							t.Fatal(wi, i, rev, kind, e, len(got.Add), len(got.Del), len(want.Add), len(want.Del))
						}
					}
					elapsed := time.Since(st)
					runtime.ReadMemStats(&ms1)
					t.Logf("window%d cut%d reverse%v %s edges%d add%d del%d callbacks%d ns%d allocation%d", wi, i, rev, kind, len(truths[b]), len(want.Add), len(want.Del), got.Calls, elapsed.Nanoseconds(), (ms1.TotalAlloc - ms0.TotalAlloc))
				}
				ga.Close()
				gb.Close()
			}
		}
		g, e := s.GraphOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		same, e := s.GraphCreate(&schema, "independent same store")
		if e != nil {
			t.Fatal(e)
		}
		different, e := s.GraphOpen(same.ID, same.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = topology5504(g, different); e == nil {
			t.Fatal("different graph accepted")
		}
		different.Close()
		other, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		o, e := other.GraphCreate(&schema, "other")
		if e != nil {
			t.Fatal(e)
		}
		h, e := other.GraphOpen(o.ID, o.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = topology5504(g, h); e == nil {
			t.Fatal("foreign accepted")
		}
		h.Close()
		other.Close()
		g.Close()
		s.Close()
	}
}
