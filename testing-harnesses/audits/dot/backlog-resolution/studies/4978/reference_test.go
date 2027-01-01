package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Test-only immutable head/lineage census, preserving exact directed ftBases
// comparisons. It is not a live retention deletion plan or a cached epoch.
type ftHoldCensus4978 struct {
	heads   map[string]*FileTreeRoot
	lineage map[string]ftLineage
	related map[string]map[string]bool
}

func ftHoldCensusBuild4978(s *Store) (*ftHoldCensus4978, error) {
	ids, e := s.rootIDs(fileTreeKind)
	if e != nil {
		return nil, e
	}
	c := &ftHoldCensus4978{map[string]*FileTreeRoot{}, map[string]ftLineage{}, map[string]map[string]bool{}}
	for _, id := range ids {
		h, e := s.FileTreeRootAt(id, 0)
		if e != nil {
			continue
		}
		c.heads[id] = h
		c.lineage[id] = s.ftLineage(h)
		c.related[id] = map[string]bool{}
	}
	for id, l := range c.lineage {
		for other := range l {
			if id != other && c.heads[other] != nil {
				c.related[id][other] = true
				c.related[other][id] = true
			}
		}
	}
	return c, nil
}
func (c *ftHoldCensus4978) holds(s *Store, id string) (map[uint64]string, error) {
	head := c.heads[id]
	if head == nil {
		return nil, fmt.Errorf("missing head %s", id)
	}
	out := map[uint64]string{}
	// rootIDs is ordered; verify full reason strings, not only generation keys.
	for _, other := range slices.Sorted(maps.Keys(c.related[id])) {
		for _, x := range s.ftBases(head, c.heads[other], c.lineage[id], c.lineage[other]) {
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
	return out, nil
}
func TestTreeHoldCensus4978(t *testing.T) {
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
		c, e := ftHoldCensusBuild4978(s)
		must(e)
		built := time.Since(t0)
		picked := ids
		if len(ids) > 256 {
			picked = nil
			for i := 0; i < 96; i++ {
				picked = append(picked, ids[i*(len(ids)-1)/95])
			}
		}
		var stock, candidate time.Duration
		holds, edges := 0, 0
		for i, id := range picked {
			var a, b map[uint64]string
			if i%2 == 0 {
				t0 = time.Now()
				a, e = s.ftHolds(id)
				stock += time.Since(t0)
				must(e)
				t0 = time.Now()
				b, e = c.holds(s, id)
				candidate += time.Since(t0)
				must(e)
			} else {
				t0 = time.Now()
				b, e = c.holds(s, id)
				candidate += time.Since(t0)
				must(e)
				t0 = time.Now()
				a, e = s.ftHolds(id)
				stock += time.Since(t0)
				must(e)
			}
			if !maps.Equal(a, b) {
				t.Fatalf("hold mismatch %s: stock%v proposed%v", id, a, b)
			}
			holds += len(a)
			edges += len(c.related[id])
		}
		t.Logf("heads=%d compared=%d holds=%d directed_edges=%d census_ms=%.3f stock_ms=%.3f candidate_ms=%.3f exact=true", len(ids), len(picked), holds, edges, float64(built)/1e6, float64(stock)/1e6, float64(candidate)/1e6)
	}
}
