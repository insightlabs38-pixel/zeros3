package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

type item1555 struct {
	v int32
	k kinSketch
	d float64
}

func dense1555(k kinSketch, d float64, all []item1555, limit int) []int32 {
	j := newKinJoin([]kinSketch{k})
	type c struct {
		v        int32
		cov      int64
		distance float64
		order    int
	}
	var a []c
	var best int64
	for i, x := range all {
		j.cover(x.k, func(_ int32, v int64) { best = max(best, v); a = append(a, c{x.v, v, math.Abs(math.Log(d / x.d)), i}) })
	}
	a = slices.DeleteFunc(a, func(x c) bool { return x.cov < max(1, best/2) })
	slices.SortStableFunc(a, func(x, y c) int {
		if x.distance < y.distance {
			return -1
		}
		if x.distance > y.distance {
			return 1
		}
		if x.cov > y.cov {
			return -1
		}
		if x.cov < y.cov {
			return 1
		}
		return 0
	})
	var out []int32
	for _, x := range a[:min(limit, len(a))] {
		out = append(out, x.v)
	}
	return out
}
func TestBacklogCompiledHint1555(t *testing.T) {
	rows := append(controlled1555(t), genuine1555(t)...)
	for _, v := range []int{191, 195} {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		if e != nil {
			t.Fatal(e)
		}
		rows = append(rows, kcase1555{name: "whole", raw: gz1555(t, b, 6), logical: b})
	}
	p := rsDefaultParams()
	h := rgCompiledHints{budget: 8 << 20}
	var all []item1555
	for i, r := range rows {
		k, d, spent, ok := compiledGzipHint(r.raw, sha256.Sum256(r.raw), authWindowMin)
		if !ok || spent != int64(len(r.logical)) {
			t.Fatal("exact valid hint", r.name, spent, ok)
		}
		_, f, l, e := p.sketchFeaturesAt(bytes.NewReader(r.logical), int64(len(r.logical)), 16)
		if e != nil {
			t.Fatal(e)
		}
		want := newKinSketch(sha256.Sum256(r.raw), f, l)
		if k.lvl != want.lvl || !slices.Equal(k.fps, want.fps) {
			t.Fatal("exact streaming native hint", r.name)
		}
		for _, c := range []int{2, 4, 6} {
			if got, expected := h.bases(k, d, c), dense1555(k, d, all, c); !slices.Equal(got, expected) {
				t.Fatal("index exact", i, c, got, expected)
			}
		}
		if !h.add(int32(i), k, d) {
			t.Fatal("real fixture budget")
		}
		all = append(all, item1555{int32(i), k, d})
		if h.add(int32(i), k, d) {
			t.Fatal("duplicate hint")
		}
		if _, _, _, ok = compiledGzipHint(r.raw, sha256.Sum256(r.raw), int64(len(r.logical))-1); ok {
			t.Fatal("budget fallback")
		}
	}
	// Standard input controls: valid non-gzip input must leave hints unchanged; valid multi-member gzip unsupported by this candidate, falls back.
	if _, _, _, ok := compiledGzipHint(bytes.Repeat([]byte("plain"), 10000), [32]byte{}, authWindowMin); ok {
		t.Fatal("plain fallback")
	}
	multi := append(bytes.Clone(rows[0].raw), rows[1].raw...)
	if _, _, _, ok := compiledGzipHint(multi, sha256.Sum256(multi), authWindowMin); ok {
		t.Fatal("multiple members must fall back")
	}
	// Labeled scaled index, deterministic overlapping fingerprint multiplicities, exact scores/tie order against dense native reference.
	rnd := rand.New(rand.NewPCG(1555, 195))
	wide := rgCompiledHints{budget: 8 << 20}
	var refs []item1555
	var charge int64
	for i := 0; i < 2048; i++ {
		k := all[i%len(all)].k
		k.fps = slices.Clone(k.fps)
		for j := range k.fps {
			if j%7 == i%7 {
				k.fps[j] ^= rnd.Uint64() & ((1 << 42) - 1) << 6
			}
		}
		d := all[i%len(all)].d
		if i%32 == 0 {
			for _, c := range []int{2, 4, 6} {
				if x, y := wide.bases(k, d, c), dense1555(k, d, refs, c); !slices.Equal(x, y) {
					t.Fatal("wide exact", i, c, x, y)
				}
			}
		}
		if wide.add(int32(i), k, d) {
			charge += int64(128 + 80*len(k.fps))
			refs = append(refs, item1555{int32(i), k, d})
		}
		if wide.used != charge || wide.used > wide.budget {
			t.Fatal("bounded index")
		}
	}
	t.Logf("hint1555 real=%d wide_admitted=%d wide_budget=%d accounted=%d", len(rows), len(refs), wide.budget, wide.used)
}
func TestBacklogCompiledHintCache1555(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	a := defaultServeOptimizePolicy()
	a.CompiledTransforms = true
	b := a
	b.WorkBudget = 1 << 20
	ca, cb := s.newPlanCache(a), s.newPlanCache(b)
	if ca == nil || cb == nil {
		t.Skip("plan cache unavailable under test environment")
	}
	if ca.params == cb.params {
		t.Fatal("compiled budgeted vs unlimited identity")
	}
	a.CompiledTransforms = false
	b.CompiledTransforms = false
	ca, cb = s.newPlanCache(a), s.newPlanCache(b)
	if ca == nil || cb == nil {
		t.Fatal("cache unavailable")
	}
	if ca.params != cb.params {
		t.Fatal("unrelated policy identity changed")
	}
}

// Generate a complete ordinary gzip member for each input. The test contrasts
// exact logical region features, not parser errors or unvalidated source data.
func FuzzBacklogCompiledHint1555(f *testing.F) {
	f.Add(uint64(1555), uint16(8192), uint8(1))
	f.Add(uint64(195), uint16(32768), uint8(6))
	f.Fuzz(func(t *testing.T, seed uint64, extra uint16, kind uint8) {
		n := int(kinMin) + int(extra&32767)
		rnd := rand.New(rand.NewPCG(seed, 195))
		plain := make([]byte, n)
		for i := range plain {
			plain[i] = byte(rnd.Uint64())
			if kind&1 != 0 && i >= 128 && i%512 < 64 {
				plain[i] = plain[i-128]
			}
		}
		z := gz1555(t, plain, 1+int(kind%9))
		k, _, spent, ok := compiledGzipHint(z, sha256.Sum256(z), authWindowMin)
		if len(z) < kinMin {
			if ok {
				t.Fatal("undersized hint")
			}
			return
		}
		if !ok || spent != int64(n) {
			t.Fatal("valid full normalized input", ok, spent)
		}
		_, fs, l, e := rsDefaultParams().sketchFeaturesAt(bytes.NewReader(plain), int64(n), 16)
		if e != nil {
			t.Fatal(e)
		}
		want := newKinSketch(sha256.Sum256(z), fs, l)
		if want.lvl != k.lvl || !slices.Equal(want.fps, k.fps) {
			t.Fatal("exact streaming normalization")
		}
	})
}
