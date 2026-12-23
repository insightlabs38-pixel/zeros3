package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"
)

func hsRef(b []byte) xdBaseRef { return xdBaseRef{sha256.Sum256(b), int64(len(b))} }

// hsTestStack is a history in which every version edits the one before it, and the envelope of the last over the first.
func hsTestStack(t testing.TB, seed uint64, n int) (vs [][]byte, segs [][]byte) {
	r := rand.New(rand.NewPCG(seed, 154))
	word := func() []byte { return []byte(fmt.Sprintf("%x ", r.Uint64()>>uint(r.IntN(50)))) }
	var v []byte
	for len(v) < 300<<10 {
		v = append(v, word()...)
	}
	vs = append(vs, v)
	for i := 1; i < n; i++ {
		p := vs[i-1]
		w := bytes.Clone(p)
		for range 1 + r.IntN(12) {
			at := r.IntN(len(w))
			switch r.IntN(4) {
			case 0: // a run moves
				k := min(r.IntN(40<<10), len(w)-at)
				run := bytes.Clone(w[at : at+k])
				w = append(w[:at:at], w[at+k:]...)
				to := r.IntN(len(w))
				w = append(append(w[:to:to], run...), w[to:]...)
			default:
				var ins []byte
				for k := r.IntN(20) * (1 + 200*(r.IntN(8)/7)); k > 0; k-- { // now and then an insertion of several windows
					ins = append(ins, word()...)
				}
				w = append(append(bytes.Clone(w[:at]), ins...), w[min(at+r.IntN(200), len(w)):]...)
			}
		}
		x, err := dwDcoreBuildIndex([][]byte{p}, dwDcoreLocalParams([]int{rgDefaultLocality}))
		if err != nil {
			t.Fatal(err)
		}
		plan := i%2 == 0
		s := hsEncode(hsRef(p), hsRef(w), x.MatchLocal(w, rgDefaultLocality), func(b []byte) (byte, []byte) { return jhPack(b, plan) })
		if s == nil {
			t.Fatal("no segment")
		}
		vs, segs = append(vs, w), append(segs, s)
	}
	return vs, segs
}

func hsBuild(p *xdProg, base, out []byte) ([]byte, error) {
	for k := range p.rel {
		tp, n, b, off, data := p.op(k)
		switch {
		case tp != int64(len(out)):
			return nil, fmt.Errorf("operation at %d, output at %d", tp, len(out))
		case b < 0:
			out = append(out, data...)
		default:
			out = append(out, base[off:off+n]...)
		}
	}
	return out, nil
}

// TestDF154StackRoundTrip: every version is composed exactly from any prefix of a stack at any frame size, a stack composed over one of its
// versions says the same, and the pieces of a segment do not depend on the envelope it is in.
func TestDF154StackRoundTrip(t *testing.T) {
	for seed := range uint64(4) {
		vs, segs := hsTestStack(t, seed, 24)
		full := bytes.Join(segs, nil)
		at := 0
		var ends []int
		for _, s := range segs {
			for _, e := range authPieceEnds(s) {
				ends = append(ends, at+e)
			}
			at += len(s)
		}
		if got := authPieceEnds(full); fmt.Sprint(got) != fmt.Sprint(ends) {
			t.Fatal("pieces of an envelope are not those of its segments")
		}
		for _, k := range []int{1, 2, 11, len(segs)} {
			env := bytes.Join(segs[:k], nil)
			h, err := hsOpenStack(hsBytes(env), int64(len(env)))
			mustOK(t, err)
			for _, span := range []int64{jhFrameSpan, 4097, 1 << 20} {
				var out []byte
				for a := int64(0); a < int64(len(vs[k])); a += span {
					p, err := h.frame(xdFrame{tpos: a, span: min(span, int64(len(vs[k]))-a)})
					mustOK(t, err)
					out, err = hsBuild(p, vs[0], out)
					mustOK(t, err)
				}
				if !bytes.Equal(out, vs[k]) {
					t.Fatalf("seed %d version %d differs", seed, k)
				}
			}
			for _, floor := range []int{0, k / 2} {
				ops, err := h.compose(floor)
				mustOK(t, err)
				var out []byte
				for _, o := range ops {
					if o.Base < 0 {
						out = append(out, o.Lit...)
					} else {
						out = append(out, vs[floor][o.Off:o.Off+o.N]...)
					}
				}
				if !bytes.Equal(out, vs[k]) {
					t.Fatalf("seed %d version %d composed over %d differs", seed, k, floor)
				}
			}
		}
	}
}
