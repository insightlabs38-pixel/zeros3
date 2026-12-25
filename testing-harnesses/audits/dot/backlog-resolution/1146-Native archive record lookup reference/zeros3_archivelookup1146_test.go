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

func archRoutes1146(v *bundleView) []uint32 {
	var a []uint32
	for i, f := range v.archives {
		prev := uint32(1 << 16)
		for _, rec := range f.byDig {
			p := uint32(binary.BigEndian.Uint16(f.rec(int(rec))[:2]))
			if p != prev {
				a = append(a, p<<16|uint32(i))
				prev = p
			}
		}
	}
	slices.Sort(a)
	return a
}
func archStock1146(v *bundleView, k *[32]byte) (int, int) {
	for i, a := range v.archives {
		if j, ok := a.find(k); ok {
			return i, j
		}
	}
	return -1, -1
}
func archRouted1146(v *bundleView, rt []uint32, k *[32]byte) (int, int) {
	p := uint32(binary.BigEndian.Uint16(k[:2])) << 16
	i := sort.Search(len(rt), func(i int) bool { return rt[i] >= p })
	for ; i < len(rt) && rt[i]&0xffff0000 == p; i++ {
		a := int(rt[i] & 0xffff)
		if j, ok := v.archives[a].find(k); ok {
			return a, j
		}
	}
	return -1, -1
}
func TestBacklogArchiveLookup1146(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1146_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("source identity", e)
	}
	for _, depth := range []int{8, 32} {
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
			write := func(base *Store) {
				p := filepath.Join(dir, fmt.Sprintf("%04d.native", v.Gen))
				f, e := os.Create(p)
				if e != nil {
					t.Fatal(e)
				}
				_, e = writeArchive(s, base, []archiveRoot{{Kind: "volume", ID: v.Volume, Generation: v.Gen}}, f, archiveOptions{codec: archGzip, workers: 2})
				ce := f.Close()
				if e != nil || ce != nil {
					t.Fatal(e, ce)
				}
				paths = append(paths, p)
			}
			write(nil)
			base, e := openBundles(paths, false)
			if e != nil {
				t.Fatal(e)
			}
			defer closeBundles(base)
			for i := range depth {
				w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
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
				write(base)
			}
			p, e := s.Verify(true)
			if e != nil || !p.OK() {
				t.Fatal("source proof", e)
			}
			slices.Reverse(paths)
			if _, e = verifyArchives(paths); e != nil {
				t.Fatal("native archive full verification", e)
			}
			x, e := openBundles(paths, false)
			if e != nil {
				t.Fatal(e)
			}
			defer closeBundles(x)
			bv := x.bundles
			at := time.Now()
			rt := archRoutes1146(bv)
			build := time.Since(at)
			unique := map[[32]byte]bool{}
			var qs [][32]byte
			records := 0
			for _, f := range bv.archives {
				records += len(f.byDig)
				for _, i := range f.byDig {
					var k [32]byte
					copy(k[:], f.rec(int(i))[:32])
					if !unique[k] {
						unique[k] = true
						qs = append(qs, k)
					}
				}
			}
			for _, k := range qs {
				a, b := archStock1146(bv, &k)
				c, d := archRouted1146(bv, rt, &k)
				if a != c || b != d || a < 0 {
					t.Fatal("exact precedence")
				}
				data, ok, e := bv.record(k)
				if e != nil || !ok || sha256.Sum256(data) != k {
					t.Fatal("existing native record proof", e)
				}
			}
			real := len(qs)
			for i := range real {
				k := sha256.Sum256(fmt.Appendf(nil, "absent-test-%d", i))
				if unique[k] {
					t.Fatal("unexpected")
				}
				qs = append(qs, k)
			}
			rng := rand.New(rand.NewPCG(1146, 1))
			rng.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
			for _, k := range qs {
				a, b := archStock1146(bv, &k)
				c, d := archRouted1146(bv, rt, &k)
				if a != c || b != d {
					t.Fatal("exact dispatch")
				}
			}
			t.Logf("archlookup1146 files=%d records=%d unique=%d route_bytes=%d build_ns=%d", len(paths), records, real, len(rt)*4, build.Nanoseconds())
			for rot := range 4 {
				for arm := range 2 {
					route := (rot+arm)%2 == 1
					runtime.GC()
					var b, a runtime.MemStats
					runtime.ReadMemStats(&b)
					at = time.Now()
					var check int
					for range 16 {
						for i := range qs {
							var x int
							if route {
								x, _ = archRouted1146(bv, rt, &qs[i])
							} else {
								x, _ = archStock1146(bv, &qs[i])
							}
							check += x
						}
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&a)
					t.Logf("archlookup1146 files=%d route=%t round=%d requests=%d ns=%d alloc=%d checksum=%d", len(paths), route, rot, len(qs)*16, elapsed.Nanoseconds(), a.TotalAlloc-b.TotalAlloc, check)
				}
			}
		})
	}
}
