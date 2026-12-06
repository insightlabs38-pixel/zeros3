package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type counting160 struct {
	r            io.ReaderAt
	bytes, calls atomic.Int64
}

func (w *counting160) ReadAt(p []byte, o int64) (int, error) {
	n, e := w.r.ReadAt(p, o)
	w.bytes.Add(int64(n))
	w.calls.Add(1)
	return n, e
}
func TestMA160JournalHash(t *testing.T) {
	size := int(nsHashBlock*3) + 4321
	bs := make([]byte, size)
	rand.New(rand.NewSource(160)).Read(bs)
	reader := bytes.NewReader(bs)
	full, e := blockbase160(reader, int64(size), nil, 0)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		name  string
		to    int64
		prior int
		trunc bool
	}{
		{"empty", 0, 0, false},
		{"small", 4096, 0, false},
		{"typical", 512 << 10, 0, false},
		{"medium", 2 << 20, 0, false},
		{"span", nsHashBlock + 711656, 0, false},
		{"reused-all", nsHashBlock * 3, 3, false},
		{"reused-last", nsHashBlock*3 + 4321, 3, false},
		{"short-read", 9000, 0, true},
	} {
		var in io.ReaderAt = reader
		if c.trunc {
			in = bytes.NewReader(bs[:c.to-13])
		}
		known := full[:c.prior]
		upto := int64(c.prior) * nsHashBlock
		expect, err := blockbase160(in, c.to, known, upto)
		variants := []struct {
			name string
			run  func(io.ReaderAt, int64, [][32]byte, int64) ([][32]byte, error)
		}{
			{"base", blockbase160}, {"early", blockearly160}, {"sized", blocksized160}, {"small", blocksmall160}, {"direct", blockdirect160}, {"combined", blockcombined160},
		}
		for rep := range 6 {
			for j := range variants {
				m := variants[(j+rep)%len(variants)]
				r := &counting160{r: in}
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				got, e := m.run(r, c.to, known, upto)
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				if (e == nil) != (err == nil) || e != nil && e.Error() != err.Error() || !reflect.DeepEqual(got, expect) {
					t.Fatalf("%s %s: got %v err %v expected %v", c.name, m.name, got, e, err)
				}
				fmt.Printf("MA160HASH %s %d %s %d %d %d %d\n", c.name, rep, m.name, ns, b.TotalAlloc-a.TotalAlloc, r.bytes.Load(), r.calls.Load())
			}
		}
	}
}
