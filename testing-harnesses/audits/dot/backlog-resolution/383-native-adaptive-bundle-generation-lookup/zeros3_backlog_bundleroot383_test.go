package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func br383Stock(v *bundleView, k *rootKind, id string, gen uint64) *bundleRoot {
	if !validSnapshotUUID(id) {
		return nil
	}
	if gen == 0 {
		g, e := v.generations(k, id)
		if e != nil {
			return nil
		}
		gen = g[len(g)-1]
	}
	for _, r := range v.roots[k][id] {
		if r.gen == gen {
			return r
		}
	}
	return nil
}
func TestBacklogBundleRoot383(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	vr, e := s.VolumeCreate(4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	tr, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	vw, e := s.VolumeOpenWriter(vr.Volume, vr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	tw, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f, e := tw.OpenFile("file", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	var paths []string
	var vs, ts [][32]byte
	write := func(k string, gen uint64) {
		p := filepath.Join(dir, fmt.Sprintf("%s-%d", k, gen))
		q, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		if k == "v" {
			_, e = s.VolumeBundleExport(vr.Volume, gen, 0, q)
		} else {
			_, e = s.FileTreeBundleExport(tr.Tree, gen, 0, q)
		}
		if e != nil {
			t.Fatal(e)
		}
		q.Close()
		paths = append(paths, p)
	}
	// Every root is a real separately committed/exported native generation.
	for i := 1; i <= 129; i++ {
		if i > 1 {
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(i))
			if _, e = vw.WriteAt(b[:], 0); e != nil {
				t.Fatal(e)
			}
			if _, e = f.WriteAt(b[:], 0); e != nil {
				t.Fatal(e)
			}
			vr, e = vw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			tr, e = tw.Commit()
			if e != nil {
				t.Fatal(e)
			}
		}
		if vr.Gen != uint64(i) || tr.Gen != uint64(i) {
			t.Fatal("generation", i)
		}
		vs = append(vs, vr.commit)
		ts = append(ts, tr.commit)
		write("v", vr.Gen)
		write("t", tr.Gen)
	}
	f.Close()
	tw.Close()
	vw.Close()
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal(e, check.Issues)
	}
	rng := rand.New(rand.NewPCG(383, 11))
	rng.Shuffle(len(paths), func(i, j int) { paths[i], paths[j] = paths[j], paths[i] })
	paths = append(paths, paths[7]) // duplicate identical root file
	view, e := openBundles(paths, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(view)
	for _, x := range []struct {
		k    *rootKind
		id   string
		want [][32]byte
	}{{volumeKind, vr.Volume, vs}, {fileTreeKind, tr.Tree, ts}} {
		gs, e := view.rootGenerations(x.k, x.id)
		if e != nil || len(gs) != 129 {
			t.Fatal("unique ordered native roots", e, len(gs))
		}
		if view.bundles.root(x.k, x.id, 0) != nil {
			t.Fatal("zero is not an explicit generation")
		}
		get := func(g uint64) ([32]byte, bool) {
			if x.k == volumeKind {
				r, e := view.VolumeRootAt(x.id, g)
				if e != nil {
					return [32]byte{}, false
				}
				return r.commit, true
			}
			r, e := view.FileTreeRootAt(x.id, g)
			if e != nil {
				return [32]byte{}, false
			}
			return r.commit, true
		}
		for g := uint64(1); g <= 129; g++ {
			if got, ok := get(g); !ok || got != x.want[g-1] {
				t.Fatal("explicit native root", g)
			}
		}
		if got, ok := get(0); !ok || got != x.want[128] {
			t.Fatal("head")
		}
		if _, ok := get(130); ok {
			t.Fatal("missing generation")
		}
		for _, kind := range []string{"head", "mixed"} {
			qs := make([]uint64, 20000)
			if kind == "mixed" {
				for i := range qs {
					qs[i] = uint64(rng.IntN(135))
				}
			}
			var tms [2][]time.Duration
			var al [2][]uint64
			for rot := range 3 {
				for _, now := range []int{rot % 2, 1 - rot%2} {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for _, g := range qs {
						var got [32]byte
						var ok bool
						if now == 0 {
							r := br383Stock(view.bundles, x.k, x.id, g)
							ok = r != nil
							if ok {
								got = r.commit
							}
						} else {
							got, ok = get(g)
						}
						if g > 129 {
							if ok {
								t.Fatal("miss")
							}
							continue
						}
						idx := g
						if idx == 0 {
							idx = 129
						}
						if !ok || got != x.want[idx-1] {
							t.Fatal("lookup mismatch", g)
						}
					}
					wall := time.Since(start)
					runtime.ReadMemStats(&b)
					tms[now] = append(tms[now], wall)
					al[now] = append(al[now], b.TotalAlloc-a.TotalAlloc)
				}
			}
			for i := range 2 {
				slices.Sort(tms[i])
				slices.Sort(al[i])
			}
			t.Logf("type=%s actual_roots=129 lane=%s queries=%d stock_median=%s native_median=%s stock_alloc=%d native_alloc=%d", x.k.dir, kind, len(qs), tms[0][1], tms[1][1], al[0][1], al[1][1])
		}
	}
	// Actual end-root contents through the unchanged in-place serving path.
	vread, e := view.VolumeOpenReader(vr.Volume, 0)
	if e != nil {
		t.Fatal(e)
	}
	var b [8]byte
	if _, e = vread.ReadAt(b[:], 0); e != nil || binary.LittleEndian.Uint64(b[:]) != 129 {
		t.Fatal("volume bytes", e)
	}
	vread.Close()
	tread, e := view.FileTreeOpenReader(tr.Tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	file, e := tread.Open("file")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = file.ReadAt(b[:], 0); e != nil || binary.LittleEndian.Uint64(b[:]) != 129 {
		t.Fatal("tree bytes", e)
	}
	tread.Close()
}
