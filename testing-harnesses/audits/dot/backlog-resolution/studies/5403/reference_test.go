package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type page5403 struct {
	Cohort, First, Count, Vertices, Most int
	Root, SHA256                         string
	Raw                                  []byte
}

func TestActualSlabRetention5403(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5403"), "studies/5371/out/ordinal-pages.json.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	var pages []page5403
	if e = json.NewDecoder(g).Decode(&pages); e != nil || len(pages) != 128 {
		t.Fatal("actual pages", len(pages), e)
	}
	for _, slab := range []int{64, 128, 256, 512} {
		var charged, stockCharge, allocBytes, logical int64
		for _, p := range pages {
			sha := sha256.Sum256(p.Raw)
			if hex.EncodeToString(sha[:]) != p.SHA256 {
				t.Fatal("page SHA")
			}
			stock, e := annLinksOf(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most)
			if e != nil {
				t.Fatal(e)
			}
			var groups, allocs []int
			v, e := annLinksOf5403(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most, slab, &groups, &allocs)
			if e != nil || !bytes.Equal(v.encode(uint32(p.First)), stock.encode(uint32(p.First))) {
				t.Fatal("page equivalence", e)
			}
			for _, n := range allocs {
				allocBytes += int64(n) * 4
			}
			for _, r := range stock.links {
				logical += int64(len(r)) * 4
			}
			charged += v.size
			stockCharge += stock.size
			if v.size < stock.size {
				t.Fatal("slack charge")
			}
		}
		t.Logf("slab%d initial logicalAdj%d allocatedAdj%d stockCacheCharge%d exactSlackCharge%d", slab, logical, allocBytes, stockCharge, charged)
		for _, pct := range []int{0, 1, 10, 50, 90, 100} {
			for _, cluster := range []bool{false, true} {
				var oldStock, newStock, oldSlab, newSlab, baseLogical int64
				for i, p := range pages {
					stock, e := annLinksOf(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most)
					if e != nil {
						t.Fatal(e)
					}
					var groups, allocs []int
					v, e := annLinksOf5403(p.Raw, uint32(p.First), p.Count, p.Vertices, p.Most, slab, &groups, &allocs)
					if e != nil {
						t.Fatal(e)
					}
					n := len(stock.links)
					order := make([]int, n)
					for j := range order {
						order[j] = j
					}
					if !cluster {
						rng := rand.New(rand.NewPCG(uint64(i+1), uint64(pct+5403)))
						rng.Shuffle(n, func(a, b int) { order[a], order[b] = order[b], order[a] })
					}
					replace := make([]bool, n)
					for _, j := range order[:min(n, (n*pct+99)/100)] {
						replace[j] = true
					}
					a, b := slices.Clone(stock.links), slices.Clone(v.links)
					kept := make([]bool, len(allocs))
					for j, r := range a {
						baseLogical += int64(len(r)) * 4
						if replace[j] && len(r) > 0 {
							a[j] = slices.Clone(r)
							b[j] = slices.Clone(b[j])
							if !slices.Equal(a[j], b[j]) {
								t.Fatal("copy equality")
							}
							newStock += int64(len(r)) * 4
							newSlab += int64(len(r)) * 4
						} else if len(r) > 0 {
							oldStock += int64(len(r)) * 4
							if groups[j] < 0 {
								t.Fatal("missing group")
							}
							kept[groups[j]] = true
						}
					}
					for g, n := range allocs {
						if kept[g] {
							oldSlab += int64(n) * 4
						}
					}
					for j := range a {
						if !slices.Equal(a[j], b[j]) {
							t.Fatal("successor adjacency")
						}
					}
				}
				t.Logf("slab%d changed%d clustered%t logical%d stock-only-successor%d slab-only-successor%d unmodifiedStock%d retainedSlab%d newStock%d newSlab%d", slab, pct, cluster, baseLogical, oldStock+newStock, oldSlab+newSlab, oldStock, oldSlab, newStock, newSlab)
			}
		}
	}
}
