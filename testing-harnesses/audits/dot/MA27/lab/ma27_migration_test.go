package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkMA27Migration(b *testing.B) {
	for _, c := range []struct {
		name    string
		n, size int
		shared  bool
	}{
		{"shared", 18, 640 << 10, true}, {"distinct", 18, 640 << 10, false}, {"larger", 7, 2 << 20, false},
	} {
		b.Run(c.name, func(b *testing.B) {
			root := b.TempDir()
			src, e := OpenStore(root)
			if e != nil {
				b.Fatal(e)
			}
			if e = src.CreateBucket("data"); e != nil {
				b.Fatal(e)
			}
			for i := range c.n {
				seed := i
				if c.shared {
					seed = 19
				}
				if e = ma27Put(src, "data", fmt.Sprintf("migration/%04d", i), ma27Body(c.size, uint64(seed))); e != nil {
					b.Fatal(e)
				}
			}
			if e = src.Close(); e != nil {
				b.Fatal(e)
			}
			out := filepath.Join(b.TempDir(), "migration")
			b.ReportAllocs()
			b.SetBytes(int64(c.n * c.size))
			for b.Loop() {
				if e = copyLegacyStore(root, out); e != nil {
					b.Fatal(e)
				}
				b.StopTimer()
				if e = os.RemoveAll(out); e != nil {
					b.Fatal(e)
				}
				b.StartTimer()
			}
		})
	}
}
