package main

import (
	"bytes"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeCaptureBoundedVolumeDiff1749(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	h, e := s.VolumeCreate(64<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	series := newUUIDv7()
	capture := func(first bool) *CaptureResult {
		req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}
		if first {
			req.New = true
			req.Name = "volume-diff"
			req.Members = []CaptureMember{{Name: "disk", Kind: "volume", ID: h.Volume}}
		}
		r, e := s.CaptureTake(req, func() {})
		ok(e)
		return r
	}
	one := capture(true)
	g0 := h.Gen
	w, e := s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	for i := range 4096 {
		off := (i % 2048) * 4096
		_, e = w.WriteAt(src[off:off+4096], int64(i)*16384)
		ok(e)
	}
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	g1 := h.Gen
	two := capture(false)
	w, e = s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	// Adjacent edits on either side of the original end exercise coalescing
	// with the unconditional grow tail; a sparse discard in the middle.
	_, e = w.WriteAt(bytes.Repeat([]byte{77}, 4096*2), (64<<20)-8192)
	ok(e)
	ok(w.Resize(72 << 20))
	_, e = w.WriteAt(src[:4096], (64<<20)+4096)
	ok(e)
	ok(w.Discard(16<<20, 8192))
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	g2 := h.Gen
	three := capture(false)
	w, e = s.VolumeOpenWriter(h.Volume, h.Gen)
	ok(e)
	ok(w.Resize((24 << 20) + 4096))
	h, e = w.Commit()
	ok(e)
	ok(w.Close())
	g3 := h.Gen
	four := capture(false)
	for _, pair := range []struct {
		label  string
		a, b   uint64
		ca, cb *CaptureResult
	}{
		{"fragmented", g0, g1, one, two}, {"grow", g1, g2, two, three}, {"shrink", g2, g3, three, four}, {"reverse", g3, g1, four, two}, {"same", g3, g3, four, four},
	} {
		all, next, e := s.VolumeChanges(h.Volume, pair.a, pair.b, 0, 0)
		ok(e)
		if next != 0 {
			t.Fatal(next)
		}
		var total int64
		for _, r := range all {
			total += r.Len
		}
		for _, limit := range []int{0, 1, 7, 100, 8192} {
			summary := volumeChangeSummary{limit: limit, ranges: []VolumeRange{}}
			_, _, e = s.volumeChanges(h.Volume, pair.a, pair.b, 0, 0, &summary)
			ok(e)
			if summary.count != int64(len(all)) || summary.bytes != total || !slices.Equal(summary.ranges, all[:min(limit, len(all))]) {
				t.Fatal(pair.label, limit, summary.count, len(all), summary.bytes, total)
			}
			d, e := s.CaptureDiff(series, pair.ca.Generation, fmt.Sprint(pair.cb.Generation), limit)
			ok(e)
			if len(d.Members) != 1 {
				t.Fatal(d)
			}
			m := d.Members[0]
			if m.Changed != int64(len(all)) || m.Differ != total || m.More != (len(all) > limit) || !slices.Equal(m.Ranges, all[:min(limit, len(all))]) {
				t.Fatal("capture", pair.label, limit, m)
			}
		}
		// The unchanged public pagination remains exactly concatenable.
		var paged []VolumeRange
		off := int64(0)
		for {
			page, next, e := s.VolumeChanges(h.Volume, pair.a, pair.b, off, 1024)
			ok(e)
			paged = append(paged, page...)
			if next == 0 {
				break
			}
			if next <= off {
				t.Fatal("no advance", next, off)
			}
			off = next
		}
		if !slices.Equal(paged, all) {
			t.Fatal("paging", pair.label, len(paged), len(all))
		}
		t.Logf("diff1749 %s ranges=%d bytes=%d", pair.label, len(all), total)
	}
	// Paired native traversal-only, excludes capture's additional need inventory.
	for i := range 3 {
		for _, bounded := range []bool{i%2 == 0, i%2 != 0} {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			var n int64
			if bounded {
				q := volumeChangeSummary{limit: 7}
				_, _, e = s.volumeChanges(h.Volume, g0, g1, 0, 0, &q)
				ok(e)
				n = q.count
			} else {
				l, _, e := s.VolumeChanges(h.Volume, g0, g1, 0, 0)
				ok(e)
				n = int64(len(l))
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&b)
			if n != 4096 {
				t.Fatal(n)
			}
			t.Logf("diff1749 paired trial=%d bounded=%t ns=%d alloc=%d count=%d", i, bounded, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, n)
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogNativeCaptureVolumeNoteDiff1788(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(2<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	_, e = w.WriteAt([]byte("fixed native content"), 0)
	ok(e)
	a, e := w.CommitNote([]byte(`{"state":"first"}`))
	ok(e)
	ok(w.Close())
	series := newUUIDv7()
	one, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "notes", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "disk", Kind: "volume", ID: v.Volume}}}, func() {})
	ok(e)
	w, e = s.VolumeOpenWriter(v.Volume, a.Gen)
	ok(e)
	b, e := w.CommitNote([]byte(`{"state":"second"}`))
	ok(e)
	ok(w.Close())
	two, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
	ok(e)
	aa, _, e := s.VolumeDigest(v.Volume, a.Gen)
	ok(e)
	bb, _, e := s.VolumeDigest(v.Volume, b.Gen)
	ok(e)
	if aa != bb || a.commit == b.commit || bytes.Equal(a.Note, b.Note) {
		t.Fatal("not note-only")
	}
	for _, lim := range []int{0, 8} {
		for _, pair := range [][2]uint64{{one.Generation, two.Generation}, {two.Generation, one.Generation}} {
			d, e := s.CaptureDiff(series, pair[0], fmt.Sprint(pair[1]), lim)
			ok(e)
			if len(d.Members) != 1 {
				t.Fatal(d)
			}
			m := d.Members[0]
			if m.Differ != 0 || m.Changed != 0 || m.Resized || len(m.Ranges) != 0 {
				t.Fatal(m)
			}
			t.Logf("noteDiff1788 from=%d to=%d limit=%d equal=%t status=%s needs=%d bytes=%d", pair[0], pair[1], lim, d.Equal, m.Status, d.Needs, d.NeedsBytes)
			if d.Equal || m.Status != "changed" || !m.NoteChanged {
				t.Fatal("note-only change suppressed", d)
			}
		}
	}
	dry, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, DryRun: true}}, 0)
	ok(e)
	if dry.Changes == nil || dry.Changes.Equal || !dry.Changes.Members[0].NoteChanged {
		t.Fatal(dry)
	}
	t.Logf("noteDiff1788 revert dry equality=%t roots=%d", dry.Changes.Equal, dry.Roots)
	r, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: one.Generation, Expect: two.Generation}}, 0)
	ok(e)
	if r.Capture == nil || r.Roots != 1 {
		t.Fatal(r)
	}
	head, e := s.VolumeRootAt(v.Volume, 0)
	ok(e)
	if !bytes.Equal(head.Note, a.Note) {
		t.Fatal("actual revert note", string(head.Note), string(a.Note))
	}
	vv, e := s.Verify(true)
	ok(e)
	if !vv.OK() {
		t.Fatal(vv.Issues)
	}
	t.Log("native note-only diff reports changed and actual revert restores note; no data bytes changed")
}
