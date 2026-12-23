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

func TestBacklogVolume175(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, err := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{512, 2048, 3584} {
		for _, stride := range []int64{16 << 10, 128 << 20} {
			t.Run(fmt.Sprintf("%d/%d", count, stride), func(t *testing.T) {
				s, err := OpenStore(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				defer func() { s.Close() }()
				const bs = 4096
				vol, err := s.VolumeCreate(int64(count+64)*stride, VolumeGeometry{})
				if err != nil {
					t.Fatal(err)
				}
				w, err := s.VolumeOpenWriter(vol.Volume, vol.Gen)
				if err != nil {
					t.Fatal(err)
				}
				expected := map[int64]VolumeExtent{}
				for i := 0; i < 32; i++ {
					off := int64(i) * stride
					if err = w.WriteZeroes(off, bs); err != nil {
						t.Fatal(err)
					}
					expected[off] = VolumeExtent{Off: off, Len: bs, Zero: true}
				}
				v, err := w.Commit()
				if err != nil {
					t.Fatal(err)
				}
				for i := 32; i < count+32; i++ {
					off := int64(i) * stride
					if i%31 == 0 {
						start := i * bs % (len(raw) - bs)
						if n, e := w.WriteAt(raw[start:start+bs], off); e != nil || n != bs {
							t.Fatal(n, e)
						}
						expected[off] = VolumeExtent{Off: off, Len: bs}
					} else {
						if err = w.WriteZeroes(off, bs); err != nil {
							t.Fatal(err)
						}
						expected[off] = VolumeExtent{Off: off, Len: bs, Zero: true}
					}
				}
				for i := 0; i < 32; i += 3 {
					off := int64(i) * stride
					if err = w.Discard(off, bs); err != nil {
						t.Fatal(err)
					}
					delete(expected, off)
				}
				if stride > 64<<20 {
					// A zero extent spanning several scan windows exercises a cursor
					// starting inside a run row, not just at its boundary.
					off := int64(count+35) * stride
					length := int64(3<<26) + bs
					if err = w.WriteZeroes(off, length); err != nil {
						t.Fatal(err)
					}
					expected[off] = VolumeExtent{Off: off, Len: length, Zero: true}
				}
				v, err = w.Commit()
				if err != nil {
					t.Fatal(err)
				}
				w.Close()
				want := make([]VolumeExtent, 0, len(expected))
				for _, e := range expected {
					want = append(want, e)
				}
				slices.SortFunc(want, func(a, b VolumeExtent) int {
					if a.Off < b.Off {
						return -1
					}
					if a.Off > b.Off {
						return 1
					}
					return 0
				})
				if err = s.Close(); err != nil {
					t.Fatal(err)
				}
				// Keep path through the native Store root.
				s, err = OpenStore(s.root)
				if err != nil {
					t.Fatal(err)
				}
				r, err := s.VolumeOpenReader(v.Volume, v.Gen)
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close()
				const repeats = 12
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				for i := 0; i < repeats; i++ {
					var got []VolumeExtent
					if err = r.Extents(func(e VolumeExtent) error { got = append(got, e); return nil }); err != nil {
						t.Fatal(err)
					}
					if !slices.Equal(got, want) {
						t.Fatal("extent mismatch", len(got), len(want))
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				t.Logf("count=%d stride=%d root_runs=%d overlay_rows=%v extents=%d repeats=%d wall=%s bytes=%d allocations=%d", count, stride, len(v.runs), v.rows, len(want), repeats, elapsed, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				for _, e := range want {
					buf := make([]byte, bs)
					n, err := r.ReadAt(buf, e.Off)
					if err != nil || n != bs {
						t.Fatal(n, err)
					}
					if e.Zero {
						if !bytes.Equal(buf, make([]byte, bs)) {
							t.Fatal("zero mismatch")
						}
					} else {
						i := int(e.Off / stride)
						off := i * bs % (len(raw) - bs)
						if !bytes.Equal(buf, raw[off:off+bs]) {
							t.Fatal("data mismatch")
						}
					}
				}
				if count == 2048 && stride > 64<<20 {
					errs := make(chan error, 4)
					for range 4 {
						go func() {
							for range 3 {
								var got []VolumeExtent
								if err := r.Extents(func(e VolumeExtent) error { got = append(got, e); return nil }); err != nil {
									errs <- err
									return
								}
								if !slices.Equal(got, want) {
									errs <- fmt.Errorf("concurrent extent mismatch")
									return
								}
							}
							errs <- nil
						}()
					}
					for range 4 {
						if err := <-errs; err != nil {
							t.Error(err)
						}
					}
				}
				r.Close()
				proof, err := s.Verify(true)
				if err != nil || !proof.OK() {
					t.Fatal(err, proof.Issues)
				}
			})
		}
	}
}
