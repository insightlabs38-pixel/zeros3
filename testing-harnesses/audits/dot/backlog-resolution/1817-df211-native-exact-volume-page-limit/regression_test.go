package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestBacklogNativeExactVolumePage211_1817(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	r, e := s.VolumeCreate(2<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(r.Volume, r.Gen)
	ok(e)
	w.keep = true
	aBody := append([]byte(nil), src[:2<<20]...)
	_, e = w.WriteAt(aBody, 0)
	ok(e)
	a, e := w.Commit()
	ok(e)
	ok(w.Close())
	w, e = s.VolumeOpenWriter(r.Volume, a.Gen)
	ok(e)
	w.keep = true
	bBody := bytes.Clone(aBody)
	var want []VolumeRange
	for off := 0; off < len(bBody); off += 8192 {
		bBody[off+19] ^= 1
		want = append(want, VolumeRange{int64(off), 4096})
	}
	_, e = w.WriteAt(bBody, 0)
	ok(e)
	b, e := w.Commit()
	ok(e)
	ok(w.Close())
	all, _, e := s.VolumeChangesFrom(r.Volume, a.Gen, r.Volume, b.Gen, 0, 0, true)
	ok(e)
	if !slices.Equal(all, want) {
		t.Fatal("exact native full oracle mismatch", len(all), len(want))
	}
	mapping, _, e := s.VolumeChangesFrom(r.Volume, a.Gen, r.Volume, b.Gen, 0, 1, false)
	ok(e)
	if len(mapping) != 1 {
		t.Fatal("expected one map page range", mapping)
	}
	fork, e := s.VolumeFork(r.Volume, b.Gen)
	ok(e)
	for _, to := range []struct {
		vol string
		gen uint64
	}{{r.Volume, b.Gen}, {fork.Volume, fork.Gen}} {
		for _, limit := range []int{1, 3, 17} {
			var got []VolumeRange
			var off int64
			pages := 0
			for {
				l, next, e := s.VolumeChangesFrom(r.Volume, a.Gen, to.vol, to.gen, off, limit, true)
				ok(e)
				if len(l) > limit {
					t.Fatal("exact page cap", limit, len(l))
				}
				got = append(got, l...)
				pages++
				if len(l) > 0 && next > 0 && next < l[len(l)-1].Off+l[len(l)-1].Len {
					t.Fatal("resume overlaps")
				}
				if next == 0 {
					break
				}
				if next <= off {
					t.Fatal("nonprogress", off, next)
				}
				off = next
			}
			if !slices.Equal(want, got) {
				t.Fatal("exact page union mismatch", limit, len(got), len(want))
			}
			t.Logf("vol=%s exact cap=%d pages=%d rows=%d", to.vol, limit, pages, len(got))
		}
	}
	// Existing read-budget-induced splits of one contiguous range are allowed,
	// but the exact union, cursor and strict page cap must remain correct.
	w, e = s.VolumeOpenWriter(r.Volume, b.Gen)
	ok(e)
	w.keep = true
	cBody := bytes.Clone(bBody)
	for i := range cBody {
		cBody[i] ^= 1
	}
	_, e = w.WriteAt(cBody, 0)
	ok(e)
	c, e := w.Commit()
	ok(e)
	ok(w.Close())
	saved := volExactBytes
	volExactBytes = 64 << 10
	defer func() { volExactBytes = saved }()
	var merged []VolumeRange
	for off := int64(0); ; {
		l, next, e := s.VolumeChangesFrom(r.Volume, b.Gen, r.Volume, c.Gen, off, 1, true)
		ok(e)
		if len(l) > 1 {
			t.Fatal("contiguous exact page cap")
		}
		for _, x := range l {
			merged = imgAddRange(merged, x.Off, x.Len)
		}
		if next == 0 {
			break
		}
		if next <= off {
			t.Fatal("nonprogress")
		}
		off = next
	}
	if !slices.Equal(merged, []VolumeRange{{0, int64(len(cBody))}}) {
		t.Fatal("contiguous exact union", merged)
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
