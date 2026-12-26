package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestBacklogNativeExactVolumePage211_1816(t *testing.T) {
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
	p, next, e := s.VolumeChangesFrom(r.Volume, a.Gen, r.Volume, b.Gen, 0, 1, true)
	ok(e)
	t.Logf("mapping first=%v exact first page limit=1 actual=%d next=%d full=%d", mapping, len(p), next, len(all))
	if len(p) <= 1 {
		t.Fatal("did not exercise suspected oversize range page", p, next)
	}
	// Even when the limit is exceeded, stock full pagination must still give
	// the complete exact sequence without omission; independent byte oracle above.
	var got []VolumeRange
	var off int64
	for {
		l, n, e := s.VolumeChangesFrom(r.Volume, a.Gen, r.Volume, b.Gen, off, 1, true)
		ok(e)
		got = append(got, l...)
		if n == 0 {
			break
		}
		if n <= off {
			t.Fatal("nonprogress", off, n)
		}
		off = n
	}
	if !slices.Equal(want, got) {
		t.Fatal("stock exact pages omitted or duplicated range", len(got), len(want))
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
