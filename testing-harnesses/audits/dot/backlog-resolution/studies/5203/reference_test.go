package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Test-only immutable head/lineage census, preserving exact directed ftBases
// comparisons. It is not a live retention deletion plan or a cached epoch.
type ftHoldCensus5203 struct {
	frozen   *ftHeads
	incoming map[string][]string
	edges    int
}

func ftHoldCensusBuild5203(c *ftHeads) *ftHoldCensus5203 {
	out := &ftHoldCensus5203{frozen: c, incoming: map[string][]string{}}
	for _, id := range c.ids {
		for other := range c.lin[id] {
			if other != id && c.heads[other] != nil {
				out.incoming[other] = append(out.incoming[other], id)
				out.edges++
			}
		}
	}
	return out
}
func (c *ftHoldCensus5203) holds(s *Store, id string) (map[uint64]string, int, error) {
	head, e := s.FileTreeRootAt(id, 0)
	if e != nil {
		return nil, 0, e
	}
	mine := s.ftLineage(head)
	candidates := map[string]bool{}
	for other := range mine {
		if other != id && c.frozen.heads[other] != nil {
			candidates[other] = true
		}
	}
	for _, other := range c.incoming[id] {
		if other != id {
			candidates[other] = true
		}
	}
	out := map[uint64]string{}
	for _, other := range slices.Sorted(maps.Keys(candidates)) {
		oh := c.frozen.heads[other]
		if oh == nil {
			continue
		}
		for _, x := range s.ftBases(head, oh, mine, c.frozen.lin[other]) {
			if x.tree == id {
				out[x.gen] = "the common generation with " + other
				continue
			}
			if _, e := s.FileTreeRootAt(x.tree, x.gen); e != nil {
				if r, e := s.FileTreeRootAt(id, 1); e == nil && r.OriginID == x.tree && r.OriginGen == x.gen && r.Origin == x.commit {
					out[1] = "it stands for " + x.String() + ", the common generation with " + other
				}
			}
		}
	}
	return out, len(candidates), nil
}
func TestTreeHoldCensus5203(t *testing.T) {
	root := os.Getenv("ZS_GO_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "src", "bytes", "bytes.go"))
	if e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	var trees []string
	create := func(i int) *FileTreeRoot {
		r, e := s.FileTreeCreate()
		must(e)
		_, e = s.FileTreeApply(r.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: "source", Data: src[(i*97)%4096 : (i*97)%4096+2048]})
		})
		must(e)
		r, e = s.FileTreeRootAt(r.Tree, 0)
		must(e)
		trees = append(trees, r.Tree)
		return r
	}
	write := func(id, name string, i int) {
		_, e := s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: name, Data: src[(i*131)%4096 : (i*131)%4096+1024]})
		})
		must(e)
	}
	for sizeIndex, target := range []int{64, 256, 640} {
		for len(trees) < target {
			i := len(trees)
			parent := create(i)
			// Forest: actual independent source roots, two branch siblings and a chain.
			for j := 0; j < 3 && len(trees) < target; j++ {
				base := parent.Tree
				if j == 2 {
					base = trees[len(trees)-1]
				}
				fork, e := s.FileTreeFork(base, 0)
				must(e)
				trees = append(trees, fork.Tree)
				write(fork.Tree, fmt.Sprintf("branch-%d", j), i+j)
			}
			write(parent.Tree, "head", i)
		}
		// Actual merges and an explicit parent removal are separate snapshots.
		if sizeIndex == 1 {
			r, e := s.FileTreeMerge(trees[0], TreeMergeRequest{From: TransactionFrom{ID: trees[1]}})
			must(e)
			if r.Status != "merged" && r.Status != "fast-forward" {
				t.Fatalf("merge %+v", r)
			}
		}
		if sizeIndex == 2 {
			must(s.FileTreeDelete(trees[4]))
		}
		ids, e := s.rootIDs(fileTreeKind)
		must(e)
		t0 := time.Now()
		frozen, e := s.readFTHeads()
		must(e)
		headTime := time.Since(t0)
		t0 = time.Now()
		c := ftHoldCensusBuild5203(frozen)
		build := time.Since(t0)
		picked := ids
		if len(ids) > 256 {
			picked = nil
			for i := 0; i < 96; i++ {
				picked = append(picked, ids[i*(len(ids)-1)/95])
			}
		}
		// Deliberately change one own head while other heads stay frozen. Compare the same existing shared context.
		if sizeIndex == 1 {
			r, e := s.FileTreeMerge(trees[9], TreeMergeRequest{From: TransactionFrom{ID: trees[8]}})
			must(e)
			if r.Status != "merged" && r.Status != "fast-forward" {
				t.Fatalf("stale own head case %+v", r)
			}
		}
		oracle := map[string]map[uint64]string{}
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		t0 = time.Now()
		for _, id := range picked {
			x, e := s.ftHoldsIn(id, frozen)
			must(e)
			oracle[id] = x
		}
		stock := time.Since(t0)
		runtime.ReadMemStats(&after)
		stockAlloc := after.TotalAlloc - before.TotalAlloc
		runtime.GC()
		runtime.ReadMemStats(&before)
		t0 = time.Now()
		pairs := 0
		for _, id := range picked {
			x, n, e := c.holds(s, id)
			must(e)
			pairs += n
			if !maps.Equal(x, oracle[id]) {
				t.Fatalf("exact old current-head/frozen-other reasons %s want=%v got=%v", id, oracle[id], x)
			}
		}
		candidate := time.Since(t0)
		runtime.ReadMemStats(&after)
		t.Logf("actual heads=%d selected=%d frozen_head_wall=%v reverse_build_wall=%v incoming_edges=%d stock_pair_visits=%d indexed_pairs=%d stock_wall=%v candidate_wall=%v stock_alloc=%d candidate_alloc=%d exact=true", len(ids), len(picked), headTime, build, c.edges, len(picked)*(len(ids)-1), pairs, stock, candidate, stockAlloc, after.TotalAlloc-before.TotalAlloc)
	}
}

func TestTreeHoldDense5203(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", "bytes", "bytes.go"))
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	ids := []string{r.Tree}
	for i := 0; i < 96; i++ {
		id := ids[len(ids)-1]
		_, e = s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: fmt.Sprintf("step-%03d", i), Data: src[(i*97)%4096 : (i*97)%4096+1024]})
		})
		if e != nil {
			t.Fatal(e)
		}
		if i != 95 {
			f, e := s.FileTreeFork(id, 0)
			if e != nil {
				t.Fatal(e)
			}
			ids = append(ids, f.Tree)
		}
	}
	c, e := s.readFTHeads()
	if e != nil {
		t.Fatal(e)
	}
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	t0 := time.Now()
	indexed := ftHoldCensusBuild5203(c)
	build := time.Since(t0)
	runtime.ReadMemStats(&b)
	construction := b.TotalAlloc - a.TotalAlloc
	oracle := map[string]map[uint64]string{}
	t0 = time.Now()
	for _, id := range c.ids {
		x, e := s.ftHoldsIn(id, c)
		if e != nil {
			t.Fatal(e)
		}
		oracle[id] = x
	}
	stock := time.Since(t0)
	t0 = time.Now()
	pairs := 0
	for _, id := range c.ids {
		x, n, e := indexed.holds(s, id)
		if e != nil || !maps.Equal(x, oracle[id]) {
			t.Fatal("dense chain exact", id, e)
		}
		pairs += n
	}
	wall := time.Since(t0)
	t.Logf("actual dense chain heads=%d edges=%d stock_pairs=%d indexed_pairs=%d reverse_build=%v reverse_alloc=%d stock_wall=%v indexed_wall=%v exact=true", len(c.ids), indexed.edges, len(c.ids)*(len(c.ids)-1), pairs, build, construction, stock, wall)
}
