package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

type verifiedVolumeDiff1790 struct {
	Data, Allocation     []VolumeRange
	ByteCount, ReadBytes int64
}

func classifyVolume1790(r *VolumeReader, off int64) (uint8, error) {
	if off >= r.root.Size {
		return 255, nil
	}
	x, e := r.view.lookup(uint64(off) >> r.root.geo.blockLog)
	return x.kind, e
}
func verifiedVolume1790(s *Store, id string, a, b uint64, all bool) (v verifiedVolumeDiff1790, e error) {
	x, e := s.VolumeOpenReader(id, a)
	if e != nil {
		return v, e
	}
	defer x.Close()
	y, e := s.VolumeOpenReader(id, b)
	if e != nil {
		return v, e
	}
	defer y.Close()
	block := x.root.geo.block()
	end := max(x.root.Size, y.root.Size)
	common := min(x.root.Size, y.root.Size)
	var cand []VolumeRange
	if all {
		cand = []VolumeRange{{0, end}}
	} else {
		var off int64
		for {
			l, next, e := s.VolumeChanges(id, a, b, off, 16)
			if e != nil {
				return v, e
			}
			cand = append(cand, l...)
			if next == 0 {
				break
			}
			if next <= off {
				return v, fmt.Errorf("non-progress")
			}
			off = next
		}
	}
	aBuf, bBuf := make([]byte, block), make([]byte, block)
	read := func(r *VolumeReader, buf []byte, off int64) error {
		clear(buf)
		if off >= r.root.Size {
			return nil
		}
		n := min(int64(len(buf)), r.root.Size-off)
		got, e := r.ReadAt(buf[:n], off)
		if e != nil && e != io.EOF {
			return e
		}
		if got != int(n) {
			return io.ErrUnexpectedEOF
		}
		v.ReadBytes += n
		return nil
	}
	// Candidate ranges are block aligned except the unconditional final size
	// interval. Coalesce clipped block coverage without rereading a boundary.
	var last int64 = -1
	for _, r := range cand {
		for off := r.Off / block * block; off < r.Off+r.Len; off += block {
			if off <= last {
				continue
			}
			last = off
			n := min(block, end-off)
			if n <= 0 {
				continue
			}
			ka, e := classifyVolume1790(x, off)
			if e != nil {
				return v, e
			}
			kb, e := classifyVolume1790(y, off)
			if e != nil {
				return v, e
			}
			if ka != kb {
				v.Allocation = imgAddRange(v.Allocation, off, n)
			}
			if off >= common {
				v.Data = imgAddRange(v.Data, off, n)
				v.ByteCount += n
				continue
			}
			if e = read(x, aBuf, off); e != nil {
				return v, e
			}
			if e = read(y, bBuf, off); e != nil {
				return v, e
			}
			if !bytes.Equal(aBuf[:n], bBuf[:n]) || off+n > common {
				v.Data = imgAddRange(v.Data, off, n)
				for i := int64(0); i < n; i++ {
					if off+i >= common || aBuf[i] != bBuf[i] {
						v.ByteCount++
					}
				}
			}
		}
	}
	return v, nil
}
func TestBacklogNativeVerifiedVolumeDiff1790(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	v, e := s.VolumeCreate(16<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	ok(e)
	w.keep = true
	_, e = w.WriteAt(src[1<<20:5<<20], 2<<20)
	ok(e)
	a, e := w.Commit()
	ok(e)
	ok(w.Close())
	// Choose genuine multi-block native extent then force a same-byte
	// single-block rewrite in its middle, changing mapping but not data.
	r, e := s.VolumeOpenReader(v.Volume, a.Gen)
	ok(e)
	rows, e := r.view.rows(512, 1536)
	ok(e)
	var off int64 = -1
	for _, x := range rows {
		if x.kind == volData && x.n >= 3 && x.whole() {
			off = int64(x.start+1) * 4096
			break
		}
	}
	if off < 0 {
		t.Fatal("no multiblock extent")
	}
	buf := make([]byte, 4096)
	_, e = r.ReadAt(buf, off)
	ok(e)
	ok(r.Close())
	w, e = s.VolumeOpenWriter(v.Volume, a.Gen)
	ok(e)
	w.keep = true
	_, e = w.WriteAt(buf, off)
	ok(e)
	b, e := w.Commit()
	ok(e)
	ok(w.Close())
	w, e = s.VolumeOpenWriter(v.Volume, b.Gen)
	ok(e)
	buf[123] ^= 1
	_, e = w.WriteAt(buf, off)
	ok(e)
	ok(w.WriteZeroes(12<<20, 4096))
	ok(w.Resize((17 << 20) + 17))
	c, e := w.Commit()
	ok(e)
	ok(w.Close())
	aa, _, e := s.VolumeDigest(v.Volume, a.Gen)
	ok(e)
	bb, _, e := s.VolumeDigest(v.Volume, b.Gen)
	ok(e)
	if aa != bb {
		t.Fatal("same-body rewrite changed full digest")
	}
	for _, p := range [][2]uint64{{a.Gen, b.Gen}, {b.Gen, c.Gen}, {c.Gen, b.Gen}, {a.Gen, c.Gen}, {a.Gen, a.Gen}} {
		ref, e := verifiedVolume1790(s, v.Volume, p[0], p[1], false)
		ok(e)
		base, e := verifiedVolume1790(s, v.Volume, p[0], p[1], true)
		ok(e)
		if !slices.Equal(ref.Data, base.Data) || !slices.Equal(ref.Allocation, base.Allocation) || ref.ByteCount != base.ByteCount {
			t.Fatal("verify", p, ref, base)
		}
		m, _, e := s.VolumeChanges(v.Volume, p[0], p[1], 0, 0)
		ok(e)
		var mapped int64
		for _, q := range m {
			mapped += q.Len
		}
		t.Logf("verifiedDiff1790 %d->%d mapBytes=%d data=%v alloc=%v changedBytes=%d candidateRead=%d fullRead=%d", p[0], p[1], mapped, ref.Data, ref.Allocation, ref.ByteCount, ref.ReadBytes, base.ReadBytes)
		if p[0] == a.Gen && p[1] == b.Gen && (mapped == 0 || ref.ByteCount != 0 || len(ref.Allocation) != 0) {
			t.Fatal("not actual map-only rewrite")
		}
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
