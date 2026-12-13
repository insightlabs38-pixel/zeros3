package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

func ma2730Fixture(t testing.TB, n int) (string, []packEntry, []compactCandidate) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	b, e := s.newPackBuilder(tierHot, nil, n)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	r := rand.New(rand.NewSource(2730))
	var temp [177]byte
	v := make([]compactCandidate, 0, n)
	for i := 0; i < n; i++ {
		a := temp[:100+i%77]
		if _, e = r.Read(a); e != nil {
			t.Fatal(e)
		}
		k := sha256.Sum256(a)
		b.Add(k, a)
		v = append(v, compactCandidate{sum: k, size: int64(len(a))})
	}
	p, en, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPackExact(tierHot, p, en, &b.sum)
	if e != nil {
		t.Fatal(e)
	}
	return info.path, en, v
}

func ma2730Shape(rows []packEntry, want []compactCandidate) bool {
	if len(rows) != len(want) {
		return false
	}
	for i, e := range rows {
		if !repackEntryMatchesCandidate(e, want[i]) {
			return false
		}
	}
	return true
}

func TestMA2730CachedIndexShapeExact(t *testing.T) {
	p, rows, w := ma2730Fixture(t, 514)
	_, loaded, e := loadPackFile(p)
	mustOK(t, e)
	if len(rows) != len(loaded) || !ma2730Shape(rows, w) || !ma2730Shape(loaded, w) {
		t.Fatal("wrong physical entries")
	}
	w[77].size++
	if ma2730Shape(rows, w) || ma2730Shape(loaded, w) {
		t.Fatal("wrong logical size accepted")
	}
	w[77].size--
	w[10], w[11] = w[11], w[10]
	if ma2730Shape(rows, w) || ma2730Shape(loaded, w) {
		t.Fatal("wrong record order accepted")
	}
}

func BenchmarkMA2730RepackShapePreflight(b *testing.B) {
	for _, n := range []int{512, 8192, 32768} {
		p, cached, v := ma2730Fixture(b, n)
		for _, again := range []bool{true, false} {
			b.Run(fmt.Sprintf("%d/reload_%v", n, again), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					en := cached
					if again {
						var e error
						_, en, e = loadPackFile(p)
						if e != nil {
							b.Fatal(e)
						}
					}
					if !ma2730Shape(en, v) {
						b.Fatal("bad shape")
					}
				}
			})
		}
	}
}
