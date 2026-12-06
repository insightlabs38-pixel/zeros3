package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMA180GlobalCapsuleRechecksIndexAndData(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	d := ma178Descriptor(512)
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
	if e != nil {
		t.Fatal(e)
	}
	var keys [][32]byte
	if _, _, e = s.decodeStoredSnapshot(raw, func(k [32]byte) { keys = append(keys, k) }); e != nil || len(keys) < 2 {
		t.Fatal(e)
	}
	per, e := os.MkdirTemp(s.root, "component-capsule-")
	if e != nil {
		t.Fatal(e)
	}
	seg, e := ma180WriteSegment(s, per, 0, 64<<10, keys)
	if e != nil {
		t.Fatal(e)
	}
	if e = ma180SaveManifest(s, per, []ma180Segment{seg}); e != nil {
		t.Fatal(e)
	}
	dir := ma180GlobalCopy(t, s, per)
	var cache snapshotPageCache177
	probe := func() error {
		p, e := ma180GlobalOpen(dir)
		if e != nil {
			return e
		}
		r := ma180Reader{p: p}
		defer r.close()
		_, e = lr117Summary(s, raw, &cache, r.fetch)
		return e
	}
	if e = probe(); e != nil {
		t.Fatal(e)
	}
	p, e := ma180GlobalOpen(dir)
	if e != nil {
		t.Fatal(e)
	}
	late := p.pages[keys[len(keys)-1]]
	target := ma180Paths(dir, late.segment).path
	if e = os.Rename(target, target+".hidden"); e != nil {
		t.Fatal(e)
	}
	if e = probe(); !os.IsNotExist(e) {
		t.Fatal("accepted missing segment", e)
	}
	if e = os.Rename(target+".hidden", target); e != nil {
		t.Fatal(e)
	}
	fp, e := os.OpenFile(target, os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 1)
	if _, e = fp.ReadAt(b, int64(late.offset)); e != nil {
		t.Fatal(e)
	}
	orig := b[0]
	b[0] ^= 1
	if _, e = fp.WriteAt(b, int64(late.offset)); e != nil {
		t.Fatal(e)
	}
	if e = probe(); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("cached proof hid changed extent data", e)
	}
	b[0] = orig
	if _, e = fp.WriteAt(b, int64(late.offset)); e != nil {
		t.Fatal(e)
	}
	if e = fp.Close(); e != nil {
		t.Fatal(e)
	}
	if e = probe(); e != nil {
		t.Fatal(e)
	}
	ixPath := filepath.Join(dir, "catalog.idx")
	ix, e := os.ReadFile(ixPath)
	if e != nil {
		t.Fatal(e)
	}
	// Corrupt a scratch index's geometry while keeping its file envelope checksum valid.
	row := 16 + 12*int(binary.BigEndian.Uint32(ix[8:12]))
	binary.BigEndian.PutUint64(ix[row+36:row+44], 1<<62)
	sum := sha256.Sum256(ix[:len(ix)-32])
	copy(ix[len(ix)-32:], sum[:])
	if e = os.WriteFile(ixPath, ix, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = ma180GlobalOpen(dir); e == nil {
		t.Fatal("accepted invalid index geometry")
	}
}
