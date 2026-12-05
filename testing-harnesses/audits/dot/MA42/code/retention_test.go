package main

import (
	"bytes"
	"compress/zlib"
	"io"
	"runtime"
	"testing"
)

// Model a bounded burst of 12 active Git inflaters and report retained heap
// after one and two idle collections. The pool may legally drop any entry.
func TestMA42PoolRetention(t *testing.T) {
	raw := bytes.Repeat([]byte("archive entry: alpha river brick "), 400)
	var compressed bytes.Buffer
	w := zlib.NewWriter(&compressed)
	if _, err := w.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	readHeap := func() uint64 {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	runtime.GC()
	runtime.GC()
	start := readHeap()
	var burst [12]*repGTzreader
	for i := range burst {
		z := repGTgetZReader()
		z.reset(bytes.NewReader(compressed.Bytes()), 0, int64(compressed.Len()), 0)
		if n, err := repGTinflateZlibFrom(z, int64(len(raw)), io.Discard); err != nil || n != int64(compressed.Len()) {
			t.Fatalf("pool stream %d: %d %v", i, n, err)
		}
		burst[i] = z
	}
	for i, z := range burst {
		repGTputZReader(z)
		if z.r != nil {
			t.Fatal("released inflater retained pack source")
		}
		burst[i] = nil
	}
	runtime.GC()
	first := readHeap()
	runtime.GC()
	second := readHeap()
	t.Logf("MA42POOL readers=%d heap=%d afterOneGC=%d afterTwoGCs=%d oneDelta=%d twoDelta=%d", len(burst), start, first, second, int64(first)-int64(start), int64(second)-int64(start))
	runtime.KeepAlive(&compressed)
}
