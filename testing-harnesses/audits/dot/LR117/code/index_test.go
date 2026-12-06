package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func lr117IndexLoad(p lr117Pack) (map[[32]byte]lr117Pos, error) {
	raw, e := readBoundedFile(p.idx, 32<<20)
	if e != nil {
		return nil, e
	}
	if len(raw) < 48 || len(raw) > 32<<20 || string(raw[:8]) != "L117IDX1" {
		return nil, errors.New("bad pack index header")
	}
	n := binary.BigEndian.Uint64(raw[8:16])
	sz := len(raw) - 48
	if sz%44 != 0 || uint64(sz/44) != n {
		return nil, errors.New("bad pack index length")
	}
	want := sha256.Sum256(raw[:len(raw)-32])
	if !bytes.Equal(want[:], raw[len(raw)-32:]) {
		return nil, errors.New("bad pack index digest")
	}
	fi, e := os.Stat(p.path)
	if e != nil {
		return nil, e
	}
	var prior [32]byte
	out := make(map[[32]byte]lr117Pos, int(n))
	ordered := make([]lr117Pos, 0, n)
	for i := range int(n) {
		at := 16 + i*44
		k := [32]byte(raw[at : at+32])
		q := lr117Pos{binary.BigEndian.Uint64(raw[at+32:]), binary.BigEndian.Uint32(raw[at+40:])}
		if (i != 0 && bytes.Compare(prior[:], k[:]) >= 0) || q.n == 0 || q.n > metaPageLimit || q.offset > uint64(fi.Size()) || uint64(q.n) > uint64(fi.Size())-q.offset {
			return nil, errors.New("bad pack index entry")
		}
		prior = k
		out[k] = q
		ordered = append(ordered, q)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].offset < ordered[j].offset })
	var off uint64
	for _, q := range ordered {
		if q.offset != off {
			return nil, errors.New("pack index gap or overlap")
		}
		off += uint64(q.n)
	}
	if off != uint64(fi.Size()) {
		return nil, errors.New("pack index does not cover data")
	}
	return out, nil
}
func TestLR117ActualPackedProofFailure(t *testing.T) {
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
	p := lr117MakePack(t, s, keys)
	positions, e := lr117IndexLoad(p)
	if e != nil {
		t.Fatal(e)
	}
	var c snapshotPageCache177
	probe := func() error {
		f, e := os.Open(p.path)
		if e != nil {
			return e
		}
		defer f.Close()
		_, e = lr117Summary(s, raw, &c, func(key [32]byte, _ bool) ([]byte, error) {
			q, ok := positions[key]
			if !ok {
				return nil, os.ErrNotExist
			}
			b := make([]byte, q.n)
			_, e := f.ReadAt(b, int64(q.offset))
			return b, e
		})
		return e
	}
	if e = probe(); e != nil {
		t.Fatal(e)
	}
	f, e := os.OpenFile(p.path, os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	q := positions[keys[len(keys)-1]]
	one := make([]byte, 1)
	if _, e = f.ReadAt(one, int64(q.offset)); e != nil {
		t.Fatal(e)
	}
	one[0] ^= 1
	if _, e = f.WriteAt(one, int64(q.offset)); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	if e = probe(); !errors.Is(e, errSnapshotCorrupt) {
		t.Fatal("changed packed page hid behind previous proof", e)
	}
	if e = os.Rename(p.path, filepath.Join(p.dir, "moved-fixture")); e != nil {
		t.Fatal(e)
	}
	if e = probe(); !os.IsNotExist(e) {
		t.Fatal("missing pack hid behind parsed pages", e)
	}
	if e = os.Rename(filepath.Join(p.dir, "moved-fixture"), p.path); e != nil {
		t.Fatal(e)
	}
	idx, e := os.ReadFile(p.idx)
	if e != nil {
		t.Fatal(e)
	}
	idx[len(idx)-1] ^= 1
	if e = os.WriteFile(p.idx, idx, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = lr117IndexLoad(p); e == nil {
		t.Fatal(fmt.Errorf("modified pack index accepted"))
	}
}
