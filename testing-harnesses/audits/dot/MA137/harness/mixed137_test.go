package main

import (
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

func TestMA137ConcurrentMixed(t *testing.T) {
	const jobs = 12
	baseSizes := []int{4096, 640 << 10, 8 << 20}
	payload := [][]byte{}
	digests := [][32]byte{}
	for i, n := range baseSizes {
		data := make([]byte, n)
		for k := range data {
			data[k] = byte((k*13 + i*9) % 251)
		}
		payload = append(payload, data)
		digests = append(digests, sha256.Sum256(data))
	}
	root := t.TempDir()
	runtime.GC()
	runtime.GC()
	old := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(old)
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	type result struct {
		ms      time.Duration
		err     error
		n, held int
	}
	got := make(chan result, jobs)
	start := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup
	defer func() { close(stop); wg.Wait() }()
	for i := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			st := time.Now()
			f, err := os.CreateTemp(root, "pack*")
			size := len(payload[i%3])
			if err != nil {
				got <- result{err: err}
				return
			}
			w := newPackWriter(f)
			w.Write(payload[i%3])
			err = w.Flush()
			if err == nil && w.Sum() != digests[i%3] {
				err = fmt.Errorf("wrong digest for mixed writer %d", i)
			}
			got <- result{time.Since(st), err, size, len(w.free) + 1}
			<-stop
			w.close()
			f.Close()
			os.Remove(f.Name())
		}()
	}
	t0 := time.Now()
	close(start)
	vals := []time.Duration{}
	total, held := 0, 0
	for range jobs {
		r := <-got
		if r.err != nil {
			t.Fatal(r.err)
		}
		vals = append(vals, r.ms)
		total += r.n
		held += r.held
	}
	wall := time.Since(t0)
	runtime.ReadMemStats(&m1)
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	fmt.Printf("MIXED137\t%d\t%d\t%d\t%d\t%d\t%d\n", jobs, total, m1.HeapAlloc-m0.HeapAlloc, held, wall.Microseconds(), vals[(len(vals)-1)*95/100].Microseconds())
}
