package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"os"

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
func TestNativeLoadedLabelsFull5587(t *testing.T) {
	path := os.Getenv("ZS_PA5574")
	p, e := open5574(path)
	if e != nil {
		t.Fatal(e)
	}
	seen := make([]bool, 1090920)
	var arcs, edges, vertices int
	for {
		a, b, ok, e := p.next()
		if e != nil {
			p.close()
			t.Fatal(e)
		}
		if !ok {
			break
		}
		if a >= uint64(len(seen)) || b >= uint64(len(seen)) || a == b {
			p.close()
			t.Fatal("source geometry")
		}
		seen[a], seen[b] = true, true
		arcs++
		if a < b {
			edges++
		}
	}
	p.close()
	for _, v := range seen {
		if v {
			vertices++
		}
	}
	if arcs != 3083796 || edges != 1541898 || vertices != 1088092 {
		t.Fatal("full original PA", arcs, edges, vertices)
	}
	old := gphLoadedPacked
	defer func() { gphLoadedPacked = old }()
	var first volRef
	for _, packed := range []bool{false, true} {
		func() {
			gphLoadedPacked = packed
			p, e := open5574(path)
			if e != nil {
				t.Fatal(e)
			}
			defer p.close()
			dir, e := os.MkdirTemp(os.Getenv("ZS_GRAPH_LARGE_ROOT"), "zs-label5587-")
			if e != nil {
				t.Fatal(e)
			}
			defer os.RemoveAll(dir)
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			r, e := s.GraphCreate(&GraphSchema{Types: []GraphType{{Name: "road", Undirected: true, Unique: true}}}, "original full PA")
			if e != nil {
				t.Fatal(e)
			}
			next := 0
			var av, ae int
			load := func() (*GraphItem, error) {
				for next < len(seen) {
					j := next
					next++
					if seen[j] {
						v := uint64(j)
						av++
						return &GraphItem{Vertex: &GraphElement{ID: &v}}, nil
					}
				}
				for {
					a, b, ok, e := p.next()
					if e != nil || !ok {
						return nil, e
					}
					if a < b {
						ae++
						return &GraphItem{Edge: &GraphElement{Type: "road", From: GraphID(a), To: GraphID(b)}}, nil
					}
				}
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			st := time.Now()
			res, e := s.GraphLoad(t.Context(), r.ID, load, GraphLoadOptions{Expect: r.Gen, Memory: 128 << 20})
			loadNs := time.Since(st).Nanoseconds()
			runtime.ReadMemStats(&after)
			if e != nil || !res.Committed || av != vertices || ae != edges || res.Vertices != uint64(vertices) || res.Edges != uint64(edges) {
				t.Fatal("actual full real graph load", e, av, ae)
			}
			if first.n != 0 && first != res.Root.tree {
				t.Fatal("exact native root tree", first, res.Root.tree)
			}
			first = res.Root.tree
			t.Logf("full native packed%t vertices%d edges%d loadAlloc%d loadNs%d nodeB%d spill%d chargedPeak%d root%x", packed, vertices, edges, after.TotalAlloc-before.TotalAlloc, loadNs, res.NodeBytes, res.Spilled, res.Peak, first.sum)
			runtime.GC()
			runtime.ReadMemStats(&before)
			st = time.Now()
			check, e := s.GraphCheck(r.ID, res.Root.Gen)
			checkNs := time.Since(st).Nanoseconds()
			runtime.ReadMemStats(&after)
			if e != nil || check.Vertices != uint64(vertices) || check.Edges != uint64(edges) {
				t.Fatal("actual whole source proof", e)
			}
			t.Logf("full native packed%t wholeCheckAlloc%d wholeCheckNs%d exact", packed, after.TotalAlloc-before.TotalAlloc, checkNs)
		}()
	}
}
