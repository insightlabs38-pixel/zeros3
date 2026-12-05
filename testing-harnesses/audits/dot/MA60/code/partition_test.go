package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func ma60PartitionGraph(shape string, n int) *rgGraph {
	g := &rgGraph{nodes: make([]*rgNode, n), cphys: make([]int64, n+256), csha: make([][32]byte, n+256)}
	for i := 0; i < n; i++ {
		var comps, bases []int32
		switch shape {
		case "singleton":
			comps = []int32{int32(i)}
		case "cohorts":
			comps = []int32{int32(i / 7), int32(n+i%3+i/35*3) % int32(n+256)}
		case "connected":
			comps = []int32{int32(i)}
			if i > 0 {
				bases = []int32{int32(i - 1)}
			}
		case "fanout":
			comps = []int32{int32(i), int32(n + i%4)}
			if i > 4 {
				bases = []int32{int32(i - 4)}
			}
		}
		g.nodes[i] = &rgNode{opts: []*rgOpt{{kind: rgCDC, comps: comps}, {kind: rgDelta, bases: bases, comps: comps}}}
	}
	return g
}

func ma60PartitionOracle(g *rgGraph) ([][]int32, []int32) {
	n := len(g.nodes)
	out := make([]int32, n)
	var parts [][]int32
	if g.pol.JointPlacement && n > 0 {
		a := make([]int32, n)
		for i := range a {
			a[i] = int32(i)
		}
		return [][]int32{a}, out
	}
	nbr := make([][]int32, n)
	h := map[int32][]int32{}
	add := func(a, b int32) { nbr[a] = append(nbr[a], b); nbr[b] = append(nbr[b], a) }
	for i, nd := range g.nodes {
		for _, op := range nd.opts {
			for _, b := range op.bases {
				add(int32(i), b)
			}
			for _, c := range op.comps {
				h[c] = append(h[c], int32(i))
			}
		}
	}
	for _, a := range h {
		for _, b := range a[1:] {
			add(a[0], b)
		}
	}
	seen := make([]bool, n)
	for i := range seen {
		if seen[i] {
			continue
		}
		seen[i] = true
		a := []int32{int32(i)}
		for k := 0; k < len(a); k++ {
			for _, j := range nbr[a[k]] {
				if !seen[j] {
					seen[j] = true
					a = append(a, j)
				}
			}
		}
		slices.Sort(a)
		for _, j := range a {
			out[j] = int32(len(parts))
		}
		parts = append(parts, a)
	}
	return parts, out
}
func TestMA60PartitionExact(t *testing.T) {
	m := uint64(600005)
	r := rand.New(rand.NewPCG(m, m^0x813daa))
	test := func(g *rgGraph) {
		t.Helper()
		want, ids := ma60PartitionOracle(g)
		g.partition()
		if !reflect.DeepEqual(g.parts, want) || !reflect.DeepEqual(g.partOf, ids) {
			t.Fatalf("partition contract: %v/%v vs %v/%v", g.parts, g.partOf, want, ids)
		}
	}
	for _, n := range []int{0, 1, 8, 71, 319, 4096} {
		for _, shape := range []string{"singleton", "cohorts", "connected", "fanout"} {
			g := ma60PartitionGraph(shape, n)
			test(g)
			g.pol.JointPlacement = true
			for i := range g.csha {
				g.csha[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
			}
			test(g)
			if n > 0 && !slices.IsSortedFunc(g.layoutOrder, func(a, b int32) int { return bytes.Compare(g.csha[a][:], g.csha[b][:]) }) {
				t.Fatal("joint placement physical order changed")
			}
		}
	}
	for k := 0; k < 500; k++ {
		n := r.IntN(70)
		g := ma60PartitionGraph("singleton", n)
		for i := range g.nodes {
			for j := range g.nodes[i].opts {
				p := g.nodes[i].opts[j]
				for range r.IntN(5) {
					p.comps = append(p.comps, int32(r.IntN(n+3)))
				}
				for range r.IntN(3) {
					p.bases = append(p.bases, int32(r.IntN(n)))
				}
			}
		}
		test(g)
		if k%50 == 0 {
			b, e := json.Marshal([]any{g.parts, g.partOf})
			mustOK(t, e)
			t.Logf("MA60PARTITION trial=%d nodes=%d groups=%d sha=%x", k, n, len(g.parts), sha256.Sum256(b))
		}
	}
}

func BenchmarkMA60Partition(b *testing.B) {
	for _, n := range []int{128, 8192, 65536} {
		for _, shape := range []string{"singleton", "cohorts", "connected", "fanout"} {
			g := ma60PartitionGraph(shape, n)
			b.Run(fmt.Sprintf("%s/%d", shape, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					g.partition()
				}
			})
		}
	}
}
