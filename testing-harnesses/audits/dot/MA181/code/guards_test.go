package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMA181InflatorFailsClosedOnWrongLengthsAndTrailing(t *testing.T) {
	raw := bytes.Repeat([]byte("a bound on the exact canonical native page \x00"), 100)
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, flate.DefaultCompression)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write(raw); e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	payload := b.Bytes()
	for _, mode := range []int{0, 1, 2, 3} {
		r := &ma181Reader{mode: mode}
		if e = r.decode(payload, make([]byte, len(raw))); e != nil {
			t.Fatal(mode, e)
		}
		for _, buf := range [][]byte{payload[:len(payload)-3], append(bytes.Clone(payload), 0)} {
			if e = r.decode(buf, make([]byte, len(raw))); e == nil {
				t.Fatal("accepted invalid wire", mode)
			}
		}
		if e = r.decode(payload, make([]byte, len(raw)-1)); e == nil {
			t.Fatal("accepted extra decoded byte", mode)
		}
		if e = r.decode(payload, make([]byte, len(raw)+1)); e == nil {
			t.Fatal("accepted truncated decoded data", mode)
		}
		got := make([]byte, len(raw))
		if e = r.decode(payload, got); e != nil || !bytes.Equal(got, raw) {
			t.Fatal("reset after rejected wire failed", mode, e)
		}
		r.close()
	}
}
func TestMA181MemoStillRereadsAndChecksExtent(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	tr := ma180Collect(t, s, "small")
	home, e := os.MkdirTemp(s.root, "tested-capsule-")
	if e != nil {
		t.Fatal(e)
	}
	var segs []ma180Segment
	for i, g := range ma180Groups(tr, 64<<10, true) {
		r, e := ma180WriteSegment(s, home, i, 64<<10, g)
		if e != nil {
			t.Fatal(e)
		}
		segs = append(segs, r)
	}
	if e = ma180SaveManifest(s, home, segs); e != nil {
		t.Fatal(e)
	}
	base, e := ma180Open(home)
	if e != nil {
		t.Fatal(e)
	}
	dst, e := os.MkdirTemp(s.root, "coded-")
	if e != nil {
		t.Fatal(e)
	}
	ma181Write(t, s, base, dst)
	p, e := ma181Open(dst)
	if e != nil {
		t.Fatal(e)
	}
	raw := tr.raws[0]
	var key [32]byte
	var q ma181Spot
	for _, k := range tr.visits[0] {
		if q2 := p.pages[k]; q2.wire < q2.raw {
			key, q = k, q2
			break
		}
	}
	if q.wire == 0 {
		t.Fatal("no compressed page in test root")
	}
	r := ma181ReaderNew(p, 2)
	defer r.close()
	var c snapshotPageCache177
	probe := func() error { _, e := lr117Summary(s, raw, &c, r.read); return e }
	if e = probe(); e != nil {
		t.Fatal(e)
	}
	if _, ok := r.cache[key]; !ok {
		t.Fatal("expected reusable authenticated data")
	}
	if e = probe(); e != nil || r.hits == 0 {
		t.Fatal("expected reuse after physical reread", e, r.hits)
	}
	strict := ma181ReaderNew(p, 3)
	defer strict.close()
	var secondCache snapshotPageCache177
	for i := range 3 {
		if _, e = lr117Summary(s, raw, &secondCache, strict.read); e != nil {
			t.Fatal(e)
		}
		if i < 2 && strict.hits != 0 {
			t.Fatal("two-hit policy reused too early")
		}
	}
	if strict.hits == 0 {
		t.Fatal("two-hit policy did not reuse")
	}
	f, e := os.OpenFile(ma180Paths(dst, q.segment).path, os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt(make([]byte, q.wire), int64(q.offset)); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	if e = probe(); e == nil || !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("current damaged bytes hidden by memo", e)
	}
	if _, e = lr117Summary(s, raw, &secondCache, strict.read); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("two-hit cache hid damaged wire", e)
	}
	path := filepath.Join(dst, "catalog.idx")
	idx, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	first := 16 + 12*int(binary.BigEndian.Uint32(idx[8:12]))
	binary.BigEndian.PutUint32(idx[first+48:first+52], metaPageLimit+1)
	h := sha256.Sum256(idx[:len(idx)-32])
	copy(idx[len(idx)-32:], h[:])
	if e = os.WriteFile(path, idx, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = ma181Open(dst); e == nil {
		t.Fatal("declared page output limit not enforced")
	}
}
