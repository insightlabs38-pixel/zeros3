package main

import (
	"bytes"
	"slices"
	"testing"
)

func candidateSkewPath(ds []bundleChunkDesc) (bool, int) {
	if len(ds) < 1024 {
		return false, 0
	}
	first := ds[0]
	prev := first
	descents := 0
	sameBucket := 0
	for i := 1; i <= 32; i++ {
		cur := ds[(len(ds)-1)*i/32]
		if cur.sha[0] == first.sha[0] {
			sameBucket++
		}
		if inlinePrefixCmp(prev, cur) > 0 {
			descents++
		}
		prev = cur
	}
	return descents >= 4 && sameBucket < 28, descents
}

func candidateSkew(ds []bundleChunkDesc, compareStock bool) ([]bundleChunkDesc, error) {
	if ok, _ := candidateSkewPath(ds); !ok {
		return planBundleChunks(ds)
	}
	var end, next [256]int
	for _, d := range ds {
		end[d.sha[0]]++
	}
	var n int
	for i, c := range end {
		if c > len(ds)*3/4 {
			return planBundleChunks(ds)
		}
		next[i] = n
		n += c
		end[i] = n
	}
	cmp := inlinePrefixCmp
	if compareStock {
		cmp = func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) }
	}
	start := 0
	for k, stop := range end {
		for i := next[k]; i < stop; {
			dest := ds[i].sha[0]
			if int(dest) == k {
				i++
				next[k] = i
				continue
			}
			at := next[dest]
			ds[at], ds[i] = ds[i], ds[at]
			next[dest]++
		}
		slices.SortFunc(ds[start:stop], cmp)
		start = stop
	}
	return finishCandidate(ds)
}

func skewModes() []struct {
	name string
	fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
} {
	return []struct {
		name string
		fn   func([]bundleChunkDesc) ([]bundleChunkDesc, error)
	}{
		{"stock", planBundleChunks}, {"skew", func(x []bundleChunkDesc) ([]bundleChunkDesc, error) { return candidateSkew(x, false) }},
		{"skew-stockcmp", func(x []bundleChunkDesc) ([]bundleChunkDesc, error) { return candidateSkew(x, true) }},
	}
}
func skewEvidence(t testing.TB) map[string][]bundleChunkDesc {
	d := evidence(t)
	// Historical SHA digests with the same first byte, except a small
	// ordinary mixed subset. Used only as a sorting control.
	x := slices.Clone(d["uniform-unique"])
	for i := range x {
		if i%100 != 0 {
			x[i].sha[0] = 29
		}
	}
	d["99pc-prefix"] = x
	return d
}

func TestMA2702SkewGuardExact(t *testing.T) {
	for name, rows := range skewEvidence(t) {
		want, e := plannedStock(rows)
		if e != nil {
			t.Fatal(e)
		}
		for _, a := range skewModes() {
			got, e := a.fn(slices.Clone(rows))
			if e != nil || !slices.Equal(got, want) {
				t.Fatal(name, a.name, e)
			}
		}
		ok, n := candidateSkewPath(rows)
		t.Logf("MA2702 shape=%s len=%d candidate_path=%v descents=%d", name, len(rows), ok, n)
	}
}
func BenchmarkMA2702SkewSort(b *testing.B) {
	d := skewEvidence(b)
	for _, name := range []string{"real-small", "curl-other", "cmake-other", "already-sorted", "one-swap-99998", "one-digest", "all-equal-prefix", "99pc-prefix", "spread-repeat"} {
		r := d[name]
		for _, v := range skewModes() {
			b.Run(name+"/"+v.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					o, e := v.fn(slices.Clone(r))
					if e != nil {
						b.Fatal(e)
					}
					ma2686Sink = o
				}
			})
		}
	}
}
