package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type rp393PieceSet map[[32]byte]int64

func rp393Bytes(p rp393PieceSet) int64 {
	var n int64
	for _, v := range p {
		n += v
	}
	return n
}
func rp393Mark(p rp393PieceSet, ps []authPiece, ends []int64, a, b int64) {
	if a >= b {
		return
	}
	start, _ := slices.BinarySearch(ends, a+1)
	stop, _ := slices.BinarySearch(ends, b)
	for i := start; i < min(stop+1, len(ps)); i++ {
		p[ps[i].SHA] = ps[i].Len
	}
}

// Independent exact own-piece model for the existing raw native program.
// The frame is already a verified native encoder result. No format or reader
// changes: account for every bounded header probe and requested literal range.
func rp393Model(t *testing.T, blob []byte, h xdHeader, f xdFrame, ps []authPiece, ends []int64, a, b int64) rp393PieceSet {
	t.Helper()
	p := rp393PieceSet{}
	rp393Mark(p, ps, ends, 0, h.hdrLen)
	off := f.poff
	end := f.poff + f.plen
	target := f.tpos
	for target < b {
		if off >= end {
			t.Fatal("raw frame length")
		}
		op := blob[off]
		start := off
		rp393Mark(p, ps, ends, off, min(end, off+1+3*binary.MaxVarintLen64))
		off++
		num := func() int64 {
			v, n := binary.Uvarint(blob[off:end])
			if n <= 0 {
				t.Fatal("native encoded varint")
			}
			off += int64(n)
			return int64(v)
		}
		var n int64
		if op == 0 {
			n = num()
			lo, hi := max(a, target), min(b, target+n)
			if lo < hi {
				rp393Mark(p, ps, ends, off+lo-target, off+hi-target)
			}
			off += n
		} else if op == 1 {
			_ = num()
			_ = num()
			n = num()
		} else {
			t.Fatal("native raw op", op)
		}
		if n <= 0 || off <= start {
			t.Fatal("native frame progress")
		}
		target += n
	}
	return p
}
func rp393Put(t *testing.T, s *Store, k string, p []byte) manifestV1 {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	_, m, e := s.headServed("b", k)
	if e != nil {
		t.Fatal(e)
	}
	return m.man
}
func rp393Panel(t *testing.T, name string, a, b []byte, program int64) {
	t.Helper()
	x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	blob, _, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(x.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 1 << 20, program: program, coding: true, resid: true, demote: true})
	if e != nil {
		t.Fatal(e)
	}
	blob, e = xdRecodeFrames(blob, []xdSrc{src}, xdCoders{static: true}, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	h, more, e := xdParseHeader(blob)
	if e != nil || more {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	rp393Put(t, s, "base", a)
	rp393Put(t, s, "target", b)
	_, sm, e := s.headServed("b", "base")
	if e != nil {
		t.Fatal(e)
	}
	sm, e = s.listWhole(sm)
	if e != nil {
		t.Fatal(e)
	}
	ps := make([]authPiece, 0, sm.chunkCount())
	var total int64
	for i := range sm.chunkCount() {
		ps = append(ps, authPiece{sm.sum(i), sm.length(i)})
		total += sm.length(i)
	}
	if total != int64(len(a)) {
		t.Fatal("actual complete native manifest list", total, len(a))
	}

	pin := &authRecord{SHA: src.sha, Size: int64(len(a)), Gen: 1, Form: authFormPin, Pieces: ps}
	if e = s.authPublish(pin); e != nil {
		t.Fatal(e)
	}
	own, e := s.authWritePieces(context.Background(), blob)
	if e != nil {
		t.Fatal(e)
	}
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: h.bases, Pieces: own}
	// Verify the complete ordinary native reconstructed bytes before making
	// this fixture's actual delta record visible.
	c := s.newAuthScanCtx()
	body, e := c.newDelta(rec, 1)
	if e != nil {
		t.Fatal(e)
	}
	got := make([]byte, len(b))
	n, e := body.ReadAt(got, 0)
	c.close()
	if e != nil || n != len(b) || !bytes.Equal(got, b) {
		t.Fatal("native complete proof", e, n)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
	ends := make([]int64, len(own))
	set := rp393PieceSet{}
	var acc int64
	for i, p := range own {
		acc += p.Len
		ends[i] = acc
		set[p.SHA] = p.Len
	}
	g := &rgGraph{s: s, clen: make([]int64, len(own)), cprog: make([]byte, len(own))}
	o := &rgOpt{}
	for i, p := range own {
		g.clen[i] = p.Len
		o.pieces = append(o.pieces, int32(i))
	}
	if e = g.layoutDelta(o, blob, int64(len(b)), nil); e != nil {
		t.Fatal(e)
	}
	// Real plan cache layout encode and decode, not an in-memory only oracle.
	var w rgPW
	w.layout(o)
	var round rgOpt
	round.pieces = slices.Clone(o.pieces)
	round.bases = slices.Clone(o.bases)
	r := rgPR{b: w.b}
	if !r.layout(&round) || !r.done() {
		t.Fatal("native cache layout round trip")
	}
	if len(round.rawFrames) != len(o.rawFrames) {
		t.Fatal("cached raw layout count")
	}
	stockOpt := *o
	stockOpt.rawFrames = nil
	var old rgPW
	old.layout(&stockOpt)
	t.Logf("family=%s cached_raw_frames=%d actual_extra_layout_bytes=%d", name, len(o.rawFrames), len(w.b)-len(old.b))
	var rawFrames []int
	for i, f := range h.frames {
		if f.mode == 0 && f.plen >= authRawSparseMin {
			rawFrames = append(rawFrames, i)
		}
	}
	var stockTotal, modelTotal, actualTotal int64
	var queries int
	for j, fi := range rawFrames {
		// Sample evenly across actual large raw-frame population.
		if len(rawFrames) > 32 && j%((len(rawFrames)+31)/32) != 0 {
			continue
		}
		f := h.frames[fi]
		for _, width := range []int64{4096, 16384} {
			for _, off := range []int64{f.tpos, f.tpos + (f.span-width)/2, f.tpos + f.span - width} {
				if off < f.tpos || off+width > f.tpos+f.span {
					continue
				}
				model := rp393Model(t, blob, h, f, own, ends, off, off+width)
				touch := newRGTouch()
				for _, id := range o.hdr {
					touch.mark(id, ^uint64(0), 0)
				}
				g.touchUnits(&stockOpt, off, off+width, touch, 0, rgFirstUnit(o.units, off))
				stock := rp393PieceSet{}
				for _, id := range touch.keys {
					p := own[id]
					stock[p.SHA] = p.Len
				}
				for _, opt := range []*rgOpt{o, &round} {
					fresh := newRGTouch()
					fresh.structuredRange = true
					for _, id := range opt.hdr {
						fresh.mark(id, ^uint64(0), 0)
					}
					g.touchUnits(opt, off, off+width, fresh, 0, rgFirstUnit(opt.units, off))
					candidate := rp393PieceSet{}
					for _, id := range fresh.keys {
						p := own[id]
						candidate[p.SHA] = p.Len
					}
					if len(candidate) != len(model) {
						t.Fatal("native layout pricing piece count", fi, off, len(candidate), len(model))
					}
					for sum, n := range model {
						if candidate[sum] != n {
							t.Fatal("native cached/uncached piece cost", fi, off, sum)
						}
					}
					whole := newRGTouch()
					whole.whole = true
					whole.structuredRange = true
					for _, id := range opt.hdr {
						whole.mark(id, ^uint64(0), 0)
					}
					g.touchUnits(opt, off, off+width, whole, 0, rgFirstUnit(opt.units, off))
					all := rp393PieceSet{}
					for _, id := range whole.keys {
						p := own[id]
						all[p.SHA] = p.Len
					}
					if len(all) != len(stock) {
						t.Fatal("whole conservative fallback")
					}
					for sum, n := range stock {
						if all[sum] != n {
							t.Fatal("whole price changed")
						}
					}
				}
				actual := rp393PieceSet{}
				c := s.newAuthCtx()
				c.cc = nil
				c.sparse = true
				c.ranged = true
				c.trace = func(kind byte, sum [32]byte, _ int64, n int64) {
					if kind == 'c' && set[sum] != 0 {
						actual[sum] = max(actual[sum], n)
					}
				}
				d, _, e := c.body(rec.SHA, rec.Size, 0)
				if e != nil {
					t.Fatal(e)
				}
				p := make([]byte, width)
				n, e := d.ReadAt(p, off)
				c.close()
				if e != nil || int64(n) != width || !bytes.Equal(p, b[off:off+width]) {
					t.Fatal("native sparse bytes", fi, off, e)
				}
				if len(model) != len(actual) {
					t.Fatal("modeled own pieces differ", name, fi, off, width, len(model), len(actual))
				}
				for sum, price := range model {
					if actual[sum] != price {
						t.Fatal("own piece charge", fi, off, sum, price, actual[sum])
					}
				}
				stockTotal += rp393Bytes(stock)
				modelTotal += rp393Bytes(model)
				actualTotal += rp393Bytes(actual)
				queries++
			}
		}
	}
	t.Logf("family=%s source=%x target=%x native_envelope=%d all_frames=%d actual_large_raw_frames=%d queried_ranges=%d native_full_frame_model_bytes=%d exact_piece_model_bytes=%d actual_native_own_piece_bytes=%d", name, src.sha, rec.SHA, len(blob), len(h.frames), len(rawFrames), queries, stockTotal, modelTotal, actualTotal)
}
func TestBacklogRawPrice397(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	read := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, name := range []string{"versioned", "hiredis"} {
		a := read("/tmp/zs283-corpus/" + name + "-l1.pack")
		b := read("/tmp/zs283-corpus/" + name + "-l9.pack")
		rp393Panel(t, name, a, b, 128<<10)
	}
	a := read(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	p := read("/tmp/zs235-corpus/source-default.zst")
	b := bytes.Clone(a)
	copy(b[1<<20:3<<20], p[2<<20:4<<20])
	rp393Panel(t, fmt.Sprint("controlled-large-literal"), a, b, 512<<10)
}
