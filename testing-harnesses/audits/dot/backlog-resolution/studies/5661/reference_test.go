package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type arc5661 struct {
	to  int
	typ int
}
type graph5661 struct {
	g       [][]arc5661
	out5661 [][]int
	ids     []int
	edges   int
}
type triple5661 struct{ a, b, l int }

func load5661(p string) graph5661 {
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
	var es []triple5661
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
		es = append(es, triple5661{u, w, l})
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
	g := graph5661{g: make([][]arc5661, len(ids)), out5661: make([][]int, len(ids)), ids: ids, edges: len(es)}
	for _, e := range es {
		a, b := at[e.a], at[e.b]
		g.g[a] = append(g.g[a], arc5661{b, e.l})
	}
	for i, a := range g.g {
		slices.SortFunc(a, func(x, y arc5661) int {
			if x.to != y.to {
				return x.to - y.to
			}
			return x.typ - y.typ
		})
		for _, e := range a {
			if len(g.out5661[i]) == 0 || g.out5661[i][len(g.out5661[i])-1] != e.to {
				g.out5661[i] = append(g.out5661[i], e.to)
			}
		}
	}
	return g
}

type out5661 struct{ wedges, closed, open, checks, comparisons, lookups int64 }

func brute5661(g graph5661, a, l1, l2, anti int) out5661 {
	// Wedge edges preserve original multiplicity; anti-existence ignores
	// duplicate closing edges. Distinct vertices are explicit.
	hit := map[int]bool{}
	for _, e := range g.g[a] {
		if anti < 0 || e.typ == anti {
			hit[e.to] = true
		}
	}
	var o out5661
	for _, ab := range g.g[a] {
		b := ab.to
		if b == a || l1 >= 0 && ab.typ != l1 {
			continue
		}
		for _, bc := range g.g[b] {
			o.checks++
			c := bc.to
			if c == a || c == b || l2 >= 0 && bc.typ != l2 {
				continue
			}
			o.wedges++
			o.lookups++
			if hit[c] {
				o.closed++
			}
		}
	}
	o.open = o.wedges - o.closed
	return o
}

func TestNativeMotifEstimate5661(t *testing.T) {
	for _, path := range []string{os.Getenv("ZS_CAIDA5661"), os.Getenv("ZS_EPINIONS5661")} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			g := load5661(path)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			schema := GraphSchema{}
			names := map[int]string{}
			var typs []int
			for _, v := range g.g {
				for _, a := range v {
					names[a.typ] = fmt.Sprintf("rel%d", a.typ)
				}
			}
			for k := range names {
				typs = append(typs, k)
			}
			slices.Sort(typs)
			for _, k := range typs {
				schema.Types = append(schema.Types, GraphType{Name: names[k]})
			}
			r, e := s.GraphCreate(&schema, "actual motif estimate source")
			if e != nil {
				t.Fatal(e)
			}
			vi, a, at := 0, 0, 0
			res, e := s.GraphLoad(t.Context(), r.ID, func() (*GraphItem, error) {
				if vi < len(g.ids) {
					id := uint64(g.ids[vi])
					vi++
					return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
				}
				for a < len(g.g) {
					if at == len(g.g[a]) {
						a++
						at = 0
						continue
					}
					b := g.g[a][at]
					at++
					return &GraphItem{Edge: &GraphElement{From: GraphID(uint64(g.ids[a])), To: GraphID(uint64(g.ids[b.to])), Type: names[b.typ]}}, nil
				}
				return nil, nil
			}, GraphLoadOptions{Expect: r.Gen, Memory: 96 << 20})
			if e != nil || !res.Committed || res.Edges != uint64(g.edges) {
				t.Fatal("native", e)
			}
			r = res.Root
			p, e := s.GraphCheck(r.ID, r.Gen)
			if e != nil || p.Edges != uint64(g.edges) {
				t.Fatal("whole proof", e)
			}
			ix, e := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
			if e != nil {
				t.Fatal(e)
			}
			if v, e := s.AdjVerify(t.Context(), ix.ID, ix.Root.Gen); e != nil || v.Edges != int64(g.edges) {
				t.Fatal("index proof", e)
			}
			var want uint64
			for a := range g.g {
				want += uint64(brute5661(g, a, -1, -1, -1).closed)
			}
			q := GraphMotifRequest{Graph: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment()), Samples: 1024, ExactTop: 256, Seed: 5632, Confidence: .95, Relative: .1, Memory: 128 << 20, GroupBytes: 4 << 20}
			if len(g.ids) < 30000 {
				q.Samples = 256
			}
			x, e := s.GraphMotifEstimate(t.Context(), q)
			if e != nil || x.Upper < want || x.Certain > want || x.Lower > float64(want) || x.Higher < float64(want) || x.From.ID != r.ID || x.From.Generation != r.Gen || x.From.Commitment != q.Commitment {
				t.Fatal("actual source interval", want, x, e)
			}
			q.GroupBytes = 64 << 10
			y, e := s.GraphMotifEstimate(t.Context(), q)
			if e != nil || x.Estimate != y.Estimate || x.Lower != y.Lower || x.Higher != y.Higher || x.Upper != y.Upper || x.Certain != y.Certain || x.DistinctSources != y.DistinctSources || y.Fallback == 0 || x.Groups == 0 {
				t.Fatal("exact sample equivalence", x, y, e)
			}
			t.Logf("actual %s vertices%d edges%d exact%d upper%d estimate%.3f interval[%.3f,%.3f] certified%t selected%d largeGroups%d tinyFallback%d", filepath.Base(path), x.Vertices, x.Edges, want, x.Upper, x.Estimate, x.Lower, x.Higher, x.Certified, x.DistinctSources, x.Groups, y.Fallback)
		})
	}
}
func TestMotifControls5661(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	schema := GraphSchema{Types: []GraphType{{Name: "x"}, {Name: "y"}, {Name: "u", Undirected: true}}}
	r, e := s.GraphCreate(&schema, "parallel loops and sparse IDs")
	if e != nil {
		t.Fatal(e)
	}
	ids := []uint64{100, 200, 300, 400}
	raw := [][3]uint64{{100, 200, 0}, {100, 200, 0}, {200, 300, 0}, {200, 300, 0}, {200, 300, 0}, {100, 300, 1}, {100, 100, 0}, {200, 200, 0}}
	vi, ei := 0, 0
	a, e := s.GraphLoad(t.Context(), r.ID, func() (*GraphItem, error) {
		if vi < len(ids) {
			id := ids[vi]
			vi++
			return &GraphItem{Vertex: &GraphElement{ID: &id}}, nil
		}
		if ei == len(raw) {
			return nil, nil
		}
		v := raw[ei]
		ei++
		return &GraphItem{Edge: &GraphElement{From: GraphID(v[0]), To: GraphID(v[1]), Type: []string{"x", "y"}[v[2]]}}, nil
	}, GraphLoadOptions{Expect: r.Gen, Memory: 64 << 20})
	if e != nil || !a.Committed {
		t.Fatal(e)
	}
	r = a.Root
	q := GraphMotifRequest{Graph: r.ID, Generation: r.Gen, Commitment: fmt.Sprintf("%x", r.Commitment()), Types: []string{"x", "y"}, Samples: 10, ExactTop: 100, Seed: 3, GroupBytes: 1024, Memory: 16 << 20}
	test := func(q GraphMotifRequest, w uint64) {
		t.Helper()
		v, e := s.GraphMotifEstimate(t.Context(), q)
		if e != nil || v.Exact == nil || *v.Exact != w || v.Certain != w || v.Estimate != float64(w) || !v.Certified {
			t.Fatal("exact control", w, v, e)
		}
	}
	test(q, 6)
	only := q
	only.Types = []string{"x"}
	test(only, 0)
	bad := q
	bad.Commitment = strings.Repeat("0", 64)
	if _, e = s.GraphMotifEstimate(t.Context(), bad); e == nil {
		t.Fatal("wrong source")
	}
	bad = q
	bad.Types = []string{"u"}
	if _, e = s.GraphMotifEstimate(t.Context(), bad); e == nil {
		t.Fatal("undirected admitted")
	}
	ix, e := s.AdjCreate(AdjacencyDef{Source: r.ID}, AdjRefreshOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.AdjVerify(t.Context(), ix.ID, ix.Root.Gen); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := s.GraphMotifEstimate(t.Context(), q)
			if e != nil || v.Exact == nil || *v.Exact != 6 {
				t.Errorf("parallel estimate: %v %v", v, e)
			}
		}()
	}
	wg.Wait()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	var buf bytes.Buffer
	e = graphMotifEstimateCLI([]string{r.ID, "-store", dir, "-gen", strconv.FormatUint(r.Gen, 10), "-types", "x,y", "-exact-top", "100", "-samples", "10"}, &buf, &buf)
	if e != nil {
		t.Fatal("offline CLI", e, buf.String())
	}
	var v GraphMotifResult
	if e = json.Unmarshal(buf.Bytes(), &v); e != nil || v.Exact == nil || *v.Exact != 6 || v.From.Commitment != q.Commitment {
		t.Fatal("CLI result", e, v)
	}
}
