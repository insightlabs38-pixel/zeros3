package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type lr60Hybrid struct {
	f       lr60File
	records [][]byte
	n       []int
	raw     bool
	kept    int
}

func lr60Sources(fs []lr60File, prefix string) []lr60File {
	var out []lr60File
	for _, f := range fs {
		if strings.HasPrefix(f.name, prefix) {
			out = append(out, f)
		}
	}
	return out
}
func lr60ComponentSet(fs []lr60File) map[[32]byte]bool {
	a := map[[32]byte]bool{}
	for _, f := range fs {
		for _, g := range f.groups {
			a[sha256.Sum256(g.raw)] = true
		}
	}
	return a
}
func lr60Hybridise(f lr60File, existing map[[32]byte]bool, target int) lr60Hybrid {
	h := lr60Hybrid{f: f}
	n := len(f.groups)
	for i := 0; i < n; {
		raw := f.groups[i].raw
		if existing[sha256.Sum256(raw)] {
			h.records = append(h.records, raw)
			h.n = append(h.n, 0)
			h.kept++
			i++
			continue
		}
		j := i + 1
		for j < n && !existing[sha256.Sum256(f.groups[j].raw)] {
			j++
		}
		bundles := lr60Bundler(f.groups[i:j], target, 64<<10, true, true)
		for _, b := range bundles {
			if b.n == 1 {
				h.records = append(h.records, f.groups[i+b.first].raw)
				h.n = append(h.n, 0)
				continue
			}
			h.records = append(h.records, b.data)
			h.n = append(h.n, b.n)
		}
		i = j
	}
	m := append(bytes.Clone(f.meta), 2)
	m = lr60v(m, len(h.n))
	for _, n := range h.n {
		m = lr60v(m, n)
	}
	h.f.meta = m
	return h
}
func lr60HybridProof(t *testing.T, h lr60Hybrid, original lr60File) {
	var groups [][]byte
	for i, v := range h.records {
		count := h.n[i]
		if count == 0 {
			groups = append(groups, v)
			continue
		}
		out, e := lr60BundleDecode(v, len(original.groups[0].rows), true)
		if e != nil || len(out) != count {
			t.Fatal(original.name, e)
		}
		groups = append(groups, out...)
	}
	if len(groups) != len(original.groups) {
		t.Fatal("count")
	}
	for i, v := range groups {
		if !bytes.Equal(v, original.groups[i].raw) {
			t.Fatal("wire", i)
		}
	}
	out, e := ma100Decode(original.name, original.meta, groups)
	if e != nil {
		t.Fatal(original.name, e)
	}
	want := bytes.TrimSpace(lr60read(t, filepath.Join(os.Getenv("LR60_CORPUS"), original.name, "source.sha")))
	if fmt.Sprintf("%x", sha256.Sum256(out)) != string(want) {
		t.Fatal("native reconstruction", original.name)
	}
}
func TestLR60StickyReuse(t *testing.T) {
	fs := lr60Load(t)
	sets := [][3]string{{"Loop", "loop20301-", "loop-"}, {"Calendar", "calendar23-", "calendar24-"}, {"KISS", "kiss228-", "kiss229-"}}
	for _, f := range sets {
		prior := lr60Sources(fs, f[1])
		next := lr60Sources(fs, f[2])
		oldSet, newSet := lr60ComponentSet(prior), lr60ComponentSet(next)
		for _, budget := range []int{2, 4, 8, 16} {
			for _, offline := range []bool{false, true} {
				a, b, both := lr60Pricer(), lr60Pricer(), lr60Pricer()
				kept, nRecs := 0, 0
				var cold []int
				c := newPackCompressor()
				for _, p := range prior {
					if !offline {
						lr60Retain(a, p, lr60Choice{n: 1})
						lr60Retain(both, p, lr60Choice{n: 1})
					} else {
						h := lr60Hybridise(p, newSet, budget)
						a.charge(h.f, h.records, nil)
						both.charge(h.f, h.records, nil)
						if budget == 4 {
							lr60HybridProof(t, h, p)
						}
					}
				}
				for _, p := range next {
					h := lr60Hybridise(p, oldSet, budget)
					if budget == 4 {
						lr60HybridProof(t, h, p)
					}
					kept += h.kept
					nRecs += len(h.records)
					for i, b := range h.records {
						x := lr60ColdBytes(c, b)
						for range max(1, h.n[i]) {
							cold = append(cold, x)
						}
					}
					b.charge(h.f, h.records, nil)
					both.charge(h.f, h.records, nil)
				}
				sum := 0
				for _, n := range cold {
					sum += n
				}
				slices.Sort(cold)
				t.Logf("hybrid\t%s\ttarget=%d/offline=%v\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", f[0], budget, offline, a.total(), b.total(), both.total(), both.total()-b.total(), both.total()-a.total(), a.total()+b.total()-both.total(), kept, nRecs, sum/len(cold), cold[95*len(cold)/100])
			}
		}
	}
}
