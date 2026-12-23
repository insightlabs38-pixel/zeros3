package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogVolume186Tree(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, fan := range []int{16, 64, 256, 1024} {
		for _, stride := range []int64{4096, 16384, 128 << 20} {
			t.Run(fmt.Sprintf("%d/%d", fan, stride), func(t *testing.T) {
				const count = 2048
				const bs = 4096
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				vol, e := s.VolumeCreate(int64(count+1)*stride, VolumeGeometry{Block: bs, Fanout: fan})
				if e != nil {
					t.Fatal(e)
				}
				w, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
				if e != nil {
					t.Fatal(e)
				}
				var want []VolumeExtent
				add := func(x VolumeExtent) {
					if n := len(want); n > 0 && want[n-1].Off+want[n-1].Len == x.Off && want[n-1].Zero == x.Zero {
						want[n-1].Len += x.Len
						return
					}
					want = append(want, x)
				}
				for i := range count {
					off := int64(i) * stride
					if i%17 == 0 {
						from := (i * bs) % (len(raw) - bs)
						if n, e := w.WriteAt(raw[from:from+bs], off); e != nil || n != bs {
							t.Fatal(n, e)
						}
						add(VolumeExtent{Off: off, Len: bs})
					} else {
						if e = w.WriteZeroes(off, bs); e != nil {
							t.Fatal(e)
						}
						add(VolumeExtent{Off: off, Len: bs, Zero: true})
					}
				}
				v, e := w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				w.Close()
				if len(v.runs) != 0 || v.tree.n == 0 {
					t.Fatal("fixture did not fold tree", v.rows)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				defer rd.Close()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for range 16 {
					got := make([]VolumeExtent, 0, len(want))
					if e = rd.Extents(func(x VolumeExtent) error { got = append(got, x); return nil }); e != nil || !slices.Equal(got, want) {
						t.Fatal("extent mismatch", e, len(got), len(want))
					}
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&b)
				t.Logf("fan=%d stride=%d extents=%d scans=16 wall=%s alloc_bytes=%d allocations=%d", fan, stride, len(want), elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				for i := range count {
					off := int64(i) * stride
					buf := make([]byte, bs)
					n, e := rd.ReadAt(buf, off)
					if e != nil || n != bs {
						t.Fatal(n, e)
					}
					if i%17 != 0 {
						if !bytes.Equal(buf, make([]byte, bs)) {
							t.Fatal("zero", i)
						}
					} else {
						from := (i * bs) % (len(raw) - bs)
						if !bytes.Equal(buf, raw[from:from+bs]) {
							t.Fatal("data", i)
						}
					}
					if stride > bs && i%31 == 0 {
						n, e := rd.ReadAt(buf, off+bs)
						if e != nil || n != bs || !bytes.Equal(buf, make([]byte, bs)) {
							t.Fatal("hole", i, n, e)
						}
					}
				}
				rd.Close()
				proof, e := s.Verify(true)
				if e != nil || !proof.OK() {
					t.Fatal(e, proof.Issues)
				}
			})
		}
	}
}
