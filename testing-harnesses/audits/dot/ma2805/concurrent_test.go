package main

import (
	"os"
	"sync"
	"testing"
)

func TestMA2805ConcurrentRows(t *testing.T) {
	dir := os.Getenv("MA2768_FIXTURE")
	if dir == "" {
		t.Skip("native archive fixture only")
	}
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	var r *locRun
	for _, ix := range s.packSnap().levels {
		if ix.run != nil && ix.run.run.rows != nil {
			r = ix.run.run
			break
		}
	}
	if r == nil {
		t.Fatal("mapped run needed")
	}
	const n = 4096
	disk := *r
	disk.rows = nil
	keys := make([]uint32, n)
	want := make([]locRec, n)
	for i := range keys {
		keys[i] = uint32((i*173 + 19) % r.count)
		mustOK(t, disk.readRow(keys[i], &want[i]))
	}
	var g sync.WaitGroup
	for j := 0; j < 8; j++ {
		g.Add(1)
		go func(j int) {
			defer g.Done()
			for q := 0; q < n; q++ {
				i := (q + j*509) % n
				var v locRec
				e := r.readRow(keys[i], &v)
				if e != nil || v != want[i] {
					t.Errorf("exact row mismatch at %d: %v", i, e)
					return
				}
			}
		}(j)
	}
	g.Wait()
	t.Log("MA2805 exact concurrent rows=32768 workers=8")
}
