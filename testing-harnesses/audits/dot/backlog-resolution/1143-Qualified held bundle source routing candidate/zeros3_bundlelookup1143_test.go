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

func TestBacklogBundleLookup1143(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1143_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("source identity", e)
	}
	for _, depth := range []int{3, 16, 64, 96} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			body := bytes.Clone(raw[1<<20 : 2<<20])
			v, e := s.VolumeImport(bytes.NewReader(body), int64(len(body)), VolumeGeometry{Block: 4096, Fanout: 64})
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			var paths []string
			var roots, hashes [][32]byte
			var gens []uint64
			export := func(prev uint64) {
				p := filepath.Join(dir, fmt.Sprintf("%04d.native", v.Gen))
				f, e := os.Create(p)
				if e != nil {
					t.Fatal(e)
				}
				_, e = s.VolumeBundleExport(v.Volume, v.Gen, prev, f)
				ce := f.Close()
				if e != nil || ce != nil {
					t.Fatal(e, ce)
				}
				paths = append(paths, p)
				roots = append(roots, v.commit)
				hashes = append(hashes, sha256.Sum256(body))
				gens = append(gens, v.Gen)
			}
			export(0)
			for i := range depth {
				prev := v.Gen
				w, e := s.VolumeOpenWriter(v.Volume, prev)
				if e != nil {
					t.Fatal(e)
				}
				for j := range 3 {
					off := ((i*73 + j*31) % (len(body) / 4096)) * 4096
					at := (6 << 20) + (i*3+j)*4096
					copy(body[off:off+4096], raw[at:at+4096])
					if _, e = w.WriteAt(body[off:off+4096], int64(off)); e != nil {
						t.Fatal(e)
					}
				}
				v, e = w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				export(prev)
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal("native source deep", e)
			}
			slices.Reverse(paths)
			for rot := range 3 {
				for arm := range 2 {
					candidate := (rot+arm)%2 == 1
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					start := time.Now()
					x, e := openBundles(paths, true)
					opened := time.Since(start)
					if e != nil {
						t.Fatal(e)
					}
					route := x.bundles.chunkRoutes
					if len(paths) >= 8 && len(route) == 0 || len(paths) < 8 && len(route) != 0 {
						t.Fatal("route admission")
					}
					if !candidate {
						x.bundles.chunkRoutes = nil
					}
					g, e := x.VolumeGenerations(v.Volume)
					if e != nil || len(g) != len(gens) {
						t.Fatal("generations")
					}
					start = time.Now()
					for i, gen := range gens {
						br := x.bundles.root(volumeKind, v.Volume, gen)
						if br == nil || br.commit != roots[i] {
							t.Fatal("root identity")
						}
						rd, e := x.VolumeOpenReader(v.Volume, gen)
						if e != nil {
							t.Fatal(e)
						}
						h := sha256.New()
						n, e := io.Copy(h, io.NewSectionReader(rd, 0, int64(len(body))))
						rd.Close()
						if e != nil || n != int64(len(body)) || !bytes.Equal(h.Sum(nil), hashes[i][:]) {
							t.Fatal("whole native content", e, i)
						}
					}
					read := time.Since(start)
					if e = closeBundles(x); e != nil {
						t.Fatal(e)
					}
					runtime.ReadMemStats(&a)
					t.Logf("bundlelookup1143 files=%d candidate=%t round=%d route_bytes=%d open_ns=%d read_ns=%d total_alloc=%d", len(paths), candidate, rot, len(route)*4, opened.Nanoseconds(), read.Nanoseconds(), a.TotalAlloc-b.TotalAlloc)
				}
			}
		})
	}
}
func TestBacklogBundleLookup1143Dense(t *testing.T) {
	// Metadata-only admission controls; no synthetic payload is claimed as native.
	v := newBundleView()
	for range 8 {
		v.files = append(v.files, &bundleFile{sums: make([][32]byte, 16385)})
	}
	v.planChunkRoutes()
	if v.chunkRoutes != nil {
		t.Fatal("dense admission")
	}
	v = newBundleView()
	for range 8 {
		v.files = append(v.files, &bundleFile{sums: nil})
	}
	v.planChunkRoutes()
	if v.chunkRoutes != nil {
		t.Fatal("empty admission")
	}
}
