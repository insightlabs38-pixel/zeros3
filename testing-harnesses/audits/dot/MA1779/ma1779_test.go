package main

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

type ma1779Call func([]casStaged) ([]string, error)

func ma1779Fixture(n int, dense bool) []casStaged {
	f := make([]casStaged, n)
	for i := range f {
		f[i].sum = sha256.Sum256([]byte(fmt.Sprintf("dir-%d", i)))
		if dense {
			f[i].sum[0] = byte(i % 4)
			f[i].sum[1] = byte(i % 16)
		}
	}
	return f
}
func TestMA1779EquivalentShardWork(t *testing.T) {
	for _, n := range []int{1, 32, 256} {
		for _, dense := range []bool{false, true} {
			for _, cache := range []bool{true, false} {
				t.Run(fmt.Sprintf("%d/dense=%t/cache=%t", n, dense, cache), func(t *testing.T) {
					old := pubAblate.noDirCache
					pubAblate.noDirCache = !cache
					defer func() { pubAblate.noDirCache = old; testDirEvent = nil }()
					type eventSet struct{ events, made []string }
					var cold, warm [2]eventSet
					f := ma1779Fixture(n, dense)
					for a := range 2 {
						s, e := OpenStore(t.TempDir())
						if e != nil {
							t.Fatal(e)
						}
						defer s.Close()
						fn := s.casEnsureShardDirs
						if a == 1 {
							fn = s.ma1779EnsureShardDirs
						}
						for _, p := range []*eventSet{&cold[a], &warm[a]} {
							var mu sync.Mutex
							testDirEvent = func(op, rel string) { mu.Lock(); defer mu.Unlock(); p.events = append(p.events, op+" "+rel) }
							made, e := fn(f)
							if e != nil {
								t.Fatal(e)
							}
							for _, d := range made {
								rel, e := filepath.Rel(s.root, d)
								if e != nil {
									t.Fatal(e)
								}
								p.made = append(p.made, rel)
							}
							slices.Sort(p.events)
							slices.Sort(p.made)
						}
						for _, c := range f {
							if !s.aaReady(c.sum[0]) || !s.bbReady(c.sum[0], c.sum[1]) {
								t.Fatal("readiness not published")
							}
						}
					}
					if !slices.Equal(cold[0].made, cold[1].made) || !slices.Equal(cold[0].events, cold[1].events) ||
						!slices.Equal(warm[0].made, warm[1].made) || !slices.Equal(warm[0].events, warm[1].events) {
						t.Fatalf("mkdir or sync work differed, cold=%d/%d warm=%d/%d", len(cold[0].events), len(cold[1].events), len(warm[0].events), len(warm[1].events))
					}
				})
			}
		}
	}
}
func TestMA1779WarmShardWork(t *testing.T) {
	for _, n := range []int{1, 32, 256} {
		for _, dense := range []bool{false, true} {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			f := ma1779Fixture(n, dense)
			if _, e = s.casEnsureShardDirs(f); e != nil {
				t.Fatal(e)
			}
			for pair := range 5 {
				for step := range 2 {
					arm := (pair + step) % 2
					fn := s.casEnsureShardDirs
					if arm == 1 {
						fn = s.ma1779EnsureShardDirs
					}
					loops := 8000
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					start := time.Now()
					for range loops {
						made, e := fn(f)
						if e != nil || len(made) != 0 {
							t.Fatal("unexpected warm work", e)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA1779 warm n=%d dense=%v pair=%d arm=%d ns_op=%.2f byte_op=%.2f alloc_op=%.2f", n, dense, pair, arm, float64(ns)/float64(loops), float64(b.TotalAlloc-a.TotalAlloc)/float64(loops), float64(b.Mallocs-a.Mallocs)/float64(loops))
				}
			}
			if e := s.Close(); e != nil {
				t.Fatal(e)
			}
		}
	}
}
