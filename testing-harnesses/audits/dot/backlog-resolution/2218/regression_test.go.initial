package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogNativePerFileArrayImport2218(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/2198"
	ctx := context.Background()
	var manifest struct {
		Arrays map[string]struct {
			Logical int64
			SHA256  string
		}
		Files map[string]struct {
			Bytes  int64
			SHA256 string
		}
	}
	b, e := os.ReadFile(root + "/fixture.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			arm := (j + rep) % 2
			t.Run(fmt.Sprintf("rep=%d-arm=%d", rep, arm), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				peak := before.HeapAlloc
				stop := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(1)
				go func() {
					defer wg.Done()
					tm := time.NewTicker(2 * time.Millisecond)
					defer tm.Stop()
					for {
						select {
						case <-stop:
							return
						case <-tm.C:
							var m runtime.MemStats
							runtime.ReadMemStats(&m)
							peak = max(peak, m.HeapAlloc)
						}
					}
				}()
				start := time.Now()
				var r ArrayCommit
				if arm == 0 {
					r, e = s.stockArrayImport2218(ctx, root+"/data", "", "")
				} else {
					r, e = s.ArrayImportDir(ctx, root+"/data", "", "")
				}
				elapsed := time.Since(start)
				close(stop)
				wg.Wait()
				runtime.ReadMemStats(&after)
				peak = max(peak, after.HeapAlloc)
				must(e)
				check, e := s.ArrayCheck(r.Tree, r.Generation, "", true)
				must(e)
				if check.Damaged != 0 || len(check.Arrays) != len(manifest.Arrays) {
					t.Fatal(check)
				}
				for _, x := range check.Arrays {
					if manifest.Arrays[x.Path].SHA256 != x.Digest {
						t.Fatal("actual logical body mismatch", x)
					}
				}
				rd, e := s.FileTreeOpenReader(r.Tree, r.Generation)
				must(e)
				count := 0
				must(rd.Walk("", func(info FileTreeInfo) error {
					if info.Type != 0 {
						return nil
					}
					w, ok := manifest.Files[info.Path]
					if !ok {
						return fmt.Errorf("unexpected file %s", info.Path)
					}
					f, e := rd.Open(info.Path)
					if e != nil {
						return e
					}
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
					if e != nil || n != w.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != w.SHA256 {
						return fmt.Errorf("physical identity %s", info.Path)
					}
					count++
					return nil
				}))
				rd.Close()
				if count != len(manifest.Files) {
					t.Fatal("file coverage")
				}
				deep, e := s.Verify(true)
				must(e)
				if !deep.OK() {
					t.Fatal(deep.Issues)
				}
				t.Logf("actual arm=%d rep=%d files=%d physical=%d stored_new=%d peak_extra=%d alloc=%d wall=%v", arm, rep, r.Files, r.FileBytes, r.StoredNew, peak-before.HeapAlloc, after.TotalAlloc-before.TotalAlloc, elapsed)
			})
		}
	}
}

func TestBacklogNativePerFileArrayImportExisting2218(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	g, e := s.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2189/actual", "", "")
	must(e)
	n, e := s.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2196/data/weather-new", g.Tree, "other")
	must(e)
	if n.Generation != g.Generation+1 {
		t.Fatal("existing tree publication")
	}
	a, e := s.ArrayCheck(g.Tree, g.Generation, "plain", true)
	must(e)
	if a.Damaged != 0 || len(a.Arrays) != 1 || a.Arrays[0].Digest != "cc5279d7102d74ed22a07918b0711a3e92fa13f93ac9ebcabeec5d3f2341e013" {
		t.Fatal("old root identity", a)
	}
	b, e := s.ArrayCheck(g.Tree, n.Generation, "other", true)
	must(e)
	if b.Damaged != 0 || len(b.Arrays) != 1 || b.Arrays[0].Digest != "6297780dd3041822de3386e611740fe064a2d267ce55ec5519a74b7538077eb9" {
		t.Fatal("new subtree identity", b)
	}
	if _, e = s.ArrayImportDir(ctx, "/tmp/zs-resume/studies/2196/data/weather-new", g.Tree, "other"); e == nil {
		t.Fatal("existing path must refuse")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = s.ArrayImportDir(canceled, "/tmp/zs-resume/studies/2196/data/weather-new", g.Tree, "canceled"); e == nil {
		t.Fatal("canceled import")
	}
	rd, e := s.FileTreeOpenReader(g.Tree, 0)
	must(e)
	if rd.root.Gen != n.Generation {
		t.Fatal("failed/canceled generation advanced")
	}
	rd.Close()
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
