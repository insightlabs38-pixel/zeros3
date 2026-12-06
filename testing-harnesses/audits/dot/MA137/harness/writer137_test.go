package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"testing"
)

func TestMA137MediumFootprint(t *testing.T) {
	for _, n := range []int{packWriteBufBytes + 97, 1 << 20, 3 << 20} {
		payload := bytes.Repeat([]byte{37}, n)
		expected := sha256.Sum256(payload)
		dir := t.TempDir()
		runtime.GC()
		runtime.GC()
		old := debug.SetGCPercent(-1)
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		list := make([]*packWriter, 0, 12)
		fs := make([]*os.File, 0, 12)
		for range 12 {
			f, e := os.CreateTemp(dir, "pack*")
			if e != nil {
				t.Fatal(e)
			}
			w := newPackWriter(f)
			w.Write(payload)
			if e := w.Flush(); e != nil || w.Sum() != expected {
				t.Fatal("flush/hash", e)
			}
			list = append(list, w)
			fs = append(fs, f)
		}
		runtime.ReadMemStats(&m1)
		peak := 0
		for _, w := range list {
			count := len(w.free) + 1
			if count > packWriteBufs {
				t.Fatal("buffer ceiling exceeded", count, packWriteBufs)
			}
			peak = max(peak, count)
		}
		fmt.Printf("MEDIUM137\t%d\t%d\t%d\t%d\n", n, len(list), m1.HeapAlloc-m0.HeapAlloc, peak)
		for i, w := range list {
			w.close()
			fs[i].Close()
		}
		debug.SetGCPercent(old)
	}
}
func BenchmarkMA137Pipe(b *testing.B) {
	for _, q := range []struct {
		name string
		n    int
	}{{"small", 4096}, {"medium", 640 << 10}, {"wide", 16 << 20}} {
		b.Run(q.name, func(b *testing.B) {
			payload := bytes.Repeat([]byte{41}, q.n)
			root := b.TempDir()
			b.SetBytes(int64(q.n))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				f, e := os.CreateTemp(root, "pack*")
				if e != nil {
					b.Fatal(e)
				}
				w := newPackWriter(f)
				for off := 0; off < len(payload); off += 8192 {
					w.Write(payload[off:min(off+8192, len(payload))])
				}
				if e := w.Flush(); e != nil {
					b.Fatal(e)
				}
				w.close()
				f.Close()
				os.Remove(f.Name())
			}
		})
	}
}
