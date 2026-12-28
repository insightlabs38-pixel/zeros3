package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

// Exact unique outer cell IDs along a positive-step selection. For step
// smaller than chunk width no intermediate cell can be skipped; otherwise
// each selected element occupies a distinct cell. Avoid enumerating gaps.
func directCells2842(a *arrayNode, s arraySel, limit int64) ([][]int64, bool) {
	lengths := make([]int64, len(a.shape))
	first := make([]int64, len(a.shape))
	sparse := make([]bool, len(a.shape))
	product := int64(1)
	for i, n := range s.count {
		if n == 0 {
			return nil, true
		}
		first[i] = s.start[i] / a.chunk[i]
		if s.step[i] >= a.chunk[i] {
			lengths[i] = n
			sparse[i] = true
		} else {
			lengths[i] = (s.start[i]+(n-1)*s.step[i])/a.chunk[i] - first[i] + 1
		}
		if lengths[i] > limit/product {
			return nil, false
		}
		product *= lengths[i]
	}
	var out [][]int64
	arrayEach(lengths, func(_ int64, ord []int64) error {
		c := make([]int64, len(ord))
		for i, k := range ord {
			if sparse[i] {
				c[i] = (s.start[i] + k*s.step[i]) / a.chunk[i]
			} else {
				c[i] = first[i] + k
			}
		}
		out = append(out, c)
		return nil
	})
	return out, true
}

func factsDirect2842(s *Store, tree string, gen uint64, region string, limit int64) (facts ArrayNumericFacts, encoded int64, stored int, selected int, ok bool, err error) {
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return
	}
	defer f.close()
	a, err := f.array("")
	if err != nil {
		return
	}
	sel, err := parseArraySel(region, a.shape, true)
	if err != nil {
		return
	}
	cells, ok := directCells2842(a, sel, limit)
	if !ok {
		return
	}
	selected = len(cells)
	total, err := arrayFactsCount(sel.count)
	if err != nil {
		return
	}
	acc, err := newArrayFactsAccum(a.dtype)
	if err != nil {
		return
	}
	var covered uint64
	for _, c := range cells {
		src, e := f.open(a.fileOf(c))
		if e != nil {
			err = e
			return
		}
		if src == nil {
			continue
		}
		origin := arrayOrigin(c, a.chunk)
		_, n, off, step, yes := arrayPart(sel, origin, a.chunk, a.shape)
		if !yes {
			err = fmt.Errorf("direct selected cell not met")
			return
		}
		start := make([]int64, len(origin))
		for i := range start {
			start[i] = origin[i] + off[i]
		}
		b, st, e := f.readSel(a, arraySel{start: start, count: n, step: step})
		if e != nil {
			err = e
			return
		}
		for i := 0; i < len(b); i += a.dtype.size {
			if e := acc.add(arrayFactsBits(b[i:i+a.dtype.size]), 1); e != nil {
				err = e
				return
			}
		}
		covered += uint64(len(b) / a.dtype.size)
		encoded += st.Bytes
		stored++
	}
	if covered > total {
		err = fmt.Errorf("direct duplicate coverage")
		return
	}
	err = acc.add(arrayFactsBits(a.fill), total-covered)
	if err != nil {
		return
	}
	facts = acc.finish()
	return
}

func TestBacklogNativeNarrowArrayFacts2842(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	path := "/workspace/scratch/59970b1bf780/zs-weather2841-fixtures"
	b, e := os.ReadFile("/tmp/zs-resume/studies/2841/out/oracle.json")
	must(e)
	var oracle struct {
		Files          int
		Logical        int64
		ManifestSHA256 string `json:"manifest_sha256"`
		ArraySHA       string `json:"array_sha"`
		Regions        map[string]ArrayNumericFacts
	}
	must(json.Unmarshal(b, &oracle))
	h := sha256.New()
	var count int
	var logical int64
	must(filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(path, p)
		if e != nil {
			return e
		}
		fmt.Fprintf(h, "%s\t%d\t%x\n", filepath.ToSlash(rel), len(b), sha256.Sum256(b))
		count++
		logical += int64(len(b))
		return nil
	}))
	if count != oracle.Files || logical != oracle.Logical || fmt.Sprintf("%x", h.Sum(nil)) != oracle.ManifestSHA256 {
		t.Fatal("actual independent producer exact manifest")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	r, e := s.ArrayImportDir(t.Context(), path, "", "")
	must(e)
	check := func(name string, f ArrayNumericFacts) {
		t.Helper()
		f.Min, f.Max = "", ""
		if !reflect.DeepEqual(f, oracle.Regions[name]) {
			t.Fatalf("%s native=%+v external=%+v", name, f, oracle.Regions[name])
		}
	}
	for _, p := range []struct{ name, region string }{{"one", "1000,12,24"}, {"tiny", "1000:1008,10:15,20:25"}, {"dispersed", "0:2920:1000,0:25:10,0:53:20"}, {"medium", "1000:1064,:,:"}} {
		for i := 0; i < 3; i++ {
			modes := []bool{false, true}
			if i%2 == 1 {
				modes = []bool{true, false}
			}
			for _, direct := range modes {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				var f ArrayNumericFacts
				var encoded int64
				var stored, selected int
				if direct {
					var ok bool
					f, encoded, stored, selected, ok, e = factsDirect2842(s, r.Tree, r.Generation, p.region, 512)
					must(e)
					if !ok {
						t.Fatal("bounded direct did not handle fixture")
					}
				} else {
					x, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", p.region)
					must(e)
					f = *x.ArrayNumericFacts
					encoded = x.EncodedBytes
					stored = int(x.StoredCells)
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&b)
				check(p.name, f)
				t.Logf("%s direct=%t repeat=%d actual selected cells=%d stored=%d values=%d encoded=%d wall=%s alloc=%d", p.name, direct, i, selected, stored, f.Elements, encoded, elapsed, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	all, e := s.ArrayFacts(t.Context(), r.Tree, r.Generation, "", "")
	must(e)
	check("whole", *all.ArrayNumericFacts)
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
