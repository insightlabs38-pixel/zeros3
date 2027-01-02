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
func TestNativeRootDegreeHistory5522(t *testing.T) {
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
		proveDegreeTimeline5522(t, s, roots, truths, nil)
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

type degreeKey5522 struct {
	V    uint64
	Dir  GraphDirection
	Type uint32
}
type degreeEvent5522 struct {
	Cut int
	N   int64
}
type degreeRoot5522 struct {
	ID     string
	Gen    uint64
	Commit [32]byte
	Types  int
}
type degreeTimeline5522 struct {
	Roots []degreeRoot5522
	By    map[degreeKey5522][]degreeEvent5522
}

func degreeChanges5522(m map[degreeKey5522]int64, e GraphEdge, undirected bool, sign int64) {
	add := func(v uint64, d GraphDirection) { m[degreeKey5522{v, d, e.Type}] += sign }
	if undirected {
		for _, d := range []GraphDirection{GraphOut, GraphIn, GraphBoth} {
			add(e.From, d)
			if e.To != e.From {
				add(e.To, d)
			}
		}
	} else {
		add(e.From, GraphOut)
		add(e.To, GraphIn)
		add(e.From, GraphBoth)
		if e.From != e.To {
			add(e.To, GraphBoth)
		}
	}
}
func nativeTimeline5522(s *Store, roots []*RecordsRoot) (*degreeTimeline5522, error) {
	out := &degreeTimeline5522{By: map[degreeKey5522][]degreeEvent5522{}}
	live := map[degreeKey5522]int64{}
	var prev *GraphReader
	defer func() {
		if prev != nil {
			prev.Close()
		}
	}()
	for i, r := range roots {
		if i > 0 && (roots[i-1].ID != r.ID || roots[i-1].Gen >= r.Gen) {
			return nil, fmt.Errorf("unordered graph roots")
		}
		g, e := s.GraphOpen(r.ID, r.Gen)
		if e != nil {
			return nil, e
		}
		if g.Root().Commitment() != r.Commitment() {
			g.Close()
			return nil, fmt.Errorf("root commitment")
		}
		out.Roots = append(out.Roots, degreeRoot5522{r.ID, r.Gen, r.Commitment(), len(g.def.Types)})
		delta := map[degreeKey5522]int64{}
		if prev == nil {
			e = g.Edges(GraphScan{Bare: true}, func(ch *GraphEdge) error {
				degreeChanges5522(delta, *ch, g.def.Types[ch.Type-1].Undirected, 1)
				return nil
			})
		} else {
			e = GraphTopologyDiff(prev, g, "", func(ch GraphTopologyChange) error {
				if ch.Added {
					degreeChanges5522(delta, ch.Edge, g.def.Types[ch.Edge.Type-1].Undirected, 1)
				} else {
					degreeChanges5522(delta, ch.Edge, prev.def.Types[ch.Edge.Type-1].Undirected, -1)
				}
				return nil
			})
		}
		if e != nil {
			g.Close()
			return nil, e
		}
		for k, n := range delta {
			if n == 0 {
				continue
			}
			v := live[k] + n
			if v < 0 {
				g.Close()
				return nil, fmt.Errorf("negative degree")
			}
			if v == 0 {
				delete(live, k)
			} else {
				live[k] = v
			}
			out.By[k] = append(out.By[k], degreeEvent5522{i, v})
		}
		if prev != nil {
			prev.Close()
		}
		prev = g
	}
	return out, nil
}
func degreeAt5522(es []degreeEvent5522, i int) int64 {
	j, ok := slices.BinarySearchFunc(es, i, func(x degreeEvent5522, i int) int {
		if x.Cut < i {
			return -1
		}
		if x.Cut > i {
			return 1
		}
		return 0
	})
	if ok {
		return es[j].N
	}
	if j > 0 {
		return es[j-1].N
	}
	return 0
}
func (c *degreeTimeline5522) authority(s *Store, lo, hi int, types []uint32) error {
	if lo < 0 || hi <= lo || hi > len(c.Roots) {
		return fmt.Errorf("history range")
	}
	for _, r := range c.Roots[lo:hi] {
		got, e := s.RecordsRootAt(r.ID, r.Gen)
		if e != nil {
			return e
		}
		if got.Commitment() != r.Commit {
			return fmt.Errorf("historical root changed")
		}
		for _, k := range types {
			if k == 0 || int(k) > r.Types {
				return fmt.Errorf("historical type absent")
			}
		}
	}
	return nil
}
func (c *degreeTimeline5522) integral(v uint64, d GraphDirection, types []uint32, lo, hi int) (area, pres int64) {
	want := types
	if want == nil {
		for i := 0; i < c.Roots[hi-1].Types; i++ {
			want = append(want, uint32(i+1))
		}
	} else {
		want = slices.Clone(types)
		slices.Sort(want)
		want = slices.Compact(want)
	}
	// Merge selected typed degree change events with initial exact state.
	var n int64
	changes := map[int]int64{}
	for _, typ := range want {
		es := c.By[degreeKey5522{v, d, typ}]
		prev := degreeAt5522(es, lo)
		n += prev
		for _, e := range es {
			if e.Cut <= lo {
				continue
			}
			if e.Cut >= hi {
				break
			}
			changes[e.Cut] += e.N - prev
			prev = e.N
		}
	}
	var ks []int
	for k := range changes {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	at := lo
	for _, k := range ks {
		area += n * int64(k-at)
		if n > 0 {
			pres += int64(k - at)
		}
		n += changes[k]
		at = k
	}
	area += n * int64(hi-at)
	if n > 0 {
		pres += int64(hi - at)
	}
	return
}
func independentDegree5522(edges map[link5504]bool, mixed map[uint32]bool) map[degreeKey5522]int64 {
	r := map[degreeKey5522]int64{}
	for e := range edges {
		if mixed[e.Type] {
			r[degreeKey5522{e.A, GraphOut, e.Type}]++
			r[degreeKey5522{e.A, GraphIn, e.Type}]++
			r[degreeKey5522{e.A, GraphBoth, e.Type}]++
			if e.B != e.A {
				r[degreeKey5522{e.B, GraphOut, e.Type}]++
				r[degreeKey5522{e.B, GraphIn, e.Type}]++
				r[degreeKey5522{e.B, GraphBoth, e.Type}]++
			}
		} else {
			r[degreeKey5522{e.A, GraphOut, e.Type}]++
			r[degreeKey5522{e.B, GraphIn, e.Type}]++
			r[degreeKey5522{e.A, GraphBoth, e.Type}]++
			if e.B != e.A {
				r[degreeKey5522{e.B, GraphBoth, e.Type}]++
			}
		}
	}
	return r
}
func proveDegreeTimeline5522(t *testing.T, s *Store, roots []*RecordsRoot, edgeTruth []map[link5504]bool, mixed map[uint32]bool) {
	t.Helper()
	c, e := nativeTimeline5522(s, roots)
	if e != nil {
		t.Fatal(e)
	}
	var all []map[degreeKey5522]int64
	vs := map[uint64]bool{}
	entries := 0
	for i, es := range edgeTruth {
		truth := independentDegree5522(es, mixed)
		all = append(all, truth)
		entries += len(truth)
		for k, n := range truth {
			if degreeAt5522(c.By[k], i) != n {
				t.Fatal("degree truth", i, k, n)
			}
			vs[k.V] = true
		}
		for k, h := range c.By {
			if degreeAt5522(h, i) != truth[k] {
				t.Fatal("extra degree", i, k)
			}
		}
		g, e := s.GraphOpen(roots[i].ID, roots[i].Gen)
		if e != nil {
			t.Fatal(e)
		}
		var ids []uint64
		for v := range vs {
			ids = append(ids, v)
		}
		slices.Sort(ids)
		for j := 0; j < len(ids); j += max(1, len(ids)/16) {
			v := ids[j]
			for d := GraphOut; d <= GraphBoth; d++ {
				var n int64
				for k := 1; k <= c.Roots[i].Types; k++ {
					n += truth[degreeKey5522{v, d, uint32(k)}]
				}
				got, e := g.Degree(v, d, nil)
				if e != nil || got != n {
					t.Fatal("native degree oracle", i, v, d, n, got, e)
				}
			}
		}
		g.Close()
	}
	var ids []uint64
	for v := range vs {
		ids = append(ids, v)
	}
	ids = append(ids, ^uint64(0))
	slices.Sort(ids)
	checks := 0
	for lo := 0; lo < len(roots); lo++ {
		for hi := lo + 1; hi <= len(roots); hi++ {
			for _, types := range [][]uint32{nil, {}, {1}, {1, 1}} {
				if e = c.authority(s, lo, hi, types); e != nil {
					t.Fatal(e)
				}
				for j := 0; j < len(ids); j += max(1, len(ids)/32) {
					v := ids[j]
					for d := GraphOut; d <= GraphBoth; d++ {
						var area, pres int64
						for i := lo; i < hi; i++ {
							var n int64
							want := types
							if want == nil {
								for k := 1; k <= c.Roots[i].Types; k++ {
									want = append(want, uint32(k))
								}
							} else {
								want = slices.Compact(slices.Clone(want))
							}
							for _, k := range want {
								n += all[i][degreeKey5522{v, d, k}]
							}
							area += n
							if n > 0 {
								pres++
							}
						}
						got, live := c.integral(v, d, types, lo, hi)
						if got != area || live != pres {
							t.Fatal("integral", lo, hi, v, d, types, got, live, area, pres)
						}
						checks++
					}
				}
			}
		}
	}
	if e = c.authority(s, 0, len(roots), []uint32{0}); e == nil {
		t.Fatal("invalid type")
	}
	bad := *c
	bad.Roots = slices.Clone(c.Roots)
	bad.Roots[0].Commit[0] ^= 1
	if e = bad.authority(s, 0, 1, nil); e == nil {
		t.Fatal("foreign commitment")
	}
	// Prune only after all historical independent checks. Retained last remains valid.
	if _, e = s.RecordsRetain(roots[0].ID, 1); e != nil {
		t.Fatal(e)
	}
	if len(roots) > 1 {
		if e = c.authority(s, 0, 1, nil); e == nil {
			t.Fatal("pruned history")
		}
	}
	if e = c.authority(s, len(roots)-1, len(roots), nil); e != nil {
		t.Fatal("retained head", e)
	}
	t.Logf("native temporal roots%d degree entries%d curves%d exact range queries%d", len(roots), entries, len(c.By), checks)
}
func TestNativeMixedDegreeHistory5522(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema GraphSchema
	if e = json.Unmarshal([]byte(`{"edge_properties":[{"id":2,"name":"stamp","type":"int64"}],"types":[{"name":"d"},{"name":"u","undirected":true}]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.GraphCreate(&schema, "mixed")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: r.Gen}
	for i := uint64(0); i < 5; i++ {
		v := i
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	res, e := s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	var roots []*RecordsRoot
	var truth []map[link5504]bool
	capture := func() {
		g, e := s.GraphOpen(r.ID, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		m := map[link5504]bool{}
		if e = g.Edges(GraphScan{Bare: true}, func(x *GraphEdge) error { m[fromEdge5504(x)] = true; return nil }); e != nil {
			t.Fatal(e)
		}
		g.Close()
		roots = append(roots, r)
		truth = append(truth, m)
	}
	capture()
	b = &GraphBatch{Expect: r.Gen}
	for _, x := range []struct {
		key, typ string
		a, b     uint64
	}{{"dloop", "d", 0, 0}, {"d1", "d", 0, 1}, {"d2", "d", 0, 1}, {"uloop", "u", 1, 1}, {"u1", "u", 0, 2}, {"u2", "u", 3, 2}} {
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{Key: x.key, Type: x.typ, From: GraphID(x.a), To: GraphID(x.b)}})
	}
	res, e = s.GraphCommit(r.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	capture()
	res, e = s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "update", Edge: &GraphElement{Key: "d1", Properties: json.RawMessage(`{"stamp":11}`)}}, {Op: "update", Edge: &GraphElement{Key: "u1", Properties: json.RawMessage(`{"stamp":22}`)}}}})
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	capture()
	res, e = s.GraphCommit(r.ID, &GraphBatch{Expect: r.Gen, Ops: []GraphOp{{Op: "delete", Edge: &GraphElement{Key: "dloop"}}, {Op: "delete", Edge: &GraphElement{Key: "u2"}}, {Op: "insert", Edge: &GraphElement{Key: "drev", Type: "d", From: GraphID(1), To: GraphID(0)}}}})
	if e != nil {
		t.Fatal(e)
	}
	r = res.Root
	capture()
	if _, e = s.GraphCheck(r.ID, r.Gen); e != nil {
		t.Fatal(e)
	}
	proveDegreeTimeline5522(t, s, roots, truth, map[uint32]bool{2: true})
}
