package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogBundleLookup1147(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1147_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("identity", e)
	}
	for _, depth := range []int{32, 96} {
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
			var gens []uint64
			type req struct {
				idx    int
				off, n int
				hash   [32]byte
			}
			var requests []req
			rng := rand.New(rand.NewPCG(1147, 1))
			export := func(prev uint64, modified []int) {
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
				idx := len(gens)
				paths = append(paths, p)
				gens = append(gens, v.Gen)
				for _, off := range modified {
					requests = append(requests, req{idx, off, 4096, sha256.Sum256(body[off : off+4096])})
				}
				for range 24 {
					n := []int{4096, 8192, 65536}[rng.IntN(3)]
					off := rng.IntN(len(body) - n + 1)
					requests = append(requests, req{idx, off, n, sha256.Sum256(body[off : off+n])})
				}
			}
			export(0, nil)
			for i := range depth {
				prev := v.Gen
				w, e := s.VolumeOpenWriter(v.Volume, prev)
				if e != nil {
					t.Fatal(e)
				}
				var mod []int
				for j := range 3 {
					off := ((i*73 + j*31) % (len(body) / 4096)) * 4096
					at := (6 << 20) + (i*3+j)*4096
					copy(body[off:off+4096], raw[at:at+4096])
					if _, e = w.WriteAt(body[off:off+4096], int64(off)); e != nil {
						t.Fatal(e)
					}
					mod = append(mod, off)
				}
				v, e = w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				export(prev, mod)
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal("source proof", e)
			}
			slices.Reverse(paths)
			rng.Shuffle(len(requests), func(i, j int) { requests[i], requests[j] = requests[j], requests[i] })
			for rot := range 5 {
				for arm := range 2 {
					fast := (rot+arm)%2 == 1
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					x, e := openBundles(paths, true)
					if e != nil {
						t.Fatal(e)
					}
					route := x.bundles.chunkRoutes
					if len(route) == 0 {
						t.Fatal("route")
					}
					if !fast {
						x.bundles.chunkRoutes = nil
					}
					start := time.Now()
					// Individual reader lifetime matches a selected random historical access.
					buf := make([]byte, 65536)
					var logical int
					for _, q := range requests {
						rd, e := x.VolumeOpenReader(v.Volume, gens[q.idx])
						if e != nil {
							t.Fatal(e)
						}
						n, e := rd.ReadAt(buf[:q.n], int64(q.off))
						rd.Close()
						if e != nil || n != q.n || sha256.Sum256(buf[:q.n]) != q.hash {
							t.Fatal("actual range identity", e)
						}
						logical += n
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					if e = closeBundles(x); e != nil {
						t.Fatal(e)
					}
					t.Logf("bundlelookup1147 files=%d candidate=%t round=%d queries=%d logical=%d ns=%d alloc=%d", len(paths), fast, rot, len(requests), logical, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc)
				}
			}
		})
	}
}
