package main

// F7-C: residual copies (XD v3) -- served ranged execution versus whole reconstruction versus an
// independent reference decoder (df25RefDecode, which shares no parsing code with the engine).
//
// The proof that admits a delta record reconstructs it whole; served reads execute frame programs over
// arbitrary sub-ranges (authExecState.exec). If the two could disagree on a program that decodes whole
// to the right digest, a proven record could serve wrong bytes on range reads. The property test checks
// honest multi-base residual envelopes; the fuzz target checks adversarial envelopes over fixed bases:
// whenever the engine accepts a frame, its ranged output must equal its whole output and the reference.

import (
	"bytes"
	"math/rand/v2"
	"slices"
	"testing"
)

// f7Whole decodes every frame of blob through the engine with off = frame start (the proof's shape).
func f7Whole(blob []byte, bases [][]byte) ([]byte, bool) {
	h, more, err := xdParseHeader(blob)
	if err != nil || more || h.size > 4<<20 || len(h.bases) != len(bases) {
		return nil, false
	}
	for i, b := range h.bases {
		if b.Size != int64(len(bases[i])) {
			return nil, false
		}
	}
	out := make([]byte, h.size)
	var bs []authBody
	for _, b := range bases {
		bs = append(bs, df25Mem(b))
	}
	var x authExecState
	for i, f := range h.frames {
		if f.poff+f.plen > int64(len(blob)) {
			return nil, false
		}
		ops, err := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
		if err != nil {
			return nil, false
		}
		if k, err := x.exec(ops, bs, out[f.tpos:f.tpos+f.span], f.tpos); err != nil || int64(k) != f.span {
			return nil, false
		}
	}
	return out, true
}

func TestF7ResidualRangedDifferential(t *testing.T) {
	cases := 0
	for seed := uint64(1); seed <= 12; seed++ {
		r := rand.New(rand.NewPCG(seed, 77))
		size := 64<<10 + r.IntN(600<<10)
		b1, tgt := df25Reloc(seed, size)
		older, b2, _ := df16History(seed, size/2)
		// a target that needs both bases: the relocated code, then an edited copy of the text history
		target := slices.Concat(tgt[:len(tgt)/2], b2[:len(b2)/2], older[len(older)/3:])
		bases := [][]byte{b1, b2, older}
		blob := df25Encode(t, bases, target, true)
		hb := df16HeaderBases(t, blob, bases)
		ref, err := df25RefDecode(blob, hb)
		if err != nil || !bytes.Equal(ref, target) {
			t.Fatalf("seed %d: reference decode: %v", seed, err)
		}
		whole, ok := f7Whole(blob, hb)
		if !ok || !bytes.Equal(whole, target) {
			t.Fatalf("seed %d: whole engine decode differs", seed)
		}
		for k := 0; k < 400; k++ {
			a := r.Int64N(int64(len(target)))
			n := min(int64(len(target))-a, 1+r.Int64N(int64([]int{1, 9, 300, 5000, 70000}[k%5])))
			part, err := df25EngineRead(blob, hb, a, n)
			if err != nil || !bytes.Equal(part, target[a:a+n]) {
				t.Fatalf("seed %d range [%d,+%d): %v", seed, a, n, err)
			}
			cases++
		}
	}
	t.Logf("F7JSON {\"test\":\"F7ResidualRangedDifferential\",\"seeds\":12,\"ranges\":%d,\"result\":\"equal\"}", cases)
}

func FuzzF7ResidualRanged(f *testing.F) {
	b1, tgt := df25Reloc(31, 24<<10)
	older, b2, _ := df16History(31, 16<<10)
	target := slices.Concat(tgt[:12<<10], b2[:6<<10], older[3<<10:])
	bases := [][]byte{b1, b2, older}
	blob := df25Encode(f, bases, target, true)
	hb := df16HeaderBases(f, blob, bases)
	f.Add(blob, uint32(100), uint32(5000))
	f.Fuzz(func(t *testing.T, b []byte, a0, n0 uint32) {
		whole, ok := f7Whole(b, hb)
		if !ok || len(whole) == 0 {
			return
		}
		ref, err := df25RefDecode(b, hb)
		if err == nil && !bytes.Equal(ref, whole) {
			// the reference is lenient (no bounds checks) only where the engine rejects; an envelope both
			// accept must decode identically
			t.Fatalf("engine and reference disagree on an accepted envelope")
		}
		a := int64(a0) % int64(len(whole))
		n := 1 + int64(n0)%int64(len(whole)-int(a))
		part, err := df25EngineRead(b, hb, a, n)
		if err != nil {
			t.Fatalf("whole decode accepted, range [%d,+%d) failed: %v", a, n, err)
		}
		if !bytes.Equal(part, whole[a:a+n]) {
			t.Fatalf("range [%d,+%d) differs from the whole decode", a, n)
		}
	})
}
