package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogBundleLookup1143Holdout(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1143_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("identity", e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dir := t.TempDir()
	type want struct {
		path, id   string
		root, body [32]byte
	}
	var all []want
	const size = 512 << 10
	for i := range 48 {
		data := raw[i*size : (i+1)*size]
		v, e := s.VolumeImport(bytes.NewReader(data), size, VolumeGeometry{Block: 4096, Fanout: 64})
		if e != nil {
			t.Fatal(e)
		}
		p := filepath.Join(dir, fmt.Sprintf("%02d.native", i))
		f, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.VolumeBundleExport(v.Volume, v.Gen, 0, f)
		ce := f.Close()
		if e != nil || ce != nil {
			t.Fatal(e, ce)
		}
		all = append(all, want{p, v.Volume, v.commit, sha256.Sum256(data)})
	}
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal("native source proof", e)
	}
	for _, n := range []int{12, 48} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var paths []string
			for _, w := range all[:n] {
				paths = append(paths, w.path)
			}
			for rot := range 4 {
				for arm := range 2 {
					fast := (rot+arm)%2 == 1
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					x, e := openBundles(paths, true)
					if e != nil {
						t.Fatal(e)
					}
					bv := x.bundles
					route := bv.chunkRoutes
					if len(route) == 0 {
						t.Fatal("selective holdout route")
					}
					// Scope: both arms have the same initialization; only read dispatch differs.
					if !fast {
						bv.chunkRoutes = nil
					}
					start := time.Now()
					for _, w := range all[:n] {
						rr := bv.root(volumeKind, w.id, 1)
						if rr == nil || rr.commit != w.root {
							t.Fatal("exact root")
						}
						rd, e := x.VolumeOpenReader(w.id, 1)
						if e != nil {
							t.Fatal(e)
						}
						h := sha256.New()
						k, e := io.Copy(h, io.NewSectionReader(rd, 0, size))
						rd.Close()
						if e != nil || k != size || !bytes.Equal(h.Sum(nil), w.body[:]) {
							t.Fatal("whole volume identity", e)
						}
					}
					read := time.Since(start)
					runtime.ReadMemStats(&a)
					if fast && rot == 0 {
						// Multiple existing immutable readers verify exact chunks from the same router.
						var wg sync.WaitGroup
						for worker := range 4 {
							wg.Go(func() {
								for i, bb := range bv.files {
									if i%4 != worker {
										continue
									}
									for _, k := range bb.sums {
										data, e := bv.chunk(k)
										if e != nil || sha256.Sum256(data) != k {
											t.Error("concurrent exact chunk", e)
										}
									}
								}
							})
						}
						wg.Wait()
					}
					if e = closeBundles(x); e != nil {
						t.Fatal(e)
					}
					t.Logf("bundlelookup1143_holdout files=%d candidate=%t round=%d route_bytes=%d read_ns=%d total_alloc=%d", n, fast, rot, len(route)*4, read.Nanoseconds(), a.TotalAlloc-b.TotalAlloc)
				}
			}
		})
	}
}
