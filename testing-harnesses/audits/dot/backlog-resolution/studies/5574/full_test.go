package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

type pa5574 struct {
	f *os.File
	z *gzip.Reader
	s *bufio.Scanner
}

func open5574(path string) (*pa5574, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	z, e := gzip.NewReader(f)
	if e != nil {
		f.Close()
		return nil, e
	}
	return &pa5574{f, z, bufio.NewScanner(z)}, nil
}
func (p *pa5574) close() { p.z.Close(); p.f.Close() }
func (p *pa5574) next() (uint64, uint64, bool, error) {
	for p.s.Scan() {
		s := p.s.Text()
		if s == "" || s[0] == '#' {
			continue
		}
		v := strings.Fields(s)
		if len(v) != 2 {
			return 0, 0, false, fmt.Errorf("invalid source")
		}
		a, e := strconv.ParseUint(v[0], 10, 64)
		b, e2 := strconv.ParseUint(v[1], 10, 64)
		if e != nil || e2 != nil {
			return 0, 0, false, fmt.Errorf("source uint")
		}
		return a, b, true, nil
	}
	return 0, 0, false, p.s.Err()
}
func TestNativeAdjNumberFull5574(t *testing.T) {
	path := os.Getenv("ZS_PA5574")
	p, e := open5574(path)
	if e != nil {
		t.Fatal(e)
	}
	defer p.close()
	seen := make([]bool, 1090920)
	var arcs, edges, vertices int
	for {
		a, b, ok, e := p.next()
		if e != nil {
			t.Fatal(e)
		}
		if !ok {
			break
		}
		if a >= uint64(len(seen)) || b >= uint64(len(seen)) || a == b {
			t.Fatal("source geometry")
		}
		seen[a], seen[b] = true, true
		arcs++
		if a < b {
			edges++
		}
	}
	for _, v := range seen {
		if v {
			vertices++
		}
	}
	if arcs != 3083796 || edges != 1541898 || vertices != 1088092 {
		t.Fatal("original full PA source", arcs, edges, vertices)
	}
	p.close()
	p, e = open5574(path)
	if e != nil {
		t.Fatal(e)
	}
	defer p.close()
	// This single, explicitly scoped temporary native store is on the durable
	// writable filesystem, not the compiler's tmpfs; never touch other stores.
	dir, e := os.MkdirTemp(os.Getenv("ZS_GRAPH_LARGE_ROOT"), "zs-adj5574-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "road", Undirected: true, Unique: true}}}, "original full PA")
	if e != nil {
		t.Fatal(e)
	}
	next := 0
	var broughtV, broughtE int
	load := func() (*GraphItem, error) {
		for next < len(seen) {
			i := next
			next++
			if seen[i] {
				v := uint64(i)
				broughtV++
				return &GraphItem{Vertex: &GraphElement{ID: &v}}, nil
			}
		}
		for {
			a, b, ok, e := p.next()
			if e != nil || !ok {
				return nil, e
			}
			if a < b {
				broughtE++
				return &GraphItem{Edge: &GraphElement{Type: "road", From: GraphID(a), To: GraphID(b)}}, nil
			}
		}
	}
	st := time.Now()
	res, e := s.GraphLoad(t.Context(), root.ID, load, GraphLoadOptions{Expect: root.Gen, Memory: 128 << 20})
	if e != nil || !res.Committed || broughtV != vertices || broughtE != edges || res.Vertices != uint64(vertices) || res.Edges != uint64(edges) {
		t.Fatal("native full real source publication", e, broughtV, broughtE, res)
	}
	root = res.Root
	t.Logf("native full PA vertices%d edges%d loadNs%d nodes%d nodeB%d spill%d chargedPeak%d", vertices, edges, time.Since(st).Nanoseconds(), res.NodesNew, res.NodeBytes, res.Spilled, res.Peak)
	rd, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	def, e := s.adjDefOf(AdjacencyDef{Source: root.ID}, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := def.plan()
	if e != nil {
		t.Fatal(e)
	}
	old := adjGraphNumberBits
	defer func() { adjGraphNumberBits = old }()
	adjGraphNumberBits = true
	if adjNativeEndBits(rd, &def, "") == nil {
		t.Fatal("dense full-source gate")
	}
	var prev *adjWork
	// Equal source and native key extraction, two alternating trials.
	for _, on := range []bool{false, true, true, false} {
		adjGraphNumberBits = on
		x := &AdjReader{adjPlan: plan, s: s, rd: rd}
		w := x.work(nil)
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		st = time.Now()
		if e = w.number(&adjUpdate{s: s}, rd, ""); e != nil {
			t.Fatal(e)
		}
		ns := time.Since(st).Nanoseconds()
		runtime.ReadMemStats(&m1)
		if w.st.Form != adjNumbers || w.st.Named != 0 || w.st.Labels != 1 {
			t.Fatal("native exact numeric state")
		}
		if prev != nil && (!reflect.DeepEqual(prev.st, w.st) || !reflect.DeepEqual(prev.ops, w.ops) || !reflect.DeepEqual(prev.labels, w.labels) || !reflect.DeepEqual(prev.names, w.names)) {
			t.Fatal("native exact result")
		}
		prev = w
		t.Logf("full native number bitmap%t alloc%d ns%d form%s", on, m1.TotalAlloc-m0.TotalAlloc, ns, w.st.Form)
	}
	g, e := s.GraphCheck(root.ID, root.Gen)
	if e != nil || g.Vertices != uint64(vertices) || g.Edges != uint64(edges) {
		t.Fatal("native whole graph", e, g)
	}
	t.Log("full real native graph source proof passed; no full suite or index rewrite")
}
