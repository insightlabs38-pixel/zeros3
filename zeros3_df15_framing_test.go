//go:build df15framing

// Research record of DF15's rejected program-budget framing rule, not a maintained tag lane: it needs
// testing-harnesses/deep-frontier/DF15/framing.patch, which applies only to the DF15 engine (1caddef), never to a
// later zeros3.go (DF39 checked: "git apply --check" fails at the DF38 engine). Build it there to reproduce DF15.

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// df15JSONHistory builds compressible records with sparse small edits, the
// shape for which frame size changes the DEFLATE context of the program.
func df15JSONHistory(seed uint64, n int) (base, target []byte) {
	r := rand.New(rand.NewPCG(seed, 15))
	var b bytes.Buffer
	for i := 0; b.Len() < n; i++ {
		fmt.Fprintf(&b, `{"id":%d,"name":"feature_%d","support":{"chrome":"%d","firefox":"%d"},"flag":%t},`, i, r.IntN(5000), r.IntN(120), r.IntN(120), r.IntN(2) == 0)
	}
	base = b.Bytes()
	target = slices.Clone(base)
	for k := 0; k < len(target)/700; k++ {
		at := r.IntN(len(target) - 8)
		target[at] = '0' + byte(r.IntN(10))
	}
	target = slices.Concat(target[:len(target)/2], []byte(`{"id":-1,"inserted":true},`), target[len(target)/2:])
	return base, target
}

func df15FramePrograms(t testing.TB, blob []byte) []int64 {
	h, more, err := xdParseHeader(blob)
	if err != nil || more {
		t.Fatal("unparseable envelope")
	}
	var progs []int64
	for i, f := range h.frames {
		ops, err := xdDecodeFrame(&h, i, blob[f.poff:f.poff+f.plen])
		if err != nil {
			t.Fatal(err)
		}
		progs = append(progs, int64(len(df15Prog(ops))))
	}
	return progs
}

func TestDF15FrameProgramEnvelope(t *testing.T) {
	base, target := df15JSONHistory(1, 3<<20)
	x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	mustOK(t, err)
	ops := xdFromDw(x.Match(target))
	src := []xdSrc{{sha256.Sum256(base), base}}
	plain, _, err := xdEncodeOpsSum(src, ops, target, sha256.Sum256(target), 128<<10)
	mustOK(t, err)
	zero, _, err := xdEncodeOpsFramed(src, ops, target, sha256.Sum256(target), 128<<10, 0)
	mustOK(t, err)
	if !bytes.Equal(plain, zero) {
		t.Fatal("a zero program budget changed the span-only envelope")
	}
	sizes := map[int64]int{}
	for _, budget := range []int64{4 << 10, 16 << 10, 64 << 10} {
		blob, _, err := xdEncodeOpsFramed(src, ops, target, sha256.Sum256(target), 4<<20, budget)
		mustOK(t, err)
		got, err := xdApplyForTest(blob, base)
		if err != nil || !bytes.Equal(got, target) {
			t.Fatalf("budget %d: inexact envelope: %v", budget, err)
		}
		for i, p := range df15FramePrograms(t, blob) {
			// One copy or one literal header may straddle the budget.
			if p > budget+24 {
				t.Fatalf("budget %d: frame %d program %d", budget, i, p)
			}
		}
		sizes[budget] = len(blob)
	}
	if !(sizes[64<<10] < len(plain) && sizes[64<<10] < sizes[4<<10]) {
		t.Fatalf("program-budget frames did not keep context: %v vs span-only %d", sizes, len(plain))
	}
	t.Logf("span-only %d B, program budgets %v", len(plain), sizes)
}

func TestDF15FrameProgramPolicyNorm(t *testing.T) {
	if p := (AuthPolicy{}).norm(); p.FrameProgram != 0 || p.FrameSpan != 128<<10 {
		t.Fatalf("default framing changed: %+v", p.FrameSpan)
	}
	if p := (AuthPolicy{FrameProgram: 64 << 10}).norm(); p.FrameSpan != 4<<20 || p.FrameProgram != 64<<10 {
		t.Fatal("program framing did not widen the span cap")
	}
	if p := (AuthPolicy{FrameProgram: 1, FrameSpan: 256 << 10}).norm(); p.FrameSpan != 256<<10 || p.FrameProgram != 4<<10 {
		t.Fatal("explicit span or minimum program budget not honored")
	}
	if p := (AuthPolicy{FrameProgram: -5}).norm(); p.FrameProgram != 0 {
		t.Fatal("negative budget not disabled")
	}
}

// The native optimizer publishes program-budget envelopes that read back
// exactly (whole and ranges), survive reopen and pass verification.
func TestDF15FrameProgramNative(t *testing.T) {
	base, target := df15JSONHistory(2, 2<<20)
	run := func(budget int64) (int64, int64) {
		l := newAuthLab(t)
		l.put("0/data.json", base)
		l.put("1/data.json", target)
		rep := l.optimize(OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 1, AllowDelta: true, FrameProgram: budget},
			Profile: "archive", Locality: []int{0}})
		if rep.Failed != 0 || rep.Applied == 0 {
			t.Fatalf("budget %d: nothing applied: %+v", budget, rep.Changes)
		}
		l.reclaim()
		l.close()
		l.open()
		l.exact("program-budget delta after reopen")
		l.verifyOK("program-budget delta")
		rec, err := l.s.authLoad(sha256.Sum256(target))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormDelta {
			t.Fatalf("budget %d: target not stored as delta", budget)
		}
		blob, err := l.s.authRecordBlob(rec)
		mustOK(t, err)
		h, _, err := xdParseHeader(blob)
		mustOK(t, err)
		return int64(len(blob)), int64(len(h.frames))
	}
	plainSize, plainFrames := run(0)
	size, frames := run(64 << 10)
	if frames >= plainFrames || size >= plainSize {
		t.Fatalf("program budget: %d B in %d frames, span-only %d B in %d frames", size, frames, plainSize, plainFrames)
	}
}

func FuzzDF15FrameProgram(f *testing.F) {
	f.Add(uint64(1), uint16(4096), uint16(300))
	f.Add(uint64(7), uint16(1), uint16(9000))
	f.Fuzz(func(t *testing.T, seed uint64, budget, edits uint16) {
		r := rand.New(rand.NewPCG(seed, 3))
		base := make([]byte, 64<<10)
		for i := range base {
			base[i] = "abcdefgh{}:,\"0123"[r.IntN(17)]
		}
		target := slices.Clone(base)
		for range int(edits) % 2000 {
			at := r.IntN(len(target))
			target = slices.Insert(target, at, byte(r.IntN(256)))
		}
		x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
		if err != nil {
			t.Skip()
		}
		src := []xdSrc{{sha256.Sum256(base), base}}
		blob, _, err := xdEncodeOpsFramed(src, xdFromDw(x.Match(target)), target, sha256.Sum256(target), int64(r.IntN(1<<20)+1), int64(budget))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := xdApplyForTest(blob, base); err != nil || !bytes.Equal(got, target) {
			t.Fatal("inexact program-budget envelope")
		}
	})
}

// Corrupt or truncated program-budget envelopes never decode to other bytes.
func TestDF15FrameProgramCorruption(t *testing.T) {
	base, target := df15JSONHistory(3, 512<<10)
	x, err := dwDcoreBuildIndex([][]byte{base}, dwDcoreDefaultParams())
	mustOK(t, err)
	blob, _, err := xdEncodeOpsFramed([]xdSrc{{sha256.Sum256(base), base}}, xdFromDw(x.Match(target)), target, sha256.Sum256(target), 4<<20, 8<<10)
	mustOK(t, err)
	r := rand.New(rand.NewPCG(9, 9))
	for trial := range 400 {
		bad := slices.Clone(blob)
		switch trial % 3 {
		case 0:
			bad[r.IntN(len(bad))] ^= byte(1 + r.IntN(255))
		case 1:
			bad = bad[:r.IntN(len(bad))]
		default:
			at := r.IntN(len(bad))
			bad = slices.Insert(bad, at, byte(r.IntN(256)))
		}
		if got, err := xdApplyForTest(bad, base); err == nil && !bytes.Equal(got, target) {
			t.Fatalf("trial %d: corrupt envelope decoded to different bytes", trial)
		}
	}
}

func init() {
	df15FrameProgram = func(p *AuthPolicy, n int64) { p.FrameProgram = n }
}
