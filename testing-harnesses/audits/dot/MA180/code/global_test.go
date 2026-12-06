package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func ma180GlobalIndex(s *Store, p ma180Placement, dir string) error {
	idx := append([]byte("M180IDX1"), make([]byte, 8)...)
	binary.BigEndian.PutUint32(idx[8:12], uint32(len(p.segs)))
	binary.BigEndian.PutUint32(idx[12:16], uint32(len(p.pages)))
	keys := make([][32]byte, 0, len(p.pages))
	for k := range p.pages {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
	for _, seg := range p.segs {
		src, dst := ma180Paths(p.root, seg.ID), ma180Paths(dir, seg.ID)
		fi, e := os.Stat(src.path)
		if e != nil {
			return e
		}
		if e = os.Link(src.path, dst.path); e != nil {
			return e
		}
		idx = binary.BigEndian.AppendUint32(idx, uint32(seg.ID))
		idx = binary.BigEndian.AppendUint64(idx, uint64(fi.Size()))
	}
	for _, k := range keys {
		q := p.pages[k]
		idx = append(idx, k[:]...)
		idx = binary.BigEndian.AppendUint32(idx, uint32(q.segment))
		idx = binary.BigEndian.AppendUint64(idx, q.offset)
		idx = binary.BigEndian.AppendUint32(idx, q.n)
	}
	h := sha256.Sum256(idx)
	idx = append(idx, h[:]...)
	if e := syncDir(dir); e != nil {
		return e
	}
	if e := writeFileDurable(filepath.Join(s.root, "tmp"), filepath.Join(dir, "catalog.idx"), idx); e != nil {
		return e
	}
	if e := syncDir(dir); e != nil {
		return e
	}
	return syncDir(filepath.Dir(dir))
}
func ma180GlobalOpen(dir string) (ma180Placement, error) {
	p := ma180Placement{root: dir}
	idx, e := readBoundedFile(filepath.Join(dir, "catalog.idx"), 32<<20)
	if e != nil {
		return p, e
	}
	if len(idx) < 48 || len(idx) > 32<<20 || string(idx[:8]) != "M180IDX1" {
		return p, errors.New("invalid global index frame")
	}
	h := sha256.Sum256(idx[:len(idx)-32])
	if !bytes.Equal(h[:], idx[len(idx)-32:]) {
		return p, errors.New("global index digest differs")
	}
	sn, rn := uint64(binary.BigEndian.Uint32(idx[8:12])), uint64(binary.BigEndian.Uint32(idx[12:16]))
	if 48+sn*12+rn*48 != uint64(len(idx)) {
		return p, errors.New("global index geometry differs")
	}
	ends := make(map[int]uint64, sn)
	rows := make(map[int][]lr117Pos, sn)
	p.pages = make(map[[32]byte]ma180PageSpot, rn)
	previous := -1
	at := 16
	for range sn {
		id, n := int(binary.BigEndian.Uint32(idx[at:])), binary.BigEndian.Uint64(idx[at+4:])
		if id < 0 || id <= previous || n == 0 || n > 256<<10 {
			return p, errors.New("invalid segment geometry")
		}
		fi, e := os.Stat(ma180Paths(dir, id).path)
		if e != nil {
			return p, e
		}
		if uint64(fi.Size()) != n {
			return p, errors.New("segment size differs")
		}
		p.segs = append(p.segs, ma180Segment{ID: id})
		previous = id
		ends[id] = n
		at += 12
	}
	var prior [32]byte
	for i := range rn {
		k := [32]byte(idx[at : at+32])
		id := int(binary.BigEndian.Uint32(idx[at+32:]))
		q := lr117Pos{offset: binary.BigEndian.Uint64(idx[at+36:]), n: binary.BigEndian.Uint32(idx[at+44:])}
		end, ok := ends[id]
		if !ok || (i != 0 && bytes.Compare(k[:], prior[:]) <= 0) || q.n == 0 || q.n > metaPageLimit || q.offset > end || uint64(q.n) > end-q.offset {
			return p, errors.New("invalid global page row")
		}
		p.pages[k] = ma180PageSpot{id, q}
		rows[id] = append(rows[id], q)
		prior = k
		at += 48
	}
	for id, end := range ends {
		q := rows[id]
		sort.Slice(q, func(i, j int) bool { return q[i].offset < q[j].offset })
		var off uint64
		for _, span := range q {
			if span.offset != off {
				return p, errors.New("overlapping or disjoint page spans")
			}
			off += uint64(span.n)
		}
		if off != end {
			return p, errors.New("index does not cover its segment")
		}
	}
	return p, nil
}
func ma180GlobalCopy(t *testing.T, s *Store, src string) string {
	t.Helper()
	p, e := ma180Open(src)
	if e != nil {
		t.Fatal(e)
	}
	dir, e := os.MkdirTemp(s.root, "global-capsule-")
	if e != nil {
		t.Fatal(e)
	}
	if e = ma180GlobalIndex(s, p, dir); e != nil {
		t.Fatal(e)
	}
	return dir
}
