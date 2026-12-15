package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"math/rand/v2"
	"testing"
)

// TestDF106FrameOpsSizedExactly: every frame the encoder writes, in every mode, decodes into an operation slice
// allocated once at exactly its length (xdCountOps agrees with the decoder), and truncating the payload still fails.
func TestDF106FrameOpsSizedExactly(t *testing.T) {
	modes := map[byte]int{}
	for _, c := range df81Cases() {
		ops := df16Match(t, c.bases, c.target)
		sum := sha256Sum(c.target)
		for on, o := range df81Opts() {
			blob, _, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, o)
			mustOKTB(t, err)
			h, _, err := xdParseHeader(blob)
			mustOKTB(t, err)
			hb := df16HeaderBases(t, blob, c.bases)
			dict := func(segs []xdDictSeg) ([]byte, error) {
				var d []byte
				for _, s := range segs {
					d = append(d, hb[s.base][s.off:s.off+s.n]...)
				}
				return d, nil
			}
			for i, f := range h.frames {
				modes[f.mode]++
				p := blob[f.poff : f.poff+f.plen]
				got, err := xdDecodeFrameWith(&h, i, p, dict)
				mustOKTB(t, err)
				if cap(got) != len(got) || len(got) == 0 {
					t.Fatalf("%s/%s frame %d (mode %d): %d operations in a slice of %d", c.name, on, i, f.mode, len(got), cap(got))
				}
				if f.mode&(xdModeDeflate|xdModeLZRC) == 0 && f.plen > 1 {
					h2 := h
					h2.frames = append([]xdFrame(nil), h.frames...)
					h2.frames[i].plen--
					if _, err := xdDecodeFrameWith(&h2, i, p[:len(p)-1], dict); err == nil {
						t.Fatalf("%s/%s frame %d: a truncated program decoded", c.name, on, i)
					}
				}
			}
		}
	}
	if len(modes) < 3 {
		t.Fatalf("frame modes exercised: %v", modes)
	}
}

func TestDF106CountOpsMalformed(t *testing.T) {
	for _, c := range []struct {
		prog  []byte
		split bool
		want  int
	}{
		{nil, false, 0},
		{[]byte{0, 2, 'a', 'b'}, false, 1},
		{[]byte{0, 5, 'a'}, false, 0},             // literal past the end
		{[]byte{1, 0, 3, 4, 0, 1, 'x'}, false, 2}, // copy, literal
		{[]byte{1, 0, 3}, false, 0},               // truncated copy
		{[]byte{0, 7, 0, 3}, true, 2},             // split literals take no inline bytes
		{[]byte{0, 0x80}, false, 0},               // truncated varint
	} {
		if got := xdCountOps(c.prog, c.split); got != c.want {
			t.Fatalf("xdCountOps(%v, %v) = %d, want %d", c.prog, c.split, got, c.want)
		}
	}
}

// df106Envelope serializes a version-1 XD envelope of uncoded frames from explicit programs (malformed ones
// included): xdEncodeOpsSum's header layout.
func df106Envelope(size int64, sum [32]byte, refs []xdBaseRef, spans []int64, progs [][]byte) []byte {
	h := append([]byte(xdMagic), xdVersion)
	h = binary.AppendUvarint(h, uint64(size))
	h = append(h, sum[:]...)
	h = append(h, byte(len(refs)))
	for _, r := range refs {
		h = append(h, r.SHA[:]...)
		h = binary.AppendUvarint(h, uint64(r.Size))
	}
	h = binary.AppendUvarint(h, uint64(len(progs)))
	for i, p := range progs {
		h = binary.AppendUvarint(h, uint64(spans[i]))
		h = append(h, 0)
		h = binary.AppendUvarint(h, uint64(len(p)))
	}
	for _, p := range progs {
		h = append(h, p...)
	}
	return h
}

// df106Delta stores blob's pieces and returns a context (served settings when ranged, else a scan) whose overlay
// holds the delta record for target over the base pin bref.
func df106Delta(t *testing.T, s *Store, target, blob []byte, refs []xdBaseRef, ranged bool) (*authCtx, *authRecord) {
	t.Helper()
	rec := &authRecord{SHA: sha256Sum(target), Size: int64(len(target)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs}
	var err error
	rec.Pieces, err = s.authWritePieces(context.Background(), blob)
	mustOK(t, err)
	c := s.newAuthScanCtx()
	if ranged {
		c = s.newAuthCtx()
		c.sparse = true
	}
	c.overlay = map[[32]byte]*authRecord{rec.SHA: rec}
	t.Cleanup(c.close)
	return c, rec
}

func df106ReadAll(b authBody, p []byte, off int64) error { return authReadFull(b, p, off) }

// TestDF106RawFramesExecutedInPlace: ranged reads of long uncoded frames (one huge literal, literals between
// copies, frames shorter than the in-place threshold) walk the frame (execRaw) and return exactly the bytes a
// whole-frame decode does, at random offsets, across frame ends, in sequential chunks (the walk resumes) and
// backwards; a whole read through the ranged context matches too, and only the pieces holding the requested
// bytes and the headers before them are read.
func TestDF106RawFramesExecutedInPlace(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(1, 300<<10)
	bsha, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{bsha, int64(len(base))}}
	lit := genRandomBytes(2, 700<<10)
	var target []byte
	var progs [][]byte
	var spans []int64
	add := func(p []byte, span int64) { progs, spans = append(progs, p), append(spans, span) }
	// frame 0: one literal of 700 KiB
	add(binary.AppendUvarint([]byte{0}, uint64(len(lit))), int64(len(lit)))
	progs[0] = append(progs[0], lit...)
	target = append(target, lit...)
	// frame 1: alternating literals and copies (copies far apart in the base), 200 KiB of literal bytes
	var p1 []byte
	var span1 int64
	for i := range 50 {
		l := genRandomBytes(int64(10+i), 4000+i*7)
		p1 = append(binary.AppendUvarint(append(p1, 0), uint64(len(l))), l...)
		o, n := int64((i*97*1024)%(250<<10)), int64(1000+i*31)
		p1 = binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint(append(p1, 1), 0), uint64(o)), uint64(n))
		target = append(append(target, l...), base[o:o+n]...)
		span1 += int64(len(l)) + n
	}
	add(p1, span1)
	// frame 2: short (decoded whole, under authRawSparseMin)
	small := genRandomBytes(3, 5000)
	add(append(binary.AppendUvarint([]byte{0}, uint64(len(small))), small...), int64(len(small)))
	target = append(target, small...)
	blob := df106Envelope(int64(len(target)), sha256Sum(target), refs, spans, progs)

	served, rec := df106Delta(t, s, target, blob, refs, true)
	b, _, err := served.body(rec.SHA, 0, 1)
	mustOK(t, err)
	scan, _ := df106Delta(t, s, target, blob, refs, false)
	ref, _, err := scan.body(rec.SHA, 0, 1)
	mustOK(t, err)
	size := int64(len(target))
	check := func(off, n int64) {
		t.Helper()
		got, want := make([]byte, n), make([]byte, n)
		mustOK(t, df106ReadAll(b, got, off))
		mustOK(t, df106ReadAll(ref, want, off))
		if !bytes.Equal(got, target[off:off+n]) || !bytes.Equal(want, got) {
			t.Fatalf("[%d,+%d): ranged read differs from the target", off, n)
		}
	}
	rng := rand.New(rand.NewPCG(106, 3))
	for range 300 {
		n := []int64{1, 17, 4096, 65536, 300 << 10}[rng.IntN(5)]
		off := rng.Int64N(size - n + 1)
		check(off, n)
	}
	for _, e := range []int64{int64(len(lit)), int64(len(lit)) + span1} {
		check(e-1, 2)
		check(e-5000, 10000)
	}
	for off := int64(0); off < size; off += 8191 {
		check(off, min(8191, size-off))
	}
	for off := size - 3000; off > 0; off -= 77777 {
		check(off, 3000)
	}
	check(0, size)
	if _, err := b.ReadAt(make([]byte, 10), size-5); err != io.EOF {
		t.Fatalf("read past the end: %v", err)
	}
	// nested: a delta whose COPYs read the raw-frame delta at depth 2 (the walk runs inside a base read)
	var p2 []byte
	var t2 []byte
	for i := range 40 {
		o, n := int64((i*131071)%int(size-70000)), int64(20000+i*1000)
		p2 = binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint(append(p2, 1), 0), uint64(o)), uint64(n))
		t2 = append(t2, target[o:o+n]...)
		p2 = append(binary.AppendUvarint(append(p2, 0), 3), 'x', 'y', 'z')
		t2 = append(t2, 'x', 'y', 'z')
	}
	refs2 := []xdBaseRef{{rec.SHA, size}}
	blob2 := df106Envelope(int64(len(t2)), sha256Sum(t2), refs2, []int64{int64(len(t2))}, [][]byte{p2})
	for _, ranged := range []bool{true, false} {
		c3, rec2 := df106Delta(t, s, t2, blob2, refs2, ranged)
		c3.overlay[rec.SHA] = rec
		rec2.Depth = 2
		b3, _, err := c3.body(rec2.SHA, 0, 1)
		mustOK(t, err)
		for range 100 {
			n := []int64{1, 4096, 65536}[rng.IntN(3)]
			off := rng.Int64N(int64(len(t2)) - n + 1)
			got := make([]byte, n)
			mustOK(t, df106ReadAll(b3, got, off))
			if !bytes.Equal(got, t2[off:off+n]) {
				t.Fatalf("nested (ranged %v) [%d,+%d): wrong bytes", ranged, off, n)
			}
		}
	}
	// a 4 KiB read deep in the long literal reads the header's piece and the one or two holding the bytes
	c2, _ := df106Delta(t, s, target, blob, refs, true)
	b2, _, err := c2.body(rec.SHA, 0, 1)
	mustOK(t, err)
	before := c2.st.pieceBytes.Load()
	mustOK(t, df106ReadAll(b2, make([]byte, 4096), 500<<10))
	if got := c2.st.pieceBytes.Load() - before; got > 3*xdPieceSize {
		t.Fatalf("4 KiB read of a 700 KiB literal frame read %d piece bytes", got)
	}
	if c2.st.progs.Load() != 0 {
		t.Fatalf("%d frames decoded", c2.st.progs.Load())
	}
}

// TestDF106RawFramesMalformed: a walk fails on every malformed operation it reaches, as the whole-frame decode
// does: unknown tag, literal past the frame, copy past its base or with a bad base index, operations spanning
// more or less than the frame, truncated header varints.
func TestDF106RawFramesMalformed(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(1, 100<<10)
	bsha, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{bsha, int64(len(base))}}
	lit := genRandomBytes(2, 80<<10)
	litOp := append(binary.AppendUvarint([]byte{0}, uint64(len(lit))), lit...)
	cp := func(bi, off, n uint64) []byte {
		return binary.AppendUvarint(binary.AppendUvarint(binary.AppendUvarint([]byte{1}, bi), off), n)
	}
	cases := []struct {
		name string
		prog []byte
		span int64
	}{
		{"tag", append(append([]byte{}, litOp...), 9, 1, 1), int64(len(lit)) + 1},
		{"literal past frame", append(append([]byte{}, litOp...), binary.AppendUvarint([]byte{0}, 1000)...), int64(len(lit)) + 1000},
		{"copy past base", append(append([]byte{}, litOp...), cp(0, uint64(len(base))-10, 20)...), int64(len(lit)) + 20},
		{"base index", append(append([]byte{}, litOp...), cp(1, 0, 20)...), int64(len(lit)) + 20},
		{"zero copy", append(append([]byte{}, litOp...), cp(0, 0, 0)...), int64(len(lit))},
		{"short span", append(append([]byte{}, litOp...), cp(0, 0, 20)...), int64(len(lit)) + 40},
		{"long ops", append(append([]byte{}, litOp...), cp(0, 0, 20)...), int64(len(lit)) + 10},
		{"truncated varint", append(append([]byte{}, litOp...), 1, 0, 0x80), int64(len(lit)) + 1},
	}
	for _, c := range cases {
		target := genRandomBytes(5, int(c.span))
		blob := df106Envelope(c.span, sha256Sum(target), refs, []int64{c.span}, [][]byte{c.prog})
		for _, ranged := range []bool{true, false} {
			ctx, rec := df106Delta(t, s, target, blob, refs, ranged)
			b, _, err := ctx.body(rec.SHA, 0, 1)
			if err != nil {
				continue // the header itself is refused
			}
			// a read reaching the bad operation (the end of the frame) fails in both contexts
			if _, err := b.ReadAt(make([]byte, 64), c.span-64); err == nil {
				t.Fatalf("%s (ranged %v): read over the malformed operation succeeded", c.name, ranged)
			}
		}
	}
}

// TestDF106RawFramesCorruptPiece: a damaged envelope piece fails every ranged read that needs it and no other.
func TestDF106RawFramesCorruptPiece(t *testing.T) {
	s := newTestStore(t)
	base := genRandomBytes(1, 64<<10)
	bsha, err := g1Pin(s, base)
	mustOK(t, err)
	refs := []xdBaseRef{{bsha, int64(len(base))}}
	target := genRandomBytes(2, 400<<10)
	blob := df106Envelope(int64(len(target)), sha256Sum(target), refs, []int64{int64(len(target))},
		[][]byte{append(binary.AppendUvarint([]byte{0}, uint64(len(target))), target...)})
	_, rec := df106Delta(t, s, target, blob, refs, true)
	victim := rec.Pieces[len(rec.Pieces)/2]
	var vAt int64
	for _, p := range rec.Pieces {
		if p == victim {
			break
		}
		vAt += p.Len
	}
	corruptChunkAnyLayout(t, s, victim.SHA)
	s.ccache.purge()
	hdr := int64(len(blob)) - int64(len(target)) // the literal's first byte in the envelope
	read := func(off int64) error {
		c := s.newAuthCtx()
		c.sparse = true
		c.overlay = map[[32]byte]*authRecord{rec.SHA: rec}
		defer c.close()
		b, _, err := c.body(rec.SHA, 0, 1)
		if err != nil {
			return err
		}
		return df106ReadAll(b, make([]byte, 100), off)
	}
	if err := read(vAt - hdr + 10); err == nil {
		t.Fatal("a read of the damaged piece succeeded")
	}
	if err := read(vAt - hdr - 4096); err != nil {
		t.Fatalf("a read before the damaged piece failed: %v", err)
	}
}
