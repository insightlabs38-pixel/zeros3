package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
)

var lr69Live func(*repCLCtx)
var lr69Built func()

func liveIndex69(c *repCLCtx) (int, int) {
	var local [64]*repIXClassIndex
	q := local[:0]
	total := 0
	add := func(x *repIXClassIndex) {
		if x == nil {
			return
		}
		for _, o := range q {
			if o == x {
				return
			}
		}
		q = append(q, x)
		total += live116(x)
	}
	for _, v := range c.rowIdx {
		add(v)
	}
	for _, v := range c.rowByTables {
		add(v)
	}
	for _, v := range []*repIXClassIndex{c.strIdx, c.usIdx, c.guidIdx, c.blobPre, c.blobAll} {
		add(v)
	}
	return total, len(q)
}
func TestLR69PhysicalLife(t *testing.T) {
	for _, a := range assets116(t) {
		var parts [][]byte
		rep, e := repCLEncodeAt(a.f, bytes.NewReader(a.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(),
			Cut:  func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) },
			Emit: func(c []byte) error { parts = append(parts, bytes.Clone(c)); return nil },
		})
		if e != nil {
			t.Fatal(e)
		}
		force := os.Getenv("LR69_GC_EACH") == "1"
		if force {
			debug.FreeOSMemory()
		}
		var base, now, after runtime.MemStats
		runtime.ReadMemStats(&base)
		var maxBytes, maxIndexes, builds, phase, peakPhase int
		var maxHeap uint64
		lr69Built = func() { builds++ }
		lr69Live = func(c *repCLCtx) {
			phase++
			b, n := liveIndex69(c)
			if b > maxBytes {
				maxBytes, maxIndexes, peakPhase = b, n, phase
			}
			if force {
				runtime.GC()
				runtime.ReadMemStats(&now)
				maxHeap = max(maxHeap, now.HeapAlloc)
			}
		}
		raw, e := repCLDecode(rep.Meta, parts)
		lr69Live, lr69Built = nil, nil
		runtime.ReadMemStats(&after)
		if e != nil || !bytes.Equal(raw, a.buf) || phase == 0 {
			t.Fatal(a.name, e, phase)
		}
		h := sha256.New()
		for _, v := range parts {
			q := sha256.Sum256(v)
			h.Write(q[:])
		}
		delta := int64(maxHeap) - int64(base.HeapAlloc)
		if !force {
			delta = -1
		}
		t.Logf("physical69\t%s\t%v\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\t%x",
			a.name, force, phase, maxBytes, maxIndexes, peakPhase, builds, delta, after.TotalAlloc-base.TotalAlloc, sha256.Sum256(rep.Meta), h.Sum(nil))
	}
}
