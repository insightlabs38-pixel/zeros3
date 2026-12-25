package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogVolumeClip426(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	src = src[:8<<20]
	for _, geom := range []int{4 << 10, 64 << 10, 256 << 10} {
		for _, mode := range []string{"dense", "sparse"} {
			t.Run(mode, func(t *testing.T) {
				data := bytes.Clone(src)
				if mode == "sparse" {
					clear(data[1<<20 : 3<<20])
					clear(data[4<<20 : 7<<20])
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				v, e := s.VolumeImport(bytes.NewReader(data), int64(len(data)), VolumeGeometry{Block: geom})
				if e != nil {
					t.Fatal(e)
				}
				// Change an unaligned span across native rows, preserving the first generation.
				next := bytes.Clone(data)
				w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				off := int64((2 << 20) + 17)
				q := next[off : off+9001]
				copy(q, src[:len(q)])
				if _, e = w.WriteAt(q, off); e != nil {
					t.Fatal(e)
				}
				nv, e := w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				w.Close()
				if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
					t.Fatal(e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for g, expected := range map[uint64][]byte{v.Gen: data, nv.Gen: next} {
					r, e := s.VolumeOpenReader(v.Volume, g)
					if e != nil {
						t.Fatal(e)
					}
					for _, size := range []int{64, 4096, 65537, 1 << 20} {
						reps := 256
						if size >= 65537 {
							reps = 32
						}
						for rep := range 3 {
							for j := range 2 {
								candidate := (j+rep)%2 == 1
								p := make([]byte, size)
								var a, z runtime.MemStats
								runtime.ReadMemStats(&a)
								at := time.Now()
								for i := range reps {
									off := int64((i*97123 + 17) % (len(expected) - size))
									if candidate {
										e = r.view.readAt(p, off, nil)
									} else {
										e = r.view.readAt426Stock(p, off, nil)
									}
									if e != nil || !bytes.Equal(p, expected[off:off+int64(size)]) {
										t.Fatal("native exact clipped range", geom, g, off, e)
									}
								}
								wall := time.Since(at)
								runtime.ReadMemStats(&z)
								t.Logf("mode=%s geometry=%d gen=%d size=%d rep=%d candidate=%t reads=%d wall=%s alloc=%d", mode, geom, g, size, rep, candidate, reps, wall, z.TotalAlloc-a.TotalAlloc)
							}
						}
					}
					// Native aligned unchanged-path control, same physical
					// persisted data and exact output, at geometry multiples.
					for rep := range 3 {
						for j := range 2 {
							candidate := (rep+j)%2 == 1
							p := make([]byte, 1<<20)
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							for i := range 32 {
								off := int64(i%7) << 20
								if candidate {
									e = r.view.readAt(p, off, nil)
								} else {
									e = r.view.readAt426Stock(p, off, nil)
								}
								if e != nil || !bytes.Equal(p, expected[off:off+(1<<20)]) {
									t.Fatal("aligned exact control", e)
								}
							}
							wall := time.Since(at)
							runtime.ReadMemStats(&z)
							t.Logf("aligned_control mode=%s geometry=%d gen=%d rep=%d candidate=%t reads=32 wall=%s alloc=%d", mode, geom, g, rep, candidate, wall, z.TotalAlloc-a.TotalAlloc)
						}
					}

					r.Close()
				}
				if v, e := s.Verify(true); e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}
