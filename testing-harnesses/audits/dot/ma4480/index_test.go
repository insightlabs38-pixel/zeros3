package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
	"time"
)

func ma4480Corpus(n, rows int, variant int) (*repPQFile, []repPQSpan) {
	f := &repPQFile{}
	var sp []repPQSpan
	const gap = 128 << 10
	for j := 0; j < n; j++ {
		sp = append(sp, repPQSpan{Off: int64(j+1) * gap * 2, Len: gap, Kind: repPQSpanGap})
	}
	for q := 0; q < rows; q++ {
		rg := repPQRowGroup{Chunks: make([]repPQChunk, 128)}
		for j := range rg.Chunks {
			idx := q*128 + j
			if n == 0 || idx >= n*4 {
				continue
			}
			g, x := idx/4, idx%4
			rg.Chunks[j].Bloom = [2]int64{sp[g].Off + int64(x)*(gap/4), gap / 4}
		}
		f.RowGroups = append(f.RowGroups, rg)
	}
	if variant != 0 && n >= 4 {
		r := rand.New(rand.NewSource(int64(variant)))
		for j := 0; j < 128; j++ {
			g := r.Intn(n)
			o := sp[g].Off + int64(r.Intn(2*gap)-gap/2)
			if j&1 == 0 {
				o = sp[g].Off
			}
			z := int64(r.Intn(gap) + 1)
			i := r.Intn(len(f.RowGroups))
			k := r.Intn(128)
			f.RowGroups[i].Chunks[k].Bloom = [2]int64{o, z}
		}
	}
	return f, sp
}
func ma4480Compare(t *testing.T, f *repPQFile, sp []repPQSpan) {
	t.Helper()
	a := repPQencoder{f: f}
	b := repPQencoder{f: f, bloomGaps: repPQIndexBloomGaps(f, sp)}
	for i, g := range sp {
		if x, y := a.repPQBloomGapCuts(g), b.repPQBloomCutsFor(g); !slices.Equal(x, y) {
			t.Fatalf("gap %d at %+v: stock=%v indexed=%v", i, g, x, y)
		}
	}
}
func TestMA4480GapDispatchParity(t *testing.T) {
	for _, n := range []int{0, 1, 2, 32, 800} {
		f, s := ma4480Corpus(n, 64, 0)
		ma4480Compare(t, f, s)
	}
	for i := 1; i <= 128; i++ {
		f, s := ma4480Corpus(19, 2, i)
		ma4480Compare(t, f, s)
	}
	f, s := ma4480Corpus(4, 2, 0)
	for i := 16; i < 150; i++ {
		f.RowGroups[i/128].Chunks[i%128].Bloom = [2]int64{s[0].Off, 4}
	}
	ma4480Compare(t, f, s)
	f2, s2 := ma4480Corpus(64, 2, 0)
	for j := range s2 {
		if j%2 == 0 {
			s2[j].Len = 64 << 10
		}
	}
	a := repPQencoder{f: f2, bloomGaps: repPQIndexBloomGaps(f2, s2)}
	for _, g := range s2 {
		if !repPQBloomGapEligible(g) && a.bloomGaps[g.Off].regions != nil {
			t.Fatal("ineligible", g)
		}
	}
	t.Log("MA4480 exact parity randomized, empty, singleton, capped, duplicate, overlap and excluded-gap controls")
}
func TestMA4480ManyGapCPU(t *testing.T) {
	for _, n := range []int{1, 32, 256, 1024} {
		f, sp := ma4480Corpus(n, 512, 0)
		for round := 0; round < 5; round++ {
			var out [2]time.Duration
			for _, arm := range []int{round % 2, 1 - round%2} {
				start := time.Now()
				e := repPQencoder{f: f}
				if arm == 1 {
					e.bloomGaps = repPQIndexBloomGaps(f, sp)
				}
				total := 0
				for _, g := range sp {
					total += len(e.repPQBloomCutsFor(g))
				}
				out[arm] = time.Since(start)
				if total != n*5 {
					t.Fatal("unexpected cuts", n, total)
				}
			}
			t.Logf("MA4480 gaps=%d cols=65536 round=%d scan_ns=%d indexed_ns=%d", n, round, out[0].Nanoseconds(), out[1].Nanoseconds())
		}
	}
}
func Example_repPQBloomGapEligible() {
	fmt.Println(repPQBloomGapEligible(repPQSpan{Kind: repPQSpanGap, Len: 65 << 10}))
	// Output: true
}
