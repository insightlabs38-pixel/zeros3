package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

func lr47ReadPanel(t testing.TB, part string) []lr47Dual {
	t.Helper()
	f, e := os.ReadFile(os.Getenv("LR47_CONFIG"))
	if e != nil {
		t.Fatal(e)
	}
	var s lr47Spec
	if e = json.Unmarshal(f, &s); e != nil {
		t.Fatal(e)
	}
	var all []lr47Dual
	for _, x := range s.Comparisons {
		if (part == "fit" && !x.Fit) || (part == "large" && s.Models[x.A].Family != "olmo2") {
			continue
		}
		all = append(all, lr47Read(t, os.Getenv("LR47_CORPUS"), s, x.A, x.B, x.Cohort, part)...)
	}
	return all
}

func lr47RowBasis(p lr47Dual, how string, prec uint8) *ncNumcoreParams {
	b, t := ncNumcoreBase{DT: p.d, Data: p.l}, ncNumcoreBase{DT: p.d, Data: p.r}
	x, y := make([]float64, p.m), make([]float64, p.n)
	delta := func(i int) float64 {
		a := t.at(i) - b.at(i)
		if !ncNumcoreFinite(a) {
			return 0
		}
		return a
	}
	switch how {
	case "row-mean":
		for i := range x {
			for j := range y {
				x[i] += delta(i*p.n + j)
			}
			x[i] /= float64(p.n)
		}
		for j := range y {
			y[j] = 1
		}
	case "col-mean":
		for i := range x {
			x[i] = 1
			for j := range y {
				y[j] += delta(i*p.n + j)
			}
		}
		for j := range y {
			y[j] /= float64(p.m)
		}
	default:
		// Cheap deterministic basis: use the strongest member of a
		// frozen 16-row scout panel, then least-squares project each row.
		best, row := 0.0, 0
		for k := range 16 {
			i := k * (p.m - 1) / 15
			e2 := 0.0
			for j := 0; j < p.n; j++ {
				a := delta(i*p.n + j)
				e2 += a * a
			}
			if e2 > best {
				best = e2
				row = i
			}
		}
		if best != 0 {
			norm := math.Sqrt(best)
			for j := range y {
				y[j] = delta(row*p.n+j) / norm
			}
			for i := range x {
				for j, v := range y {
					x[i] += delta(i*p.n+j) * v
				}
			}
		}
	}
	z := &ncNumcoreParams{Kind: ncNumcoreKLow, Res: ncNumcoreRKey, NB: 1, Rank: 1, Prec: prec, Coef: make([]float32, p.m+p.n)}
	for i, v := range x {
		z.Coef[i] = ncNumcore_roundCoef(v, prec)
	}
	for j, v := range y {
		z.Coef[p.m+j] = ncNumcore_roundCoef(v, prec)
	}
	return z
}

func lr47PriceSample(t testing.TB, p lr47Dual, win int64, params *ncNumcoreParams) (ev, baseline, conservative int64, delta []int64) {
	t.Helper()
	l := lr47Layout(p)
	base := ncNumcoreRawSource{R: bytes.NewReader(p.l), L: l}
	ctx := context.Background()
	e := &ncNumcore_encoder{ctx: ctx, o: ncNumcoreEncOpts{Window: win}}
	td := &ncNumcoreTDir{DT: p.d, Len: int64(len(p.r)), Cols: int64(p.n), Win: win, Ref: &ncNumcoreRef{Slot: 0, TIdx: 0}}
	n, ok := ncNumcore_numWindows(int64(len(p.r)), win, p.d.Width())
	if !ok {
		t.Fatal("bad fixture geometry")
	}
	a := &ncNumcore_tplan{win: win, ref: td.Ref, src: base}
	loop := func(model *ncNumcoreParams, i int64, v []byte) int64 {
		z := *td
		z.P = model
		_, b, e := e.codeWindow(&z, a, i, v, true)
		if e != nil {
			t.Fatal(e)
		}
		return int64(len(b))
	}
	var fee int64
	if params != nil {
		fee = int64(len(params.Marshal()))
	}
	var sum, orig int64
	var top int64
	count := min(int64(4), n)
	for i := int64(0); i < count; i++ {
		k := i * (n - 1) / max(1, count-1)
		off, sz := td.winBytes(k)
		data := p.r[off : off+sz]
		before, after := loop(nil, k, data), loop(params, k, data)
		orig += before
		sum += after
		v := before - after
		if i == 0 || v > top {
			top = v
		}
		delta = append(delta, v)
	}
	conservative = (orig-sum-top)*n/max(1, count-1) - fee
	if count < 3 {
		// All measured windows: do not delete part of an exact estimate.
		conservative = (orig-sum)*n/max(1, count) - fee
	}
	return (orig-sum)*n/max(1, count) - fee, orig * n / max(1, count), conservative, delta
}

func TestLR47BlindSampleScreen(t *testing.T) {
	part := os.Getenv("LR47_PART")
	if part == "" {
		part = "validation"
	}
	type trial struct {
		name  string
		coeff *ncNumcoreParams
	}
	for _, p := range lr47ReadPanel(t, part) {
		b := ncNumcoreBase{DT: p.d, Data: p.l}
		sh := []int64{int64(p.m), int64(p.n)}
		opts := []trial{
			{"affine2", ncNumcoreFitAffineRobust(p.d, sh, ncNumcoreGTensor, 0, 2, b, p.r)},
			{"rank1-p2", ncNumcoreLowRankFit(p.d, sh, 1, 2, b, p.r, 2, 1)},
			{"row-mean", lr47RowBasis(p, "row-mean", 2)},
			{"col-mean", lr47RowBasis(p, "col-mean", 2)},
			{"scout-basis", lr47RowBasis(p, "scout", 2)},
		}
		for _, win := range []int64{8192, 32768} {
			orig := lr47Encode(t, p, win, "forced", nil)
			stock := lr47Encode(t, p, win, "native", nil)
			for _, z := range opts {
				ev, base, conservative, deltas := lr47PriceSample(t, p, win, z.coeff)
				a := lr47Encode(t, p, win, "forced", z.coeff)
				// Predeclared: demand at least 256 B and 1% over the
				// plain known-base sample. Do not look at full result
				// when recording the decision, only when evaluating it.
				pick := ev >= max(int64(256), base/100)
				pickRobust := conservative >= max(int64(256), base/100)
				fmt.Printf("lr47-screen family=%s cohort=%s role=%s part=%s win=%d mode=%s sample_count=%d gain_est=%d admitted=%v conservative=%d robust=%v deltas=%v bytes=%d baseline=%d stock=%d factor=%d gain=%d sha=%x\n",
					p.family, p.cohort, p.role, part, win, z.name, len(deltas), ev, pick, conservative, pickRobust, deltas, a.bytes, orig.bytes, stock.bytes, a.factor, orig.bytes-a.bytes, a.sha)
			}
		}
	}
}
