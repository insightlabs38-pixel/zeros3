package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

// Test-only compact prefix-to-bundle incidence: exact existing find still decides.
func routes1140(v *bundleView) []uint32 {
	var a []uint32
	for i, b := range v.files {
		if i > 65535 {
			panic("reference fixture bound")
		}
		var prev uint32 = 1 << 16
		for _, sum := range b.sums {
			p := uint32(binary.BigEndian.Uint16(sum[:2]))
			if p == prev {
				continue
			}
			prev = p
			a = append(a, p<<16|uint32(i))
		}
	}
	slices.Sort(a)
	return a
}
func stock1140(v *bundleView, k *[32]byte) (int, *bundleRec) {
	for i, b := range v.files {
		if r, ok := b.find(k); ok {
			return i, r
		}
	}
	return -1, nil
}
func routed1140(v *bundleView, a []uint32, k *[32]byte) (int, *bundleRec) {
	p := uint32(binary.BigEndian.Uint16(k[:2])) << 16
	i := sort.Search(len(a), func(i int) bool { return a[i] >= p })
	for ; i < len(a) && a[i]&0xffff0000 == p; i++ {
		j := int(a[i] & 0xffff)
		if r, ok := v.files[j].find(k); ok {
			return j, r
		}
	}
	return -1, nil
}
func TestBacklogBundleLookup1140(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1140_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 8<<20 {
		t.Fatal("real ELF", e)
	}
	t.Logf("source sha=%x", sha256.Sum256(raw))
	for _, depth := range []int{8, 32, 96} {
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
				t.Fatal("native source proof", e)
			}
			slices.Reverse(paths)
			x, e := openBundles(paths, true)
			if e != nil {
				t.Fatal(e)
			}
			defer closeBundles(x)
			bv := x.bundles
			at := time.Now()
			a := routes1140(bv)
			build := time.Since(at)
			unique := map[[32]byte]bool{}
			var qs [][32]byte
			var records int
			for _, f := range bv.files {
				records += len(f.sums)
				for _, k := range f.sums {
					if !unique[k] {
						unique[k] = true
						qs = append(qs, k)
					}
				}
			}
			for _, k := range qs {
				i, r := stock1140(bv, &k)
				j, z := routed1140(bv, a, &k)
				if i != j || r != z || r == nil {
					t.Fatal("exact location")
				}
				b, e := bv.chunk(k)
				if e != nil || sha256.Sum256(b) != k {
					t.Fatal("actual chunk content", e)
				}
			}
			real := len(qs)
			for n := range real {
				sum := sha256.Sum256(fmt.Appendf(nil, "lookup-control-%d", n))
				if unique[sum] {
					t.Fatal("unexpected")
				}
				qs = append(qs, sum)
			}
			rng := rand.New(rand.NewPCG(1140, 1))
			rng.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
			for _, k := range qs {
				i, r := stock1140(bv, &k)
				j, z := routed1140(bv, a, &k)
				if i != j || r != z {
					t.Fatal("exact position and missing")
				}
			}
			t.Logf("bundlelookup1140 files=%d records=%d real=%d router_bytes=%d build_ns=%d", len(bv.files), records, real, len(a)*4, build.Nanoseconds())
			for rot := range 4 {
				for arm := range 2 {
					route := (rot+arm)%2 == 1
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					at = time.Now()
					var checksum int
					for range 12 {
						for i := range qs {
							var j int
							if route {
								j, _ = routed1140(bv, a, &qs[i])
							} else {
								j, _ = stock1140(bv, &qs[i])
							}
							checksum += j
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&after)
					t.Logf("bundlelookup1140 route=%t files=%d round=%d requests=%d alloc=%d ns=%d checksum=%d", route, len(paths), rot, len(qs)*12, after.TotalAlloc-before.TotalAlloc, elapsed.Nanoseconds(), checksum)
				}
			}
		})
	}
}
