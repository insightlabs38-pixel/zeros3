package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogVolume200Import(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LZRC131_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const size = (24 << 20) + 137
	const unit = 1 << 20
	for _, bs := range []int{4096, 65536, 262144} {
		for _, mode := range []string{"zero", "mixed", "dense", "sparse"} {
			t.Run(fmt.Sprintf("%d/%s", bs, mode), func(t *testing.T) {
				d := t.TempDir()
				want := make([]byte, size)
				var input io.Reader = bytes.NewReader(want)
				var active = [][2]int{{0, size}}
				switch mode {
				case "mixed":
					for at := 0; at < size; at += 3 * unit {
						copy(want[at:min(at+unit, size)], raw[at:])
					}
				case "dense":
					copy(want, raw)
				case "sparse":
					f, e := os.OpenFile(filepath.Join(d, "raw"), os.O_CREATE|os.O_RDWR, 0600)
					if e != nil {
						t.Fatal(e)
					}
					defer f.Close()
					if e = f.Truncate(size); e != nil {
						t.Fatal(e)
					}
					// A genuinely allocated zero extent, nonzero data and a partial tail.
					for _, span := range [][3]int{{unit, 2 * unit, 0}, {4 * unit, 6 * unit, 1}, {size - 137, size, 1}} {
						if span[2] == 1 {
							copy(want[span[0]:span[1]], raw[span[0]:])
						}
						if _, e = f.WriteAt(want[span[0]:span[1]], int64(span[0])); e != nil {
							t.Fatal(e)
						}
					}
					if e = f.Sync(); e != nil {
						t.Fatal(e)
					}
					active = nil
					for off := int64(0); off < size; {
						d, e := f.Seek(off, 3)
						if e != nil {
							break
						}
						h, e := f.Seek(d, 4)
						if e != nil {
							t.Fatal(e)
						}
						active = append(active, [2]int{int(d), int(min(h, size))})
						off = h
					}
					input = f
				}
				var expected []VolumeExtent
				for off := 0; off < size; off += bs {
					end := min(off+bs, size)
					data := false
					for _, r := range active {
						if off < r[1] && end > r[0] {
							data = true
							break
						}
					}
					if !data {
						continue
					}
					// A partial data region touching an otherwise hole may read zero
					// bytes; ordinary import stages the whole block as explicit zero.
					zero := true
					for _, x := range want[off:end] {
						if x != 0 {
							zero = false
							break
						}
					}
					n := int64(bs)
					if k := len(expected); k > 0 && expected[k-1].Zero == zero && expected[k-1].Off+expected[k-1].Len == int64(off) {
						expected[k-1].Len += n
					} else {
						expected = append(expected, VolumeExtent{Off: int64(off), Len: n, Zero: zero})
					}
				}
				s, e := OpenStore(filepath.Join(d, "store"))
				if e != nil {
					t.Fatal(e)
				}
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				v, e := s.VolumeImport(input, size, VolumeGeometry{Block: bs})
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("block=%d mode=%s import_wall=%s alloc_bytes=%d allocations=%d", bs, mode, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(filepath.Join(d, "store"))
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				sum, _, e := s.VolumeDigest(v.Volume, v.Gen)
				if e != nil || sum != sha256.Sum256(want) {
					t.Fatal("exact digest mismatch", e)
				}
				rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				var got []VolumeExtent
				e = rd.Extents(func(x VolumeExtent) error { got = append(got, x); return nil })
				rd.Close()
				if e != nil || !slices.Equal(got, expected) {
					t.Fatalf("extents mismatch %v got %v expected %v", e, got, expected)
				}
				p, e := s.Verify(true)
				if e != nil || !p.OK() {
					t.Fatal(e, p.Issues)
				}
				before, e := s.Volumes()
				if e != nil {
					t.Fatal(e)
				}
				if _, e = s.VolumeImport(bytes.NewReader(want[:4096]), 8192, VolumeGeometry{Block: bs}); e == nil {
					t.Fatal("short stream accepted")
				}
				after, e := s.Volumes()
				if e != nil || !slices.Equal(before, after) {
					t.Fatal("short stream published a volume", e)
				}
			})
		}
	}
}
