package main

import (
	"math"
	"strings"
	"testing"
)

func rvaDiff119(f *repCLFile, off int64) uint32 {
	for i := range f.Secs {
		s := &f.Secs[i]
		d := uint64(off) - uint64(s.RawOff)
		if d < uint64(s.RawSize) {
			return uint32(d) + s.RVA
		}
	}
	return 0
}
func rvaIndex119(f *repCLFile, off int64) uint32 {
	for i := range f.Secs {
		s := &f.Secs[i]
		a := int64(s.RawOff)
		n := int64(s.RawSize)
		if off >= a && off-a < n {
			return uint32(off-a) + s.RVA
		}
	}
	return 0
}
func TestMA119RVA(t *testing.T) {
	fs := map[string]*repCLFile{}
	for _, a := range assets116(t) {
		fs[a.name] = a.f
	}
	var n int
	bins := map[int]int{}
	for _, x := range load119(t) {
		f := fs[x.File]
		if f == nil {
			t.Fatal(x.File)
		}
		for _, o := range x.RVAs {
			want := repCLoffToRVA(f, o)
			if rvaDiff119(f, o) != want || rvaIndex119(f, o) != want {
				t.Fatal(x.File, o, want)
			}
			n++
			k := -1
			for i, s := range f.Secs {
				if uint64(o)-uint64(s.RawOff) < uint64(s.RawSize) {
					k = i
					break
				}
			}
			bins[k]++
		}
	}
	edges := []int64{math.MinInt64, math.MinInt64 + 1, -5, -1, 0, 1, 2, 3, 27, 28, math.MaxInt32, math.MaxUint32 - 1, math.MaxUint32, math.MaxUint32 + 1, 2*math.MaxUint32 - 1, 2 * math.MaxUint32, math.MaxInt64}
	f := &repCLFile{Secs: []repPESection{{RawOff: math.MaxUint32, RawSize: math.MaxUint32, RVA: math.MaxUint32}, {RawOff: 2, RawSize: 26, RVA: 123}, {RawOff: 3, RawSize: 25, RVA: 4}, {RawOff: 0, RawSize: 0, RVA: 90}}}
	for _, o := range edges {
		if a, c, d := repCLoffToRVA(f, o), rvaDiff119(f, o), rvaIndex119(f, o); a != c || a != d {
			t.Fatal(o, a, c, d)
		}
	}
	t.Logf("RVA119\t%d\t%v", n, bins)
}
func BenchmarkMA119RVA(b *testing.B) {
	xs := load119(b)
	fs := map[string]*repCLFile{}
	for _, a := range assets116(b) {
		fs[a.name] = a.f
	}
	for _, x := range xs {
		if !strings.Contains(x.File, "4.14.0") && !strings.Contains(x.File, "13.0.4") {
			continue
		}
		f := fs[x.File]
		if f == nil {
			b.Fatal(x.File)
		}
		for _, q := range []struct {
			k  string
			fn func(*repCLFile, int64) uint32
		}{{"stock", repCLoffToRVA}, {"unsigned-width", rvaDiff119}, {"indexed", rvaIndex119}} {
			b.Run(x.File+"/"+q.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					cum := 0
					for _, o := range x.RVAs {
						cum += int(q.fn(f, o))
					}
					n119 = cum
				}
			})
		}
	}
}
