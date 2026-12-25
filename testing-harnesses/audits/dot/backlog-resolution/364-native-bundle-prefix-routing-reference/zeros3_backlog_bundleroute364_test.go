package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogBundleRoute364(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	for _, depth := range []int{8, 32, 63} {
		t.Run(fmt.Sprint(depth), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			base := bytes.Clone(raw[1<<20 : 5<<20])
			g := VolumeGeometry{Block: 4096, Fanout: 64}
			v, e := s.VolumeImport(bytes.NewReader(base), int64(len(base)), g)
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			var paths []string
			var bodies [][]byte
			var gens []uint64
			export := func(v *VolumeRoot, prior uint64) {
				p := filepath.Join(dir, fmt.Sprintf("%03d.native", v.Gen))
				f, e := os.Create(p)
				if e != nil {
					t.Fatal(e)
				}
				_, e = s.VolumeBundleExport(v.Volume, v.Gen, prior, f)
				ce := f.Close()
				if e != nil || ce != nil {
					t.Fatal(e, ce)
				}
				paths = append(paths, p)
				gens = append(gens, v.Gen)
				bodies = append(bodies, bytes.Clone(base))
			}
			export(v, 0)
			for i := 0; i < depth; i++ {
				prior := v.Gen
				w, e := s.VolumeOpenWriter(v.Volume, prior)
				if e != nil {
					t.Fatal(e)
				}
				off := (i * 73 % (len(base) / 4096)) * 4096
				copy(base[off:off+4096], raw[(6<<20)+i*4096:(6<<20)+(i+1)*4096])
				if _, e = w.WriteAt(base[off:off+4096], int64(off)); e != nil {
					t.Fatal(e)
				}
				v, e = w.Commit()
				w.Close()
				if e != nil {
					t.Fatal(e)
				}
				export(v, prior)
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal("native source full proof", e, p.Issues)
			}
			for i, j := 0, len(paths)-1; i < j; i, j = i+1, j-1 {
				paths[i], paths[j] = paths[j], paths[i]
			}
			for rot := 0; rot < 2; rot++ {
				for a := 0; a < 3; a++ {
					prefix := []int{0, 8, 12}[(rot+a)%3]
					at := time.Now()
					view, e := openBundles(paths, true)
					openWall := time.Since(at)
					if e != nil {
						t.Fatal(e)
					}
					b := view.bundles
					var build time.Duration
					var records int
					if prefix > 0 {
						if len(b.files) > 64 {
							t.Fatal("reference width")
						}
						at = time.Now()
						b.backlogBits364 = prefix
						b.backlogRoute364 = make([]uint64, 1<<prefix)
						for i, f := range b.files {
							records += len(f.sums)
							for _, sum := range f.sums {
								k := int(binary.BigEndian.Uint16(sum[:2])) >> (16 - prefix)
								b.backlogRoute364[k] |= uint64(1) << i
							}
						}
						build = time.Since(at)
					} else {
						for _, f := range b.files {
							records += len(f.sums)
						}
					}
					rng := rand.New(rand.NewPCG(364, 1))
					at = time.Now()
					var requested int64
					for j := 0; j < 256; j++ {
						i := len(gens) - 1
						if j%3 == 0 {
							i = rng.IntN(len(gens))
						}
						rd, e := view.VolumeOpenReader(v.Volume, gens[i])
						if e != nil {
							t.Fatal(e)
						}
						n := 4096
						if j%4 == 0 {
							n = 64 << 10
						}
						off := rng.IntN(len(base) - n + 1)
						got := make([]byte, n)
						k, e := rd.ReadAt(got, int64(off))
						rd.Close()
						if e != nil || k != n || !bytes.Equal(got, bodies[i][off:off+n]) {
							t.Fatal("actual native in-place random range", i, j, e, k)
						}
						requested += int64(n)
					}
					wall := time.Since(at)
					// Every actual full generation has its own exact native body and proof.
					for i := range gens {
						rd, e := view.VolumeOpenReader(v.Volume, gens[i])
						if e != nil {
							t.Fatal(e)
						}
						got := make([]byte, len(base))
						n, e := rd.ReadAt(got, 0)
						rd.Close()
						if e != nil || n != len(base) || sha256.Sum256(got) != sha256.Sum256(bodies[i]) {
							t.Fatal("exact full generation", i, e, n)
						}
					}
					t.Logf("files=%d depth=%d prefix=%d rot=%d native_records=%d route_bytes=%d open_verify_wall=%s route_build_wall=%s requested=%d actual_range_wall=%s total_verified_chunk_calls_with_full=%d total_file_probes_with_full=%d", len(b.files), depth, prefix, rot, records, 8*len(b.backlogRoute364), openWall, build, requested, wall, b.backlogCalls364.Load(), b.backlogProbes364.Load())
					if e = closeBundles(view); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}
