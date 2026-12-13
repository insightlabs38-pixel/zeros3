package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// List snapshots from a single store may observe any prefix of the
// publisher; existing keys stay visible and no novel keys can appear.
func TestMA2762InventoryDuringPublication(t *testing.T) {
	b9Grouped(t, 128<<10)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.ensureFeature(agFeature))
	seedN := 8192
	addN := 64
	frame := func(i int) []byte {
		_, b := ma2757Record(t, i)
		return agFrame(agRecordFrame, b)
	}
	publish := func(fs [][]byte) error {
		s.auth.pubMu.Lock()
		defer s.auth.pubMu.Unlock()
		return s.agAppend(fs, nil)
	}
	start := make([][]byte, seedN)
	seed := make(map[[32]byte]bool, seedN)
	want := make(map[[32]byte]bool, seedN+addN)
	for i := range start {
		start[i] = frame(i)
		id := ma2744Digest(i)
		seed[id], want[id] = true, true
	}
	mustOK(t, publish(start))
	extra := make([][]byte, addN)
	for i := range extra {
		extra[i] = frame(i + seedN)
		want[ma2744Digest(i+seedN)] = true
	}
	var durations []int64
	var overlap atomic.Int64
	var completed atomic.Int64
	check := func(keys [][32]byte, final bool) error {
		if len(keys) < len(seed) || len(keys) > len(want) || final && len(keys) != len(want) {
			return fmt.Errorf("wrong inventory count %d", len(keys))
		}
		remaining := len(seed)
		for i, k := range keys {
			if !want[k] || i > 0 && bytes.Compare(keys[i-1][:], k[:]) >= 0 {
				return fmt.Errorf("nonexact/unsorted key %x", k)
			}
			if seed[k] {
				remaining--
			}
		}
		if remaining != 0 {
			return fmt.Errorf("missing seed keys %d", remaining)
		}
		return nil
	}
	ready := make(chan struct{})
	stop := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	began := time.Now()
	go func() {
		defer wg.Done()
		var listErr error
		for i := 0; i < 512; i++ {
			select {
			case <-stop:
				errs <- listErr
				return
			default:
			}
			before := completed.Load()
			if i == 0 {
				close(ready) // writer cannot complete before this first list interval
			}
			got, e := s.authFiles()
			after := completed.Load()
			if e == nil {
				e = check(got, false)
			}
			if e != nil {
				listErr = e
				break
			}
			if after > before {
				overlap.Add(1)
			}
		}
		errs <- listErr
	}()
	go func() {
		defer wg.Done()
		defer close(stop)
		<-ready
		for _, f := range extra {
			t0 := time.Now()
			e := publish([][]byte{f})
			durations = append(durations, time.Since(t0).Nanoseconds())
			if e != nil {
				errs <- e
				return
			}
			completed.Add(1)
		}
		errs <- nil
	}()
	wg.Wait()
	for i := 0; i < 2; i++ {
		mustOK(t, <-errs)
	}
	elapsed := time.Since(began).Nanoseconds()
	if overlap.Load() == 0 {
		t.Fatal("fixture did not overlap listing with writers")
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	k, e := re.authFiles()
	mustOK(t, e)
	mustOK(t, check(k, true))
	slices.Sort(durations)
	t.Logf("MA2762 arm=%s pair=%s overlap=%d retained=%d write_p95_ns=%d write_max_ns=%d elapsed_ns=%d",
		os.Getenv("MA2762_ARM"), os.Getenv("MA2762_PAIR"), overlap.Load(), len(k), durations[60], durations[63], elapsed)
}
