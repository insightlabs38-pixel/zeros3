package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogTreeStatPaired751(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_751_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			if _, e = w.SyncDir(filepath.Join(root, "ext94", "tree"+fam), "", FileTreeSyncOptions{}); e != nil {
				t.Fatal(e)
			}
			for j := 0; j < 1024; j++ {
				p := fmt.Sprintf("deep/group%03d/sub%02d/a/b/c/d/e/f", j/32, (j/4)%8)
				if e = w.MkdirAll(p, 0755); e != nil {
					t.Fatal(e)
				}
				if e = w.Link("src/old.go", fmt.Sprintf("%s/file%04d", p, j)); e != nil {
					t.Fatal(e)
				}
			}
			rr, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			rd, e := s.FileTreeOpenReader(rr.Tree, rr.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			if e = rd.Check(); e != nil {
				t.Fatal(e)
			}
			var all []string
			if e = rd.Walk("", func(x FileTreeInfo) error { all = append(all, x.Path); return nil }); e != nil {
				t.Fatal(e)
			}
			random := append([]string(nil), all...)
			rng := rand.New(rand.NewSource(751))
			rng.Shuffle(len(random), func(i, j int) { random[i], random[j] = random[j], random[i] })
			mixed := append([]string(nil), random...)
			for j := 0; j < 80; j++ {
				mixed = append(mixed, "missing", "//src/./old.go", "src/old.go/child", "../invalid", "")
			}
			rng.Shuffle(len(mixed), func(i, j int) { mixed[i], mixed[j] = mixed[j], mixed[i] })
			for _, p := range []struct {
				name  string
				paths []string
			}{{"dfs", all}, {"random", random}, {"mixed", mixed}} {
				for _, n := range []int{32, 256, len(p.paths)} {
					paths := p.paths[:n]
					scalar := func() []FileTreeStatResult {
						out := make([]FileTreeStatResult, len(paths))
						for j, p := range paths {
							out[j].Path = p
							out[j].Info, out[j].Err = rd.Stat(p)
						}
						return out
					}
					want := scalar()
					for rep := 0; rep < 7; rep++ {
						for arm := 0; arm < 2; arm++ {
							mode := (rep + arm) % 2
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							var got []FileTreeStatResult
							if mode == 0 {
								got = scalar()
							} else {
								got, e = rd.StatMany(context.Background(), paths)
								if e != nil {
									t.Fatal(e)
								}
							}
							wall := time.Since(at)
							runtime.ReadMemStats(&b)
							for j, x := range got {
								if x.Path != want[j].Path || !stat749Same(stat749Result{x.Info, x.Err}, stat749Result{want[j].Info, want[j].Err}) {
									t.Fatal("exact", j)
								}
							}
							t.Logf("paired751 family=%s profile=%s count=%d mode=%d rep=%d alloc=%d wall=%s", fam, p.name, n, mode, rep, b.TotalAlloc-a.TotalAlloc, wall)
						}
					}
				}
			}
		})
	}
}
