package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestMA138Heldout(t *testing.T) {
	s := os.Getenv("ZS_MA138_HELDOUT")
	if s == "" {
		t.Skip("set ZS_MA138_HELDOUT=one|many|alternating")
	}
	a, err := os.ReadFile(os.Getenv("ZS_MA138_ASSET"))
	if err != nil {
		t.Fatal(err)
	}
	if len(a) < 2<<20 {
		t.Fatal("want at least 2 MiB authentic source")
	}
	long := make([]byte, 24<<20)
	for i := 0; i < len(long); {
		i += copy(long[i:], a)
	}
	small := a[:480<<10]
	tiny := a[:40<<10]
	sha := map[int][32]byte{len(long): sha256.Sum256(long), len(small): sha256.Sum256(small), len(tiny): sha256.Sum256(tiny)}
	jobs := 1
	if s == "many" {
		jobs = 24
	}
	if s == "alternating" {
		jobs = 12
	}
	root := t.TempDir()
	runtime.GC()
	runtime.GC()
	old := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(old)
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	gate, stop := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	defer func() { close(stop); wg.Wait() }()
	type result struct {
		err     error
		elapsed time.Duration
		size    int
		path    string
	}
	results := make(chan result, jobs)
	for i := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			data := long
			switch s {
			case "many":
				data = small
			case "alternating":
				if i%3 != 0 {
					data = tiny
				}
				if i%3 == 2 {
					time.Sleep(950 * time.Microsecond)
				}
			}
			start := time.Now()
			f, err := os.CreateTemp(root, "stream")
			if err != nil {
				results <- result{err: err}
				return
			}
			defer f.Close()
			path := f.Name()
			w := newPackWriter(f)
			defer w.close()
			w.Write(data)
			err = w.Flush()
			if err == nil && w.Sum() != sha[len(data)] {
				err = fmt.Errorf("unexpected pack hash")
			}
			if err == nil {
				err = f.Sync()
			}
			results <- result{err, time.Since(start), len(data), path}
			<-stop
		}()
	}
	t0 := time.Now()
	close(gate)
	shorts := []int64{}
	var checks []result
	for range jobs {
		out := <-results
		if out.err != nil {
			t.Fatal(out.err)
		}
		shorts = append(shorts, out.elapsed.Microseconds())
		checks = append(checks, out)
	}
	wall := time.Since(t0).Microseconds()
	runtime.ReadMemStats(&m1)
	sort.Slice(shorts, func(i, j int) bool { return shorts[i] < shorts[j] })
	for _, c := range checks {
		data, err := os.ReadFile(c.path)
		if err != nil || sha256.Sum256(data) != sha[c.size] || len(data) != c.size {
			t.Fatal("file bytes differ", s, c.size, err)
		}
		if c.size == len(tiny) && !bytes.Equal(data, tiny) {
			t.Fatal("tiny exact bytes differ")
		}
	}
	fmt.Printf("HOLD138\t%s\t%s\t%d\t%d\t%d\t%d\t%d\n", s, os.Getenv("ZS_MA138_ALL_WRITERS"),
		jobs, wall, shorts[(len(shorts)-1)/2], shorts[(len(shorts)-1)*95/100], m1.HeapAlloc-m0.HeapAlloc)
}
