package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func ma61Cost(n, root int, edges []rgEdge, chosen []int) (float64, bool) {
	if n < 1 || len(chosen) != n-1 {
		return 0, false
	}
	parent := make([]int, n)
	for i := range parent {
		parent[i] = -1
	}
	var weights = make([]float64, n)
	for _, k := range chosen {
		if k < 0 || k >= len(edges) {
			return 0, false
		}
		e := edges[k]
		if e.to == root || e.to == e.from || parent[e.to] != -1 {
			return 0, false
		}
		parent[e.to], weights[e.to] = e.from, e.w
	}
	for v := 0; v < n; v++ {
		x := v
		for hops := 0; x != root; hops++ {
			if x < 0 || hops >= n {
				return 0, false
			}
			x = parent[x]
		}
	}
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	return sum, true
}
func ma61Brute(n, root int, edges []rgEdge) (float64, bool) {
	all := make([][]int, n)
	for i, e := range edges {
		if e.to != root && e.to != e.from {
			all[e.to] = append(all[e.to], i)
		}
	}
	taken := make([]int, 0, n-1)
	best := math.Inf(1)
	var apply func(int)
	apply = func(v int) {
		if v == n {
			if sum, ok := ma61Cost(n, root, edges, taken); ok && sum < best {
				best = sum
			}
			return
		}
		if v == root {
			apply(v + 1)
			return
		}
		for _, k := range all[v] {
			taken = append(taken, k)
			apply(v + 1)
			taken = taken[:len(taken)-1]
		}
	}
	apply(0)
	return best, !math.IsInf(best, 1)
}

func ma61Nested(n int, dense bool) (int, []rgEdge) {
	root := n - 1
	e := make([]rgEdge, 0, n*n)
	for i := 0; i < root; i++ {
		e = append(e, rgEdge{root, i, float64(8*n + i)})
	}
	if n >= 3 {
		e = append(e, rgEdge{0, 1, 0}, rgEdge{1, 0, 0})
		for k := 2; k < root; k++ {
			e = append(e, rgEdge{0, k, 0}, rgEdge{k, 0, float64(k)})
		}
		if dense {
			for i := 0; i < root; i++ {
				for j := 0; j < root; j++ {
					if i != j {
						e = append(e, rgEdge{i, j, float64(32*n + (13*i+j)%770)})
					}
				}
			}
		}
	}
	return root, e
}
func ma61Shape(name string, n int) (int, []rgEdge) {
	switch name {
	case "nested":
		return ma61Nested(n, false)
	case "dense":
		return ma61Nested(n, true)
	}
	// Stable shortest incoming parent for each vertex is acyclic.
	r, e := ma61Nested(n, false)
	for i := range e {
		if e[i].from != r {
			e[i].w += float64(20 * n)
		}
	}
	for i := 1; i < r; i++ {
		e = append(e, rgEdge{i - 1, i, 1})
	}
	return r, e
}

func TestMA61EdmondsOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(61024, 15599))
	h := sha256.New()
	for k := 0; k < 264; k++ {
		n := 1 + r.IntN(6)
		root := r.IntN(n)
		var edges []rgEdge
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if r.IntN(4) == 0 {
					edges = append(edges, rgEdge{i, j, float64(r.IntN(11) - 5)})
					if r.IntN(6) == 0 {
						edges = append(edges, rgEdge{i, j, float64(r.IntN(5) - 2)})
					}
				}
			}
		}
		if k%3 == 0 {
			for i := 0; i < n; i++ {
				if i != root {
					edges = append(edges, rgEdge{root, i, float64(r.IntN(3))})
				}
			}
		}
		saved := slices.Clone(edges)
		a := rgEdmonds(n, root, edges)
		if !reflect.DeepEqual(edges, saved) {
			t.Fatal("input graph mutated")
		}
		want, ok := ma61Brute(n, root, edges)
		if !ok && a != nil {
			t.Fatalf("returned arborescence for unreachable graph n=%d root=%d edges=%v", n, root, edges)
		}
		if ok {
			actual, valid := ma61Cost(n, root, edges, a)
			if !valid || actual != want {
				t.Fatalf("found %v (%v), want %v, n=%d root=%d edges=%v ids=%v", actual, valid, want, n, root, edges, a)
			}
		}
		b, e := json.Marshal(a)
		mustOK(t, e)
		h.Write(b)
	}
	for _, n := range []int{3, 17, 49, 111, 257} {
		for _, name := range []string{"nested", "dense", "acyclic"} {
			if n > 111 && name == "dense" {
				continue
			}
			root, e := ma61Shape(name, n)
			in := slices.Clone(e)
			ids := rgEdmonds(n, root, e)
			if !reflect.DeepEqual(in, e) {
				t.Fatal("stress mutated input")
			}
			w, ok := ma61Cost(n, root, e, ids)
			if !ok {
				t.Fatalf("invalid nested output n=%d", n)
			}
			b, err := json.Marshal(ids)
			mustOK(t, err)
			t.Logf("MA61EDMONDS case=%s n=%d edges=%d weight=%.0f ordered=%x", name, n, len(e), w, sha256.Sum256(b))
		}
	}
	t.Logf("MA61EDMONDS oracle_cases=264 ordered=%x", h.Sum(nil))
}

var ma61EdgeSink []int

func BenchmarkMA61Edmonds(b *testing.B) {
	for _, shape := range []string{"nested", "dense", "acyclic"} {
		for _, n := range []int{48, 112, 224} {
			if shape == "dense" && n > 112 {
				continue
			}
			root, edges := ma61Shape(shape, n)
			b.Run(fmt.Sprintf("%s/%d", shape, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma61EdgeSink = rgEdmonds(n, root, edges)
				}
			})
		}
	}
}
