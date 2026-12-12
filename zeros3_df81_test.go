package main

import (
	"bytes"
	"crypto/sha256"
	"slices"
	"testing"
)

// DF81: trial pricing economics. The lean frame payload (no version-1 DEFLATE beside a residual program) and
// the encoder-supplied frame copies that let deltaOpt lay a trial envelope out without decoding it.

type df81Case struct {
	name   string
	bases  [][]byte
	target []byte
}

func df81Cases() []df81Case {
	older, base, target := df16History(81, 1<<20)
	rb, rt := df25Reloc(81, 400<<10)
	rnd := genRandomBytes(81, 300<<10)
	return []df81Case{
		{"json", [][]byte{base, older}, target},
		{"reloc", [][]byte{rb}, rt},
		{"random-insert", [][]byte{rnd}, slices.Concat(rnd[:100<<10], genRandomBytes(82, 3000), rnd[100<<10:])},
		{"unrelated", [][]byte{rnd}, genRandomBytes(83, 200<<10)},
	}
}

// df81Opts are the framings and frame extensions the trials run with: the default policy's and every
// extension the encoder offers, alone and together.
func df81Opts() map[string]xdEncOpts {
	def := (AuthPolicy{}).norm().xdOpts()
	all := def
	all.coding, all.dict, all.altSpan, all.altProgram = true, true, 32<<10, 0
	noDemote := def
	noDemote.demote = false
	small := def
	small.span, small.program = 16<<10, 4<<10
	dict := def
	dict.coding, dict.dict, dict.resid, dict.demote = true, true, false, false
	return map[string]xdEncOpts{"default": def, "all": all, "nodemote": noDemote, "small": small, "dict": dict}
}

// df81FrameCopies is the copies the engine's decoder yields for frame i, as xdEncOpts.lay receives them.
func df81FrameCopies(t *testing.T, blob []byte, i int, bases [][]byte) []xdOp {
	t.Helper()
	h, _, err := xdParseHeader(blob)
	mustOKTB(t, err)
	hb := df16HeaderBases(t, blob, bases)
	f := h.frames[i]
	ops, err := xdDecodeFrameWith(&h, i, blob[f.poff:f.poff+f.plen], func(segs []xdDictSeg) ([]byte, error) {
		var d []byte
		for _, s := range segs {
			d = append(d, hb[s.base][s.off:s.off+s.n]...)
		}
		return d, nil
	})
	mustOKTB(t, err)
	var c []xdOp
	for _, op := range ops {
		if op.base >= 0 {
			c = append(c, xdOp{tpos: op.tpos, n: op.n, base: op.base, off: op.off})
		}
	}
	return c
}

func df81OpEq(a, b xdOp) bool {
	return a.tpos == b.tpos && a.n == b.n && a.base == b.base && a.off == b.off && a.lit == nil && b.lit == nil && a.res == nil && b.res == nil
}

// TestDF81LayoutCopiesMatchDecode: the copies xdEncOpts.lay receives for each frame are exactly those the
// decoder reads back from the frame's payload, in every mode the encoder picks, and asking for them leaves
// the envelope byte for byte the same.
func TestDF81LayoutCopiesMatchDecode(t *testing.T) {
	modes := map[byte]int{}
	for _, c := range df81Cases() {
		ops := df16Match(t, c.bases, c.target)
		sum := sha256.Sum256(c.target)
		for on, o := range df81Opts() {
			var fc [][]xdOp
			lo := o
			lo.lay = &fc
			blob, refs, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, lo)
			mustOKTB(t, err)
			b2, r2, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, o)
			mustOKTB(t, err)
			if !bytes.Equal(blob, b2) || !slices.Equal(refs, r2) {
				t.Fatalf("%s/%s: the envelope differs when frame copies are asked for", c.name, on)
			}
			h, _, err := xdParseHeader(blob)
			mustOKTB(t, err)
			if len(fc) != len(h.frames) {
				t.Fatalf("%s/%s: %d frame copy lists for %d frames", c.name, on, len(fc), len(h.frames))
			}
			for i, f := range h.frames {
				modes[f.mode]++
				if want := df81FrameCopies(t, blob, i, c.bases); !slices.EqualFunc(want, fc[i], df81OpEq) {
					t.Fatalf("%s/%s: frame %d (mode %#x): encoder copies differ from the decoded ones", c.name, on, i, f.mode)
				}
			}
			if got, err := df16EngineDecode(blob, df16HeaderBases(t, blob, c.bases)); err != nil || !bytes.Equal(got, c.target) {
				t.Fatalf("%s/%s: decode: %v", c.name, on, err)
			}
		}
	}
	// the modes this must cover: plain, DEFLATE, residual and primed frames
	for _, m := range []byte{xdModeDeflate, xdModeResid | xdModeSplit | xdModeShift | xdModeDeflate} {
		if modes[m] == 0 {
			t.Fatalf("mode %#x never chosen: %v", m, modes)
		}
	}
	dict := 0
	for m, n := range modes {
		if m&xdModeDict != 0 {
			dict += n
		}
	}
	if dict == 0 {
		t.Fatalf("no primed frame: %v", modes)
	}
	t.Logf("frame modes: %v", modes)
}

// TestDF81LeanPayloadAgainstFull: the lean envelope differs from the full search's (every frame also tries
// its version-1 DEFLATE) only in frames where the full search chose that DEFLATE although a residual program
// existed; there the lean frame takes the full search's next best payload. Framing, bases and every other
// frame are byte-identical, and both envelopes decode to the target.
func TestDF81LeanPayloadAgainstFull(t *testing.T) {
	var leanBytes, fullBytes, changed, frames int
	for _, c := range df81Cases() {
		ops := df16Match(t, c.bases, c.target)
		sum := sha256.Sum256(c.target)
		for on, o := range df81Opts() {
			full := o
			full.full = true
			lb, lr, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, o)
			mustOKTB(t, err)
			fb, fr, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, full)
			mustOKTB(t, err)
			if !slices.Equal(lr, fr) {
				t.Fatalf("%s/%s: base lists differ", c.name, on)
			}
			for _, b := range [][]byte{lb, fb} {
				if got, err := df16EngineDecode(b, df16HeaderBases(t, b, c.bases)); err != nil || !bytes.Equal(got, c.target) {
					t.Fatalf("%s/%s: decode: %v", c.name, on, err)
				}
			}
			leanBytes, fullBytes = leanBytes+len(lb), fullBytes+len(fb)
			lh, _, err := xdParseHeader(lb)
			mustOKTB(t, err)
			fh, _, err := xdParseHeader(fb)
			mustOKTB(t, err)
			if o.altSpan > 0 && len(lh.frames) != len(fh.frames) {
				continue // the two searches may keep different framings; both decode (above)
			}
			if len(lh.frames) != len(fh.frames) {
				t.Fatalf("%s/%s: framing differs", c.name, on)
			}
			for i := range lh.frames {
				frames++
				lf, ff := lh.frames[i], fh.frames[i]
				if lf.tpos != ff.tpos || lf.span != ff.span {
					t.Fatalf("%s/%s: frame %d spans differ", c.name, on, i)
				}
				lp, fp := lb[lf.poff:lf.poff+lf.plen], fb[ff.poff:ff.poff+ff.plen]
				if lf.mode == ff.mode && bytes.Equal(lp, fp) {
					continue
				}
				changed++
				// only a full-search version-1 DEFLATE frame may change, and only to a residual or raw frame no
				// smaller than it
				if ff.mode != xdModeDeflate {
					t.Fatalf("%s/%s: frame %d changed from mode %#x (only a version-1 DEFLATE frame may)", c.name, on, i, ff.mode)
				}
				if lf.mode&xdModeResid == 0 && lf.mode != 0 && lf.mode&xdModeDict == 0 {
					t.Fatalf("%s/%s: frame %d took mode %#x", c.name, on, i, lf.mode)
				}
				if len(lp) < len(fp) {
					t.Fatalf("%s/%s: frame %d: lean payload %d < full %d", c.name, on, i, len(lp), len(fp))
				}
			}
		}
	}
	t.Logf("frames %d, changed %d; lean %d bytes vs full %d (%+.3f%%)", frames, changed, leanBytes, fullBytes, 100*float64(leanBytes-fullBytes)/float64(fullBytes))
}

// TestDF81LeanDeterministic: the lean encoder, like the full one, is a function of its inputs.
func TestDF81LeanDeterministic(t *testing.T) {
	for _, c := range df81Cases()[:2] {
		ops := df16Match(t, c.bases, c.target)
		sum := sha256.Sum256(c.target)
		o := df81Opts()["default"]
		a, _, err := xdEncodeOpsPol(df16Srcs(c.bases), ops, c.target, sum, o)
		mustOKTB(t, err)
		for range 3 {
			b, _, err := xdEncodeOpsPol(df16Srcs(c.bases), slices.Clone(ops), slices.Clone(c.target), sum, o)
			mustOKTB(t, err)
			if !bytes.Equal(a, b) {
				t.Fatalf("%s: envelope not deterministic", c.name)
			}
		}
	}
}
