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

func TestMA136ReopenBytes(t *testing.T) {
	for _, q := range []struct {
		label, kind string
		n, w        int
	}{
		{"tiny", "raw", 20, 64}, {"small", "deflate", 127, 768}, {"around-buffer", "raw", 15, 16384},
		{"over-buffer", "raw", 20, 16384}, {"codec", "native", 38, 131072},
	} {
		path, want := write128(t, q.n, q.w, q.kind)
		info, _, e := verifyPackFileReport(path, func(entry packEntry, data, stored []byte) bool {
			return len(data) == q.w && len(stored) == int(entry.stored)
		}, nil)
		if e != nil || len(want) != q.n {
			t.Fatal(q.label, e)
		}
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		fmt.Printf("PACK136\t%s\t%d\t%s\t%x\n", q.label, len(b), info.id, sha256.Sum256(b))
	}
}

func TestMA136FlushPhases(t *testing.T) {
	f, e := os.CreateTemp(t.TempDir(), "phase*")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	w := newPackWriter(f)
	defer w.close()
	chunks := [][]byte{[]byte("prefix!"), bytes.Repeat([]byte{23}, packWriteBufBytes-7), bytes.Repeat([]byte{56}, 17<<20)}
	var expected []byte
	for _, chunk := range chunks {
		w.Write(chunk)
		expected = append(expected, chunk...)
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}
		if want := sha256.Sum256(expected); w.Sum() != want {
			t.Fatalf("body hash after %d bytes", len(expected))
		}
		data, e := os.ReadFile(f.Name())
		if e != nil || !bytes.Equal(data, expected) {
			t.Fatal("phase bytes", e, len(data), len(expected))
		}
	}
}

func TestMA136WriterFootprint(t *testing.T) {
	runtime.GC()
	runtime.GC()
	old := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(old)
	root := t.TempDir()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	n := runtime.NumGoroutine()
	list := make([]*packWriter, 0, 24)
	fs := make([]*os.File, 0, 24)
	for range 24 {
		f, e := os.CreateTemp(root, "writer*")
		if e != nil {
			t.Fatal(e)
		}
		w := newPackWriter(f)
		w.Write([]byte("small record"))
		list = append(list, w)
		fs = append(fs, f)
	}
	runtime.ReadMemStats(&m1)
	fmt.Printf("LIVE136\t%d\t%d\t%d\n", len(list), m1.HeapAlloc-m0.HeapAlloc, runtime.NumGoroutine()-n)
	for i, w := range list {
		if e := w.Flush(); e != nil {
			t.Fatal(e)
		}
		w.close()
		fs[i].Close()
	}
}

func BenchmarkMA136WritePath(b *testing.B) {
	for _, z := range []struct {
		name  string
		bytes int
	}{{"small", 4096}, {"near", 170 << 10}, {"stream", 6 << 20}} {
		b.Run(z.name, func(b *testing.B) {
			data := bytes.Repeat([]byte{43}, z.bytes)
			root := b.TempDir()
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				f, e := os.CreateTemp(root, "p*")
				if e != nil {
					b.Fatal(e)
				}
				w := newPackWriter(f)
				for off := 0; off < len(data); off += 256 {
					w.Write(data[off:min(len(data), off+256)])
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

func BenchmarkMA136HeaderPath(b *testing.B) {
	payload := bytes.Repeat([]byte{84}, 64)
	hash := sha256.Sum256(payload)
	root := b.TempDir()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		f, e := os.CreateTemp(root, "pack*")
		if e != nil {
			b.Fatal(e)
		}
		w := newPackWriter(f)
		pb := &packBuilder{f: f, w: w, entries: make([]packEntry, 0, 512)}
		for range 512 {
			pb.addEncoded(hash, len(payload), payload, packCodecRaw)
		}
		if e := w.Flush(); e != nil {
			b.Fatal(e)
		}
		w.close()
		f.Close()
		os.Remove(f.Name())
	}
}
