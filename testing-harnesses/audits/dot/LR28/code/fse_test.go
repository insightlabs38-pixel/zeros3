package main

import (
	"slices"
	"sort"
	"testing"
)

// Copy only decode definitions: encoding caches must be initialized independently.
func lr28FSECopy(t *repZSfseTable) *repZSfseTable {
	return &repZSfseTable{acc: t.acc, counts: slices.Clone(t.counts), dec: slices.Clone(t.dec)}
}
func lr28FSEReference(t *repZSfseTable) {
	n := len(t.counts)
	t.symOff = make([]int32, n+1)
	for _, d := range t.dec {
		t.symOff[int(d.sym)+1]++
	}
	for i := 0; i < n; i++ {
		t.symOff[i+1] += t.symOff[i]
	}
	t.symList = make([]uint16, len(t.dec))
	fill := make([]int32, n)
	for u, d := range t.dec {
		t.symList[t.symOff[d.sym]+fill[d.sym]] = uint16(u)
		fill[d.sym]++
	}
	t.byBase = slices.Clone(t.symList)
	for k := range t.counts {
		seg := t.byBase[t.symOff[k]:t.symOff[k+1]]
		sort.Slice(seg, func(i, j int) bool { return t.dec[seg[i]].base < t.dec[seg[j]].base })
	}
}
func TestLR28FSE(t *testing.T) {
	probes := []*repZSfseTable{}
	probes = append(probes, repZSpredTables[:]...)
	// An in-memory sort-policy control with repeated baselines and empty
	// symbols. It is not a frame admitted to the decoder.
	for _, n := range []int{1, 4, 19, 127} {
		p := &repZSfseTable{counts: make([]int16, 24)}
		for k := 0; k < n; k++ {
			p.dec = append(p.dec, repZSfseDec{sym: uint8(k % 11), nb: 3, base: uint16((31 * k) % 17)})
		}
		probes = append(probes, p)
	}
	for ix, p := range probes {
		got, want := lr28FSECopy(p), lr28FSECopy(p)
		got.initEnc()
		lr28FSEReference(want)
		if !slices.Equal(got.symOff, want.symOff) || !slices.Equal(got.symList, want.symList) || !slices.Equal(got.byBase, want.byBase) {
			t.Fatalf("table %d changed symbol or tie ordering", ix)
		}
		for sym := range got.counts {
			for next := range got.dec {
				a, b, c, d := got.prev(sym, next)
				e, f, g, h := want.prev(sym, next)
				if a != e || b != f || c != g || d != h {
					t.Fatalf("table %d state %d/%d: mismatch", ix, sym, next)
				}
			}
		}
	}
}
func BenchmarkLR28FSE(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range repZSpredTables {
			// Borrow the immutable decode table: benchmark only the actual cache.
			x := repZSfseTable{acc: p.acc, counts: p.counts, dec: p.dec}
			x.initEnc()
			if len(x.byBase) != len(p.dec) {
				b.Fatal("missing states")
			}
		}
	}
}
