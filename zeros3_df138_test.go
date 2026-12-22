package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"
)

// jhTestBlock builds a history of n versions with random small edits and its block over the first version.
func jhTestBlock(t testing.TB, seed uint64, n int) (vs [][]byte, blob []byte) {
	r := rand.New(rand.NewPCG(seed, 138))
	word := func() []byte { return []byte(fmt.Sprintf("%x ", r.Uint64()>>uint(r.IntN(50)))) }
	var v []byte
	for len(v) < 200<<10 {
		v = append(v, word()...)
	}
	vs = append(vs, v)
	var ms []jhEdit
	for i := 1; i < n; i++ {
		p := r.IntN(len(vs))
		w := bytes.Clone(vs[p])
		for range 1 + r.IntN(12) {
			at, cut := r.IntN(len(w)), r.IntN(200)
			var ins []byte
			for range r.IntN(20) {
				ins = append(ins, word()...)
			}
			w = append(append(bytes.Clone(w[:at]), ins...), w[min(at+cut, len(w)):]...)
		}
		x, err := dwDcoreBuildIndex([][]byte{vs[p]}, dwDcoreLocalParams([]int{rgDefaultLocality}))
		if err != nil {
			t.Fatal(err)
		}
		vs = append(vs, w)
		ms = append(ms, jhEdit{sha256.Sum256(w), int64(len(w)), p, x.MatchLocal(w, rgDefaultLocality)})
	}
	return vs, jhEncode([]xdBaseRef{{sha256.Sum256(v), int64(len(v))}}, ms)
}

func jhBytes(h *jhBlock, i int, base []byte, span int64) ([]byte, error) {
	if _, err := h.path(i); err != nil {
		return nil, err
	}
	var out []byte
	for a := int64(0); a < h.m[i].size; a += span {
		p, err := h.frame(i, a, min(a+span, h.m[i].size), 0)
		if err != nil {
			return nil, err
		}
		for k := range p.rel {
			tp, n, b, off, data := p.op(k)
			if tp != int64(len(out)) {
				return nil, fmt.Errorf("op at %d, output at %d", tp, len(out))
			}
			if b < 0 {
				out = append(out, data...)
			} else {
				out = append(out, base[off:off+n]...)
			}
		}
	}
	return out, nil
}

func TestDF138BlockRoundTrip(t *testing.T) {
	for seed := range uint64(6) {
		vs, blob := jhTestBlock(t, seed, 30)
		h, err := jhOpen(blob)
		mustOK(t, err)
		for i, v := range vs[1:] {
			k := h.find(sha256.Sum256(v), int64(len(v)))
			if k != i {
				t.Fatal("member", i, "found at", k)
			}
			for _, span := range []int64{jhFrameSpan, 4097} {
				got, err := jhBytes(h, k, vs[0], span)
				mustOK(t, err)
				if !bytes.Equal(got, v) {
					t.Fatalf("seed %d member %d differs", seed, i)
				}
			}
		}
	}
}

func FuzzDF138Block(f *testing.F) {
	_, blob := jhTestBlock(f, 1, 5)
	f.Add(blob)
	_, blob = jhTestBlock(f, 2, 12)
	f.Add(blob)
	f.Fuzz(func(t *testing.T, b []byte) {
		t0 := time.Now()
		defer func() {
			if d := time.Since(t0); d > 5*time.Second {
				t.Fatal("too slow", d)
			}
		}()
		h, err := jhOpen(b)
		if err != nil {
			return
		}
		for i := range h.m {
			if _, err := h.path(i); err != nil {
				continue
			}
			for a := int64(0); a < min(h.m[i].size, 4*jhFrameSpan); a += jhFrameSpan {
				p, err := h.frame(i, a, min(a+jhFrameSpan, h.m[i].size), 0)
				if err != nil {
					continue
				}
				var n int64
				for k := range p.rel {
					_, m, base, off, data := p.op(k)
					n += m
					if m <= 0 || base < 0 && int64(len(data)) != m || base >= 0 && (off < 0 || off+m > h.bases[h.pathBase(i)].Size) {
						t.Fatal("operation out of bounds")
					}
				}
				if n != p.span {
					t.Fatal("frame not covered")
				}
			}
		}
	})
}

