package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math/rand/v2"
	"os"
	"testing"
)

func TestMA56ReadTablePriorityCap(t *testing.T) {
	for _, below := range []int{0, 1, 97} {
		g, keys := ma56CacheRows(t, rgReadTabMax+97, "dense")
		clear(g.rtab.used)
		for i, k := range keys {
			if i < rgReadTabMax+1-below {
				g.rtab.used[k] = true
			}
		}
		g.saveReadTab()
		raw := g.pc.get('R', g.rtab.k)
		if !bytes.Equal(raw, ma56Wire(g, keys)) {
			t.Fatalf("different canonical prefix with %d unfilled used rows", below)
		}
		f, err := os.ReadFile(g.pc.path(g.rtab.k))
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("MA56SAVE exact priority boundary offset=%d raw=%x file=%x", below, sha256.Sum256(raw), sha256.Sum256(f))
	}
}

func TestMA56ReadKeyRandomized(t *testing.T) {
	rng := rand.New(rand.NewPCG(56, 2193))
	receipt := sha256.New()
	for attempt := 0; attempt < 384; attempt++ {
		nodes := 1 + rng.IntN(100)
		g := &rgGraph{pc: &rgPlanCache{}, rtab: &rgReadTab{m: map[[16]byte]rgReadCosts{}, used: map[[16]byte]bool{}}, craw: []bool{true, false, true}}
		e := &rgEval{g: g, sel: make([]int32, nodes), dep: make([]int8, nodes), depOK: make([]bool, nodes)}
		mode := attempt % 5
		for i := 0; i < nodes; i++ {
			var buf [16]byte
			binary.LittleEndian.PutUint64(buf[:8], uint64(attempt))
			binary.LittleEndian.PutUint64(buf[8:], uint64(i))
			id := sha256.Sum256(buf[:])
			if mode == 2 && rng.IntN(21) == 0 {
				clear(id[:])
			}
			op := &rgOpt{id: id, comps: []int32{int32(rng.IntN(3))}}
			if i+1 < nodes {
				if mode == 0 || mode == 1 {
					op.bases = append(op.bases, int32(i+1))
				}
				for j := rng.IntN(5); j > 0; j-- {
					op.bases = append(op.bases, int32(i+1+rng.IntN(nodes-i-1)))
				}
			}
			g.nodes = append(g.nodes, &rgNode{size: 1 + int64(rng.IntN(1<<23)), live: rng.IntN(4) > 0, opts: []*rgOpt{op}})
			e.dep[i], e.depOK[i] = int8(rng.IntN(8)), true
			if mode > 1 && rng.IntN(5) == 0 {
				e.sel[i] = -1
			}
		}
		for _, v := range []int32{0, int32(rng.IntN(nodes))} {
			want, yes := ma56Oracle(g, e, v)
			_, got, ok, hit := ma56ReadCostKey(g, e, v, false)
			if ok != yes || hit || got != want {
				t.Fatalf("candidate=%d root=%d key=%x/%t want=%x/%t", attempt, v, got, ok, want, yes)
			}
			if ok {
				receipt.Write(got[:])
				g.rtab.m[got] = rgReadCosts{sparse: 3}
				if _, _, _, hit := ma56ReadCostKey(g, e, v, true); hit {
					t.Fatal("sparse-only entry accepted for whole model")
				}
				if c, _, _, hit := ma56ReadCostKey(g, e, v, false); !hit || c.sparse != 3 {
					t.Fatal("sparse-only hit lost")
				}
				delete(g.rtab.m, got)
			}
		}
	}
	t.Logf("MA56KEY randomized option graphs=384 roots=768 receipt=%x", receipt.Sum(nil))
}

func TestMA56ReadCacheAfterReopen(t *testing.T) {
	l := df24Lab(t)
	p := df24Policy(OptimizePolicy{})
	p.Apply = false
	a, err := l.s.AuthorityOptimize(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	l.close()
	l.open()
	b, err := l.s.AuthorityOptimize(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if b.Reuse == nil || b.Reuse.ReadHits == 0 {
		t.Fatalf("restart did not reuse modeled reads: %+v", b.Reuse)
	}
	norm := func(r OptimizeReport) []byte {
		data, e := json.Marshal([]any{r.Planned, r.Changes})
		mustOK(t, e)
		return data
	}
	raw := norm(a)
	if !bytes.Equal(raw, norm(b)) {
		t.Fatal("plan changed across close/reopen")
	}
	t.Logf("MA56PLAN after actual close/reopen changes=%d cached_reads=%d plan=%x", len(b.Changes), b.Reuse.ReadHits, sha256.Sum256(raw))
}
