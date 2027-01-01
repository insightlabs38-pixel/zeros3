package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestPlanLineageMemo5228(t *testing.T) {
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
	r, e := s.FileTreeCreate()
	must(e)
	ids := []string{r.Tree}
	for i := 0; i < 64; i++ {
		id := ids[len(ids)-1]
		put(id, fmt.Sprintf("step-%03d", i), i)
		if i != 63 {
			f, e := s.FileTreeFork(id, 0)
			must(e)
			ids = append(ids, f.Tree)
		}
	}
	// Native stock genDecide with no plan memo is the independent full-plan oracle.
	rules, e := parseGenRules([]byte(`{"rules":[{"id":"tree","kind":"tree","noncurrent_days":1}]}`))
	must(e)
	now := time.Now().UTC().Add(72 * time.Hour)
	roots, e := s.genSelected(rules)
	must(e)
	hc := &genHoldCtx{}
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	start := time.Now()
	for i := range roots {
		must(s.genDecide(rules, &roots[i], now, hc))
	}
	stock := time.Since(start)
	runtime.ReadMemStats(&b)
	stockAlloc := b.TotalAlloc - a.TotalAlloc
	runtime.GC()
	runtime.ReadMemStats(&a)
	start = time.Now()
	p, e := s.PlanGenLifecycle(rules, now, false)
	must(e)
	optimized := time.Since(start)
	runtime.ReadMemStats(&b)
	if !reflect.DeepEqual(roots, p.Roots) || len(p.Roots) != 64 {
		t.Fatal("exact plan decisions", len(roots), len(p.Roots))
	}
	t.Logf("actual full dense plan roots=%d held=%d ends=%d stock=%s optimized=%s stock_alloc=%d optimized_alloc=%d exact=true", len(roots), p.Held, p.Ends, stock, optimized, stockAlloc, b.TotalAlloc-a.TotalAlloc)
	heads, e := s.readFTHeads()
	must(e)
	m := &ftPlanMemo{}
	compare := func(id string) {
		x, e := s.ftHoldsPlan(id, heads, m)
		must(e)
		y, e := s.ftHoldsIn(id, heads)
		must(e)
		if !maps.Equal(x, y) {
			t.Fatal("same observed heads", id, x, y)
		}
	}
	compare(ids[63])
	if len(m.lines) == 0 || m.charge > 16<<20 {
		t.Fatal("positive cache")
	}
	epoch := m.epoch
	must(s.FileTreeDelete(ids[0]))
	compare(ids[63])
	if m.epoch.removed == epoch.removed {
		t.Fatal("removal epoch invisible")
	}
	epoch = m.epoch
	put(ids[63], "fresh", 83)
	compare(ids[63])
	if m.epoch.published == epoch.published {
		t.Fatal("publication epoch invisible")
	}
	t.Logf("deletion/publication invalidated exact reasons, final charged cache=%d", m.charge)
}
func TestPlanLineageMemoConcurrent5228(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	put := func(id string, i int) error {
		_, e := s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: fmt.Sprintf("p%d", i), Data: []byte("actual concurrent observation")})
		})
		return e
	}
	if e = put(r.Tree, 0); e != nil {
		t.Fatal(e)
	}
	fork, e := s.FileTreeFork(r.Tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = put(fork.Tree, 0); e != nil {
		t.Fatal(e)
	}
	heads, e := s.readFTHeads()
	if e != nil {
		t.Fatal(e)
	}
	m := &ftPlanMemo{}
	var wg sync.WaitGroup
	errs := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 20; i++ {
			if e := put(r.Tree, i); e != nil {
				errs <- e
				return
			}
		}
	}()
	for i := 0; i < 20; i++ {
		if _, e = s.ftHoldsPlan(fork.Tree, heads, m); e != nil {
			t.Fatal(e)
		}
	}
	wg.Wait()
	close(errs)
	if e = <-errs; e != nil {
		t.Fatal(e)
	}
	x, e := s.ftHoldsPlan(fork.Tree, heads, m)
	if e != nil {
		t.Fatal(e)
	}
	y, e := s.ftHoldsIn(fork.Tree, heads)
	if e != nil || !maps.Equal(x, y) {
		t.Fatal("stable final memo", e, x, y)
	}
	// Actual retention run uses ordinary holds and must retain branch common base.
	rules, e := parseGenRules([]byte(`{"rules":[{"id":"tree","kind":"tree","noncurrent_days":1}]}`))
	if e != nil {
		t.Fatal(e)
	}
	if e = s.SetGenRules(rules); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC().Add(72 * time.Hour)
	p, e := s.PlanGenLifecycle(rules, now, false)
	if e != nil {
		t.Fatal(e)
	}
	run, e := s.RunGenLifecycle(context.Background(), p, now, 1)
	if e != nil {
		t.Fatal(e)
	}
	if len(run.Removed) > 1 {
		t.Fatal("retirement max")
	}
	if _, e = s.FileTreeRootAt(r.Tree, 2); e != nil {
		t.Fatal("fork base was removed", e)
	}
}
