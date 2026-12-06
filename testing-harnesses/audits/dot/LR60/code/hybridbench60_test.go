package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func BenchmarkLR60StickyGroupReplay(b *testing.B) {
	all := lr60Load(b)
	families := [][2]string{{"loop20301-", "loop-"}, {"calendar23-", "calendar24-"}, {"kiss228-", "kiss229-"}}
	c := newPackCompressor()
	for _, k := range families {
		old := lr60ComponentSet(lr60Sources(all, k[0]))
		for _, f := range lr60Sources(all, k[1]) {
			if strings.Contains(f.name, "classes2") {
				continue
			}
			groups := len(f.groups)
			width := len(f.groups[0].rows)
			stock := lr60ColdBaseline(f, c)
			h := lr60Hybridise(f, old, 4)
			views := make([]lr60Packed, len(h.records))
			idx := make([]lr60Addr, groups)
			off := 0
			for i, x := range h.records {
				views[i] = lr60PackBytes(x, c)
				if h.n[i] == 0 {
					idx[off] = lr60Addr{i, -1}
					off++
				} else {
					for j := 0; j < h.n[i]; j++ {
						idx[off] = lr60Addr{i, j}
						off++
					}
				}
			}
			if off != groups {
				b.Fatal("hybrid index size")
			}
			seq := make([]int, 2048)
			rng := rand.New(rand.NewSource(6024))
			for i := range seq {
				seq[i] = rng.Intn(groups)
			}
			for _, use := range []bool{false, true} {
				get := func(i int) ([]byte, error) {
					if !use {
						return lr60Unpack(stock[i])
					}
					pos := idx[i]
					raw, e := lr60Unpack(views[pos.bundle])
					if e != nil || pos.piece == -1 {
						return raw, e
					}
					l, e := lr60BundleDecode(raw, width, true)
					if e != nil {
						return nil, e
					}
					return l[pos.piece], nil
				}
				for _, i := range seq[:96] {
					v, e := get(i)
					if e != nil || !bytes.Equal(v, f.groups[i].raw) {
						b.Fatal(f.name, e)
					}
				}
				b.Run(fmt.Sprintf("%s/shared-aware=%v", f.name, use), func(b *testing.B) {
					b.ReportAllocs()
					i := 0
					for b.Loop() {
						v, e := get(seq[i%len(seq)])
						if e != nil {
							b.Fatal(e)
						}
						lr60Sink = v
						i++
					}
				})
			}
		}
	}
}
