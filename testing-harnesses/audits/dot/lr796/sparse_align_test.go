package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

type lr796Node struct {
	left, right, prev int
	score             int64
}

func lr796Sparse(a, b []uint32, cost []int64, capPairs int) (order, seq []uint32, value int64, pairs, nodesUsed int, ok bool) {
	where := make(map[uint32][]int, len(b))
	for j, k := range b {
		where[k] = append(where[k], j)
	}
	for _, k := range a {
		pairs += len(where[k])
		if pairs > capPairs {
			return nil, nil, 0, pairs, 0, false
		}
	}
	tree := make([]int, len(b)+1)
	nodes := make([]lr796Node, 1, min(pairs, len(a)+len(b))+1)
	best := func(n int) int {
		x := 0
		for n > 0 {
			if y := tree[n]; nodes[y].score > nodes[x].score {
				x = y
			}
			n -= n & -n
		}
		return x
	}
	for i, k := range a {
		js := where[k]
		for q := len(js) - 1; q >= 0; q-- {
			j := js[q]
			prev := best(j)
			value := nodes[prev].score + cost[k]
			if nodes[best(j+1)].score >= value {
				continue
			}
			at := len(nodes)
			nodes = append(nodes, lr796Node{i, j, prev, value})
			for x := j + 1; x < len(tree); x += x & -x {
				if nodes[tree[x]].score < value {
					tree[x] = at
				}
			}
		}
	}
	node := best(len(b))
	value = nodes[node].score
	var path []int
	for p := node; p != 0; p = nodes[p].prev {
		path = append(path, p)
	}
	order = make([]uint32, 0, len(a)+len(b))
	seq = make([]uint32, 0, cap(order))
	i, j := 0, 0
	for q := len(path) - 1; q >= 0; q-- {
		at := nodes[path[q]]
		for ; i < at.left; i++ {
			order = append(order, 0)
			seq = append(seq, a[i])
		}
		for ; j < at.right; j++ {
			order = append(order, 1)
			seq = append(seq, b[j])
		}
		order = append(order, 0, 1)
		seq = append(seq, a[i], b[j])
		i++
		j++
	}
	for ; i < len(a); i++ {
		order = append(order, 0)
		seq = append(seq, a[i])
	}
	for ; j < len(b); j++ {
		order = append(order, 1)
		seq = append(seq, b[j])
	}
	return order, seq, value, pairs, len(nodes), true
}

type lr796Case struct {
	a, b  []uint32
	costs []int64
}

func lr796BenchmarkInput(n int, repeats bool) lr796Case {
	r := rand.New(rand.NewPCG(796, 72))
	v := lr796Case{a: make([]uint32, n), b: make([]uint32, n), costs: make([]int64, n)}
	for i := range v.a {
		k := i
		if repeats {
			k %= 43
		}
		v.a[i] = uint32(k)
		v.b[(i+n/2)%n] = uint32(k)
		v.costs[i] = int64(1 + r.IntN(256<<10))
	}
	return v
}
func TestLR796ExactSparseSolver(t *testing.T) {
	for _, n := range []int{1, 64, 800, 1500} {
		for _, repeats := range []bool{false, true} {
			v := lr796BenchmarkInput(n, repeats)
			_, _, exact, _ := lr794Aligned(v.a, v.b, v.costs)
			_, _, got, r, k, ok := lr796Sparse(v.a, v.b, v.costs, 1<<17)
			if !ok || exact != got {
				t.Fatal(n, repeats, exact, got, r, k)
			}
			t.Logf("LR796 sparse n=%d repeats=%v pairs=%d predecessor_nodes=%d matched_cost=%d", n, repeats, r, k, got)
		}
	}
	x := make([]uint32, 1000)
	if _, _, _, _, _, ok := lr796Sparse(x, x, []int64{4}, 65536); ok {
		t.Fatal("dense repeated matches must take fallback")
	}
}

var lr796Sink int64

func BenchmarkLR796PlannerOnly(b *testing.B) {
	for _, l := range []struct {
		name   string
		n      int
		repeat bool
	}{{"sparse", 1500, false}, {"dense-repeat", 800, true}} {
		v := lr796BenchmarkInput(l.n, l.repeat)
		for _, on := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/%t", l.name, on), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if on {
						_, _, lr796Sink, _, _, _ = lr796Sparse(v.a, v.b, v.costs, 1<<17)
					} else {
						_, _, lr796Sink, _ = lr794Aligned(v.a, v.b, v.costs)
					}
				}
			})
		}
	}
}
