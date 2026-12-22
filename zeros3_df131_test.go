package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"testing"
)

// df131OldDecode is the decoder of xdDecodeFrameWith before DF131, verbatim: the oracle of xdLowerFrame.
func df131OldDecode(h *xdHeader, i int, payload []byte, dict func([]xdDictSeg) ([]byte, error)) ([]xdOp, error) {
	f := h.frames[i]
	if int64(len(payload)) != f.plen || !xdModeValid(h.ver, f.mode) {
		return nil, errDelta
	}
	prog := payload
	if f.mode&(xdModeDeflate|xdModeLZRC) != 0 {
		var d []byte
		if f.mode&xdModeDict != 0 {
			segs, rest, err := xdParseDictDesc(h, payload)
			if err != nil || dict == nil {
				return nil, errDelta
			}
			if d, err = dict(segs); err != nil {
				return nil, err
			}
			var n int64
			for _, s := range segs {
				n += s.n
			}
			if int64(len(d)) != n {
				return nil, errDelta
			}
			payload = rest
		}
		var err error
		limit := min(8*f.span+(64<<10), xdMaxProgram)
		if f.mode&xdModeLZRC != 0 {
			prog, err = xdLZRCDecode(payload, d, limit)
		} else {
			prog, err = xdInflateDict(payload, d, limit)
		}
		if err != nil {
			return nil, err
		}
	}
	var lits, res []byte
	pos := 0
	section := func() ([]byte, bool) {
		n, w := binary.Uvarint(prog[pos:])
		if w <= 0 || n > uint64(len(prog)-pos-w) {
			return nil, false
		}
		b := prog[pos+w : pos+w+int(n)]
		pos += w + int(n)
		return b, true
	}
	if f.mode&xdModeResid != 0 {
		var ok bool
		if res, ok = section(); !ok {
			return nil, errDelta
		}
	}
	if f.mode&xdModeSplit != 0 {
		var ok bool
		if lits, ok = section(); !ok {
			return nil, errDelta
		}
	}
	var shift [xdMaxBases]int64
	// Sized once (DF106): appending 80-byte operations one at a time reallocated and cleared the slice
	// O(log n) times per frame, a third of a warm-chunk 4 KiB read; the decoded frame also kept up to 2x
	// the memory xdFrameBytes charges for it.
	ops := make([]xdOp, 0, xdCountOps(prog[pos:], f.mode&xdModeSplit != 0))
	tpos := f.tpos
	for pos < len(prog) {
		tag := prog[pos]
		pos++
		n, w := binary.Uvarint(prog[pos:])
		if w <= 0 {
			return nil, errDelta
		}
		pos += w
		switch {
		case tag == 0:
			if n == 0 {
				return nil, errDelta
			}
			var lit []byte
			if f.mode&xdModeSplit != 0 {
				if n > uint64(len(lits)) {
					return nil, errDelta
				}
				lit, lits = lits[:n], lits[n:]
			} else {
				if n > uint64(len(prog)-pos) {
					return nil, errDelta
				}
				lit = prog[pos : pos+int(n)]
				pos += int(n)
			}
			ops = append(ops, xdOp{tpos: tpos, n: int64(n), base: -1, lit: lit})
			tpos += int64(n)
		case tag == 1 || tag == 2 && f.mode&xdModeShift != 0 || tag == 3 && f.mode&xdModeResid != 0:
			bi := n
			v, w := binary.Uvarint(prog[pos:])
			if w <= 0 {
				return nil, errDelta
			}
			pos += w
			ln, w := binary.Uvarint(prog[pos:])
			if w <= 0 || ln == 0 || ln > uint64(xdMaxObject) || bi >= uint64(len(h.bases)) {
				return nil, errDelta
			}
			pos += w
			off := v
			if tag >= 2 {
				if v>>1 > uint64(2*xdMaxObject) {
					return nil, errDelta
				}
				o := tpos + shift[bi] + int64(v>>1)
				if v&1 != 0 {
					o = tpos + shift[bi] - int64(v>>1) - 1
				}
				if o < 0 {
					return nil, errDelta
				}
				off = uint64(o)
			}
			if off > uint64(h.bases[bi].Size) || ln > uint64(h.bases[bi].Size)-off {
				return nil, errDelta
			}
			shift[bi] = int64(off) - tpos
			op := xdOp{tpos: tpos, n: int64(ln), base: int(bi), off: int64(off)}
			if tag == 3 {
				if ln > uint64(len(res)) {
					return nil, errDelta
				}
				op.res, res = res[:ln], res[ln:]
			}
			ops = append(ops, op)
			tpos += int64(ln)
		default:
			return nil, errDelta
		}
		if len(ops) > xdMaxOps {
			return nil, errDelta
		}
	}
	if tpos != f.tpos+f.span || len(lits) != 0 || len(res) != 0 {
		return nil, errDelta
	}
	return ops, nil
}

// TestDF131LowerMatchesDecoder: on real frames of every mode, damaged ones included, the lowering accepts what the
// old decoder accepted and gives the same operations.
func TestDF131LowerMatchesDecoder(t *testing.T) {
	r := rand.New(rand.NewPCG(131, 1))
	ok, bad := 0, 0
	for _, d := range df42Deltas(t, df42Lab(t)) {
		for i, f := range d.hdr.frames {
			buf := make([]byte, f.plen)
			mustOK(t, d.blobFull(buf, f.poff))
			for k := range 60 {
				b := bytes.Clone(buf)
				h := d.hdr
				if k > 0 {
					b[r.IntN(len(b))] ^= byte(1 << r.IntN(8))
				}
				if a, c := df131Same(t, &h, i, b, d.dict); a {
					ok++
				} else if c {
					bad++
				}
			}
		}
	}
	if ok == 0 || bad == 0 {
		t.Fatalf("accepted %d, refused %d", ok, bad)
	}
	t.Logf("accepted %d, refused %d", ok, bad)
}

func df131Same(t *testing.T, h *xdHeader, i int, b []byte, dict func([]xdDictSeg) ([]byte, error)) (accepted, refused bool) {
	t.Helper()
	want, werr := df131OldDecode(h, i, b, dict)
	got, gerr := xdDecodeFrameWith(h, i, b, dict)
	if (werr == nil) != (gerr == nil) || len(got) != len(want) {
		t.Fatalf("frame %d: old %d ops %v, new %d ops %v", i, len(want), werr, len(got), gerr)
	}
	for k, o := range got {
		w := want[k]
		if o.tpos != w.tpos || o.n != w.n || o.base != w.base || w.base >= 0 && o.off != w.off || !bytes.Equal(o.lit, w.lit) || !bytes.Equal(o.res, w.res) {
			t.Fatalf("frame %d op %d: %+v, want %+v", i, k, o, w)
		}
	}
	return werr == nil, werr != nil
}

// FuzzDF131Lower: uncoded programs of every flag set, arbitrary bytes.
func FuzzDF131Lower(f *testing.F) {
	f.Add(byte(0), uint16(9), []byte{0, 3, 'a', 'b', 'c', 1, 0, 5, 6})
	f.Add(byte(xdModeSplit|xdModeShift), uint16(7), []byte{2, 'x', 'y', 0, 2, 2, 1, 4, 5})
	f.Add(byte(xdModeResid|xdModeSplit|xdModeShift), uint16(8), []byte{4, 1, 2, 3, 4, 0, 3, 0, 0, 4, 2, 0, 3, 4})
	f.Fuzz(func(t *testing.T, mode byte, span uint16, prog []byte) {
		h := &xdHeader{ver: xdVersionLZRC, size: int64(span) + 100, bases: []xdBaseRef{{Size: 1000}, {Size: 77}},
			frames: []xdFrame{{tpos: 100, span: int64(span), mode: mode & (xdModeSplit | xdModeShift | xdModeResid), plen: int64(len(prog))}}}
		if span == 0 {
			return // the header parser refuses it
		}
		df131Same(t, h, 0, prog, nil)
	})
}
