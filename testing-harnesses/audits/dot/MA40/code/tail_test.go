package main

import (
	"bytes"
	"crypto/sha256"
	"hash"
	"io"
	"runtime"
	"testing"
)

type lr28HeapTap struct {
	h                  hash.Hash
	firstLen, consumed int
	sampled            bool
	alloc              uint64
}

func (w *lr28HeapTap) Write(p []byte) (int, error) {
	if !w.sampled && w.consumed >= w.firstLen && len(p) > 0 {
		// An allocation-lifetime observation, never part of any time benchmark.
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		w.alloc, w.sampled = m.HeapAlloc, true
	}
	w.consumed += len(p)
	return w.h.Write(p)
}

func TestMA40RawTailHeap(t *testing.T) {
	a, a0 := lr28Read(t, "lua.tar.zst"), lr28Read(t, "lua.tar")
	b, b0 := lr28Read(t, "synthetic-raw-frame.tar.zst"), lr28Read(t, "synthetic-raw-frame.tar")
	stream := bytes.Join([][]byte{a, b}, nil)
	want := sha256.New()
	want.Write(a0)
	want.Write(b0)
	expected := want.Sum(nil)
	keep := &lr28HeapTap{h: sha256.New(), firstLen: len(a0)}
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	before := m.HeapAlloc
	r, e := repZSParse(bytes.NewReader(stream), keep, io.Discard, repZSOptions{NoSeqModel: true})
	if e != nil || r.Stats.Frames != 2 || !keep.sampled || !bytes.Equal(expected, keep.h.Sum(nil)) {
		t.Fatalf("heap-lifetime proof: %v", e)
	}
	t.Logf("MA40LIVE baselineB=%d duringRawTailB=%d deltaB=%d", before, keep.alloc, int64(keep.alloc)-int64(before))
	runtime.KeepAlive(stream)
}
