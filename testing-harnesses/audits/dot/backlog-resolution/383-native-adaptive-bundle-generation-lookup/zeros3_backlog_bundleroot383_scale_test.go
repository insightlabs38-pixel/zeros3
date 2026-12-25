package main

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func br383Linear(rows []*bundleRoot, g uint64) *bundleRoot {
	for _, r := range rows {
		if r.gen == g {
			return r
		}
	}
	return nil
}
func br383Manual(rows []*bundleRoot, g uint64) *bundleRoot {
	lo, hi := 0, len(rows)
	for lo < hi {
		m := lo + (hi-lo)/2
		if rows[m].gen < g {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo < len(rows) && rows[lo].gen == g {
		return rows[lo]
	}
	return nil
}
func TestBacklogBundleRoot383Scale(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.VolumeCreate(4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	var paths []string
	for i := 1; i <= 513; i++ {
		if i > 1 {
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(i))
			if _, e = w.WriteAt(b[:], 0); e != nil {
				t.Fatal(e)
			}
			r, e = w.Commit()
			if e != nil {
				t.Fatal(e)
			}
		}
		path := filepath.Join(dir, fmt.Sprintf("v-%04d", i))
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.VolumeBundleExport(r.Volume, r.Gen, 0, f); e != nil {
			t.Fatal(e)
		}
		f.Close()
		paths = append(paths, path)
	}
	w.Close()
	rng := rand.New(rand.NewPCG(383, 55))
	rng.Shuffle(len(paths), func(i, j int) { paths[i], paths[j] = paths[j], paths[i] })
	v, e := openBundles(paths, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(v)
	all := v.bundles.roots[volumeKind][r.Volume]
	if len(all) != 513 {
		t.Fatal("native roots", len(all))
	}
	for _, n := range []int{8, 32, 129, 257, 513} {
		rows := all[:n]
		shadow := newBundleView()
		shadow.roots[volumeKind][r.Volume] = rows
		qs := make([]uint64, 100000)
		for i := range qs {
			qs[i] = uint64(rng.IntN(n + 8))
		}
		var times [3][]time.Duration
		for rot := range 3 {
			for j := range 3 {
				mode := (j + rot) % 3
				at := time.Now()
				for _, g := range qs {
					var got *bundleRoot
					switch mode {
					case 0:
						got = br383Linear(rows, g)
					case 1:
						got = shadow.root(volumeKind, r.Volume, g)
					case 2:
						got = br383Manual(rows, g)
					}
					if g == 0 || g > uint64(n) {
						if got != nil {
							t.Fatal("missing")
						}
					} else if got != rows[g-1] {
						t.Fatal("exact root pointer")
					}
				}
				times[mode] = append(times[mode], time.Since(at))
			}
		}
		for i := range 3 {
			slices.Sort(times[i])
		}
		t.Logf("actual_native_bundle_roots=%d queries=%d linear_median=%s native_adaptive_median=%s manual_binary_median=%s", n, len(qs), times[0][1], times[1][1], times[2][1])
	}
}
