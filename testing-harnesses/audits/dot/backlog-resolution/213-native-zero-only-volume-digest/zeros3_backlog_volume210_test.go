package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogVolume210Digest(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LZRC131_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const bs = 4096
	for _, mode := range []string{"hole", "zero", "sparse", "mixed", "dense", "overlay", "fragmented-zero"} {
		t.Run(mode, func(t *testing.T) {
			size := int64(256<<20) + 137
			if mode == "dense" {
				size = 32 << 20
			}
			if mode == "hole" {
				size = (1 << 30) + 137
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			v, e := s.VolumeCreate(size, VolumeGeometry{})
			if e != nil {
				t.Fatal(e)
			}
			// Exact known data blocks and zero extents, independently regenerate SHA.
			data := map[uint64][]byte{}
			if mode != "hole" {
				w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				if mode == "zero" {
					if e = w.WriteZeroes(0, size); e != nil {
						t.Fatal(e)
					}
				} else if mode == "fragmented-zero" {
					for off := int64(0); off < size; off += 16 * bs {
						if e = w.WriteZeroes(off, min(int64(bs), size-off)); e != nil {
							t.Fatal(e)
						}
					}
				} else {
					step := uint64(128)
					switch mode {
					case "mixed":
						step = 8
					case "dense":
						step = 1
					case "overlay":
						step = 4096
					}
					blocks := uint64(size+bs-1) / bs
					for k := uint64(0); k < blocks; k += step {
						off := int64(k) * bs
						n := min(int64(bs), size-off)
						if mode != "dense" && k%(step*7) == 0 {
							if e = w.WriteZeroes(off, n); e != nil {
								t.Fatal(e)
							}
							continue
						}
						from := int(k*bs) % (len(raw) - bs)
						b := raw[from : from+int(n)]
						if x, e := w.WriteAt(b, off); e != nil || x != len(b) {
							t.Fatal(x, e)
						}
						data[k] = b
					}
				}
				v, e = w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				w.Close()
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			oracle := sha256.New()
			z := make([]byte, bs)
			for off := int64(0); off < size; off += bs {
				n := min(int64(bs), size-off)
				if b, ok := data[uint64(off/bs)]; ok {
					oracle.Write(b)
				} else {
					oracle.Write(z[:n])
				}
			}
			want := oracle.Sum(nil)
			for rep := 0; rep < 3; rep++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				sum, root, e := s.VolumeDigest(v.Volume, v.Gen)
				wall := time.Since(at)
				runtime.ReadMemStats(&b)
				if e != nil || root.Gen != v.Gen || !bytes.Equal(sum[:], want) {
					t.Fatal("whole exact mismatch", e)
				}
				t.Logf("mode=%s size=%d rep=%d root_data=%d overlay_rows=%d wall=%s alloc_bytes=%d allocations=%d", mode, size, rep, root.Data, root.Rows, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
		})
	}
}
