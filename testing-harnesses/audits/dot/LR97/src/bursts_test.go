package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

type fixture197 struct {
	g    *nsGen
	f    *os.File
	body int64
}

func TestLR97ConcurrentScans(t *testing.T) {
	var corpus []fixture197
	for i := 0; i < 8; i++ {
		n, b, h := 14000, 31, 3
		if i%2 != 0 {
			n, b, h = 9000, 97, 10
		}
		g, _, f, size := genFixture159(t, n, b, h)
		corpus = append(corpus, fixture197{g, f, size})
	}
	workers := min(8, runtime.GOMAXPROCS(0))
	for _, jobs := range []int{1, 4, 12, 24} {
		modes := []string{"selected", "one-per-worker", "global-credit", "serial"}
		for rep := 0; rep < 4; rep++ {
			for j := range modes {
				mode := modes[(j+rep)%len(modes)]
				started := make(chan struct{})
				errors := make(chan error, jobs)
				var wg sync.WaitGroup
				budget := make(chan struct{}, 1)
				dur := make([]int64, jobs)
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				for i := range jobs {
					row := corpus[i%len(corpus)]
					wg.Go(func() {
						<-started
						now := time.Now()
						var e error
						switch mode {
						case "selected":
							e = scanParallel159(row.g, row.f, row.body, 64<<10, true)
						case "one-per-worker":
							e = pipeline197(row.g, row.f, row.body, 64<<10, workers, workers, true)
						case "global-credit":
							select {
							case budget <- struct{}{}:
								e = scanParallel159(row.g, row.f, row.body, 64<<10, true)
								<-budget
							default:
								e = scanGeneration159(row.g, row.f, row.body, 64<<10, true)
							}
						case "serial":
							e = scanGeneration159(row.g, row.f, row.body, 64<<10, true)
						}
						dur[i] = time.Since(now).Nanoseconds()
						errors <- e
					})
				}
				now := time.Now()
				close(started)
				wg.Wait()
				total := time.Since(now).Nanoseconds()
				runtime.ReadMemStats(&b)
				close(errors)
				for e := range errors {
					if e != nil {
						t.Fatal(e)
					}
				}
				slices.Sort(dur)
				p95 := dur[(len(dur)*95+99)/100-1]
				fmt.Printf("LR97BURST %d %d %d %s %d %d %d %d\n", workers, jobs, rep, mode, total, p95, b.TotalAlloc-a.TotalAlloc, int64(b.HeapAlloc)-int64(a.HeapAlloc))
			}
		}
	}
}
