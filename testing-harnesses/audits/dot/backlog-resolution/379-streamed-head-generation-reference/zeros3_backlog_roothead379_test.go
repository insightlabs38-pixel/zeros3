package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func rh379Measure(fn func() error) (time.Duration, uint64, error) {
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	at := time.Now()
	e := fn()
	wall := time.Since(at)
	runtime.ReadMemStats(&b)
	return wall, b.TotalAlloc - a.TotalAlloc, e
}
func rh379Control(t *testing.T, s *Store, k *rootKind, id string, head uint64, want [32]byte) {
	t.Helper()
	stock := func() ([32]byte, error) {
		gs, e := s.rootGenerations(k, id)
		if e != nil {
			return [32]byte{}, e
		}
		if len(gs) == 0 {
			return [32]byte{}, k.none
		}
		if k == volumeKind {
			r, e := s.VolumeRootAt(id, gs[len(gs)-1])
			if e != nil {
				return [32]byte{}, e
			}
			return r.commit, nil
		}
		r, e := s.FileTreeRootAt(id, gs[len(gs)-1])
		if e != nil {
			return [32]byte{}, e
		}
		return r.commit, nil
	}
	next := func() ([32]byte, error) {
		if k == volumeKind {
			r, e := s.VolumeRootAt(id, 0)
			if e != nil {
				return [32]byte{}, e
			}
			return r.commit, nil
		}
		r, e := s.FileTreeRootAt(id, 0)
		if e != nil {
			return [32]byte{}, e
		}
		return r.commit, nil
	}
	var times [2][]time.Duration
	var alloc [2][]uint64
	for i := range 3 {
		for _, mode := range []int{i % 2, 1 - i%2} {
			fn := stock
			if mode == 1 {
				fn = next
			}
			wall, m, e := rh379Measure(func() error {
				for range 64 {
					v, e := fn()
					if e != nil {
						return e
					}
					if v != want {
						return fmt.Errorf("head commitment changed")
					}
				}
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			times[mode] = append(times[mode], wall)
			alloc[mode] = append(alloc[mode], m)
		}
	}
	for i := range 2 {
		slices.Sort(times[i])
		slices.Sort(alloc[i])
	}
	t.Logf("kind=%s generations=%d queries=64 stock_median=%s stream_median=%s stock_alloc=%d stream_alloc=%d", k.dir, head, times[0][1], times[1][1], alloc[0][1], alloc[1][1])
}
func TestBacklogRootHead379(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.VolumeCreate(4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	tr, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	vw, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	tw, e := s.FileTreeOpen(tr.Tree, tr.Gen)
	if e != nil {
		t.Fatal(e)
	}
	ff, e := tw.OpenFile("data", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	rh379Control(t, s, volumeKind, v.Volume, v.Gen, v.commit)
	rh379Control(t, s, fileTreeKind, tr.Tree, tr.Gen, tr.commit)
	var payload [8]byte
	for i := 2; i <= 4096; i++ {
		binary.LittleEndian.PutUint64(payload[:], uint64(i))
		if _, e = vw.WriteAt(payload[:], 0); e != nil {
			t.Fatal(e)
		}
		if _, e = ff.WriteAt(payload[:], 0); e != nil {
			t.Fatal(e)
		}
		v, e = vw.Commit()
		if e != nil {
			t.Fatal(e)
		}
		tr, e = tw.Commit()
		if e != nil {
			t.Fatal(e)
		}
		if v.Gen != uint64(i) || tr.Gen != uint64(i) {
			t.Fatal("expected actual generation count", i, v.Gen, tr.Gen)
		}
		if i == 32 || i == 512 || i == 4096 {
			rh379Control(t, s, volumeKind, v.Volume, v.Gen, v.commit)
			rh379Control(t, s, fileTreeKind, tr.Tree, tr.Gen, tr.commit)
		}
	}
	ff.Close()
	tw.Close()
	vw.Close()
	// Native exact directory validation: malformed names reported in old
	// sorted order, a valid-looking directory is not a generation file.
	for _, x := range []struct {
		k  *rootKind
		id string
	}{{volumeKind, v.Volume}, {fileTreeKind, tr.Tree}} {
		dir := s.rootDir(x.k, x.id)
		for _, bad := range []string{"zz-bad", "aa-bad"} {
			if e = os.WriteFile(filepath.Join(dir, bad), nil, 0600); e != nil {
				t.Fatal(e)
			}
		}
		_, old := s.rootGenerations(x.k, x.id)
		_, now := s.rootHeadGeneration(x.k, x.id)
		if old == nil || now == nil || old.Error() != now.Error() {
			t.Fatal("sorted first error", old, now)
		}
		for _, bad := range []string{"zz-bad", "aa-bad"} {
			os.Remove(filepath.Join(dir, bad))
		}
		bad := filepath.Join(dir, fmt.Sprintf("%016x", 4097)+x.k.ext)
		if e = os.Mkdir(bad, 0700); e != nil {
			t.Fatal(e)
		}
		_, old = s.rootGenerations(x.k, x.id)
		_, now = s.rootHeadGeneration(x.k, x.id)
		if old == nil || now == nil || old.Error() != now.Error() {
			t.Fatal("directory refusal", old, now)
		}
		os.Remove(bad)
		if x.k == volumeKind {
			log := filepath.Join(dir, "spare"+volLogExt)
			if e = os.WriteFile(log, nil, 0600); e != nil {
				t.Fatal(e)
			}
			head, e := s.rootHeadGeneration(x.k, x.id)
			if e != nil || head != 4096 {
				t.Fatal("flush-log exception", e, head)
			}
			os.Remove(log)
		}
	}
	var paths []string
	for _, gen := range []uint64{4096, 32, 512} {
		for _, k := range []string{"volume", "tree"} {
			p := filepath.Join(t.TempDir(), k+".bundle")
			f, e := os.Create(p)
			if e != nil {
				t.Fatal(e)
			}
			if k == "volume" {
				_, e = s.VolumeBundleExport(v.Volume, gen, 0, f)
			} else {
				_, e = s.FileTreeBundleExport(tr.Tree, gen, 0, f)
			}
			if e != nil {
				t.Fatal(e)
			}
			f.Close()
			paths = append(paths, p)
		}
	}
	view, e := openBundles(paths, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(view)
	rh379Control(t, view, volumeKind, v.Volume, 3, v.commit)
	rh379Control(t, view, fileTreeKind, tr.Tree, 3, tr.commit)
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal(e, check.Issues)
	}
}
