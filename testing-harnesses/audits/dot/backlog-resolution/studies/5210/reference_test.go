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

type key5210 struct {
	tree   string
	gen    uint64
	commit [32]byte
}
type cache5210 struct {
	lines                 map[key5210]ftLineage
	hits, reads, fallback int
}

func (c *cache5210) bases(s *Store, a, b *FileTreeRoot, la, lb ftLineage) []ftKnown {
	var both []ftKnown
	for _, id := range slices.Sorted(maps.Keys(la)) {
		x, y := la[id], lb[id]
		if y.gen == 0 {
			continue
		}
		if y.gen < x.gen {
			x = y
		}
		both = append(both, x)
	}
	ls := make([]ftLineage, len(both))
	for i, x := range both {
		key := key5210{x.tree, x.gen, x.commit}
		if l, ok := c.lines[key]; ok {
			c.hits++
			ls[i] = l
			continue
		}
		c.reads++
		r, err := s.FileTreeRootAt(x.tree, x.gen)
		if err == nil && r.commit == x.commit && r.listed {
			l := s.ftLineage(r)
			c.lines[key] = l
			ls[i] = l
			continue
		}
		c.fallback++
		if err != nil || r.commit != x.commit {
			for _, side := range []*FileTreeRoot{a, b} {
				if f, e := s.FileTreeRootAt(side.Tree, 1); e == nil && f.OriginID == x.tree && f.OriginGen == x.gen && f.Origin == x.commit {
					r, err = f, nil
					break
				}
			}
			if err != nil {
				continue
			}
		}
		ls[i] = s.ftLineage(r)
	}
	var out []ftKnown
	for i := range both {
		older := false
		for j := range both {
			older = older || i != j && ls[j] != nil && ls[j].includes(both[i]) && !(ls[i] != nil && ls[i].includes(both[j]) && j > i)
		}
		if !older {
			out = append(out, both[i])
		}
	}
	return out
}
func (c *cache5210) holds(s *Store, id string, h *ftHeads) (map[uint64]string, error) {
	head, e := s.FileTreeRootAt(id, 0)
	if e != nil {
		return nil, e
	}
	mine := s.ftLineage(head)
	out := map[uint64]string{}
	for _, other := range h.ids {
		if other == id || h.heads[other] == nil {
			continue
		}
		theirs := h.lin[other]
		if _, ok := mine[other]; !ok {
			if _, ok := theirs[id]; !ok {
				continue
			}
		}
		for _, x := range c.bases(s, head, h.heads[other], mine, theirs) {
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
func TestBaseLineageCache5210(t *testing.T) {
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", "bytes", "bytes.go"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	put := func(id, path string, i int) {
		_, e := s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: path, Data: src[(i*97)%4096 : (i*97)%4096+1024]})
		})
		must(e)
	}
	chain := func(n int) []string {
		r, e := s.FileTreeCreate()
		must(e)
		ids := []string{r.Tree}
		for i := 0; i < n; i++ {
			id := ids[len(ids)-1]
			put(id, fmt.Sprintf("step-%03d", i), i)
			if i != n-1 {
				f, e := s.FileTreeFork(id, 0)
				must(e)
				ids = append(ids, f.Tree)
			}
		}
		return ids
	}
	dense := chain(64)
	measure := func(name string, ids []string) {
		h, e := s.readFTHeads()
		must(e)
		oracle := map[string]map[uint64]string{}
		var a, b runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&a)
		start := time.Now()
		for _, id := range ids {
			x, e := s.ftHoldsIn(id, h)
			must(e)
			oracle[id] = x
		}
		baseline := time.Since(start)
		runtime.ReadMemStats(&b)
		stockAlloc := b.TotalAlloc - a.TotalAlloc
		c := cache5210{lines: map[key5210]ftLineage{}}
		runtime.GC()
		runtime.ReadMemStats(&a)
		start = time.Now()
		for _, id := range ids {
			x, e := c.holds(s, id, h)
			must(e)
			if !maps.Equal(x, oracle[id]) {
				t.Fatalf("%s %s exact reasons: %v != %v", name, id, x, oracle[id])
			}
		}
		candidate := time.Since(start)
		runtime.ReadMemStats(&b)
		t.Logf("%s roots=%d selected=%d exact=true stock_wall=%s candidate_wall=%s stock_alloc=%d candidate_alloc=%d cached=%d hits=%d reads=%d fallback=%d", name, len(h.ids), len(ids), baseline, candidate, stockAlloc, b.TotalAlloc-a.TotalAlloc, len(c.lines), c.hits, c.reads, c.fallback)
	}
	measure("dense", dense)
	// Explicit mutation requires a newly observed plan, not stale cache reuse.
	must(s.FileTreeDelete(dense[0]))
	put(dense[len(dense)-1], "fresh", 83)
	measure("new-observation-after-delete-and-write", []string{dense[1], dense[2], dense[31], dense[63]})
	var sparse []string
	for i := 0; i < 16; i++ {
		sparse = append(sparse, chain(4)...)
	}
	measure("sparse-forest", sparse)
}
