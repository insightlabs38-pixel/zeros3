package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogNativeNDVCacheBoundary1982(t *testing.T) {
	t.Setenv("ZEROS3_PLAN_CACHE", "64")
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer s.Close()
	a, e := os.ReadFile("/tmp/zs-resume/studies/1978/data/stable.parquet")
	ok(e)
	b, e := os.ReadFile("/tmp/zs-resume/studies/1978/data/edit.parquet")
	ok(e)
	id := newUUIDv7()
	p, e := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "data.parquet", Data: a})
	})
	ok(e)
	if p.Root.Gen != 1 {
		t.Fatal("initial generation")
	}
	baseline, e := s.ParquetNDV(t.Context(), id, 1, []string{"data.parquet"}, "", "int", 7, 8)
	ok(e)
	start := make(chan struct{})
	var wg sync.WaitGroup
	errc := make(chan error, 13)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 2; j++ {
				x, e := s.ParquetNDV(t.Context(), id, 1, []string{"data.parquet"}, "", "int", 7, 8)
				if e != nil {
					errc <- e
					continue
				}
				if x.CompactV3 != baseline.CompactV3 || x.CacheHits != 1 || x.ReadBytes != 0 {
					errc <- fmt.Errorf("old pinned cache mismatch")
				}
			}
		}()
	}
	close(start)
	p, e = s.FileTreeApply(id, FileTreeApplyOptions{Expect: 1}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "data.parquet", Data: b})
	})
	ok(e)
	if p.Root.Gen != 2 {
		t.Fatal("edit generation")
	}
	wg.Wait()
	close(errc)
	for e := range errc {
		t.Error(e)
	}
	fresh, e := s.ParquetNDV(t.Context(), id, 2, []string{"data.parquet"}, "", "int", 7, 8)
	ok(e)
	if fresh.CompactV3 == baseline.CompactV3 || fresh.CacheHits != 0 {
		t.Fatal("fresh edit identity")
	}
	// Local owned derived cache only. Damage the persisted cache records while no queries are running.
	dir := filepath.Join(root, rgPlanCacheDir, "ndv")
	fs, e := os.ReadDir(dir)
	ok(e)
	count := 0
	for _, f := range fs {
		if f.IsDir() {
			continue
		}
		p := filepath.Join(dir, f.Name())
		raw, e := os.ReadFile(p)
		ok(e)
		if len(raw) > 8 {
			raw[0] ^= 0x55
			ok(os.WriteFile(p, raw, 0600))
			count++
		}
	}
	if count == 0 {
		t.Fatal("derived cache did not persist")
	}
	x, e := s.ParquetNDV(t.Context(), id, 1, []string{"data.parquet"}, "", "int", 7, 8)
	ok(e)
	if x.CacheHits != 0 || x.ReadBytes == 0 || x.CompactV3 != baseline.CompactV3 {
		t.Fatal("cache corruption exact miss", x)
	}
	y, e := s.ParquetNDV(t.Context(), id, 2, []string{"data.parquet"}, "", "int", 7, 8)
	ok(e)
	if y.CacheHits != 0 || y.ReadBytes == 0 || y.CompactV3 != fresh.CompactV3 {
		t.Fatal("second content exact after cache loss", y)
	}
	z, e := s.ParquetNDV(t.Context(), id, 2, []string{"data.parquet"}, "", "int", 7, 9)
	ok(e)
	if z.CacheHits != 0 || z.Estimate != fresh.Estimate {
		t.Fatal("sketch capacity identity", z)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("12 concurrent old pinned queries while generation changed, %d corrupted disposable files recovered, capacity key isolated, deep success", count)
}
