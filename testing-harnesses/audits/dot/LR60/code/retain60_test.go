package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

type lr60Choice struct {
	n                    int
	cdc, split, receipts bool
}

func lr60Retain(p *lr60Price, f lr60File, c lr60Choice) {
	var cs [][]byte
	if c.n == 1 {
		for _, g := range f.groups {
			cs = append(cs, g.raw)
		}
	} else {
		bundles := lr60Bundler(f.groups, c.n, 64<<10, c.cdc, c.split)
		f = lr60BundleFile(f, bundles, c.split)
		for _, s := range bundles {
			cs = append(cs, s.data)
		}
	}
	if c.receipts {
		var proof []byte
		for _, g := range f.groups {
			h := sha256.Sum256(g.raw)
			proof = append(proof, h[:]...)
		}
		id := sha256.Sum256(proof)
		f.meta = append(append([]byte(nil), f.meta...), id[:]...)
		p.blob(proof)
	}
	p.charge(f, cs, nil)
}
func TestLR60AdjacentRetention(t *testing.T) {
	fs := lr60Load(t)
	families := [][3]string{{"Loop", "loop20301-", "loop-"}, {"Calendar", "calendar23-", "calendar24-"}, {"KISS", "kiss228-", "kiss229-"}}
	for _, pair := range families {
		prior, next := []lr60File{}, []lr60File{}
		for _, f := range fs {
			if strings.HasPrefix(f.name, pair[1]) {
				prior = append(prior, f)
			}
			if strings.HasPrefix(f.name, pair[2]) {
				next = append(next, f)
			}
		}
		if len(prior) == 0 || len(next) == 0 {
			t.Fatal("missing adjacent family", pair)
		}
		for _, choice := range []lr60Choice{
			{n: 1}, {n: 2, split: true}, {n: 4, split: true}, {n: 4, cdc: true, split: true}, {n: 8, cdc: true, split: true},
			{n: 4, cdc: true, split: true, receipts: true}, {n: 8, cdc: true, split: true, receipts: true},
		} {
			a, b, both := lr60Pricer(), lr60Pricer(), lr60Pricer()
			for _, f := range prior {
				lr60Retain(a, f, choice)
				lr60Retain(both, f, choice)
			}
			for _, f := range next {
				lr60Retain(b, f, choice)
				lr60Retain(both, f, choice)
			}
			mode := fmt.Sprintf("target=%d/cdc=%v/split=%v/receipts=%v", choice.n, choice.cdc, choice.split, choice.receipts)
			t.Logf("retention\t%s\t%s\t%d\t%d\t%d\t%d\t%d", pair[0], mode, a.total(), b.total(), both.total(), both.total()-b.total(), a.total()+b.total()-both.total())
		}
	}
}
