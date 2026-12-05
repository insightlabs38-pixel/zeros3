package main

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

const lrStride = 32

var lrOffsetSink int64
var lrIndexSink lrOffsets

type lrOffsets struct {
	pieces []authPiece
	base   []int64
	small  []uint32
	narrow []uint16
	size   int64
	mode   string
	stride int
}

func lrBuild(p []authPiece, mode string) lrOffsets {
	q := lrOffsets{pieces: p, mode: mode, stride: lrStride}
	switch mode {
	case "stock64", "flat64":
		q.base = make([]int64, len(p))
		for i := range p {
			q.base[i] = q.size
			q.size += p[i].Len
		}
		return q
	case "flat32", "flat16":
		var total int64
		for i := range p {
			total += p[i].Len
		}
		if total > math.MaxUint32 || mode == "flat16" && total > math.MaxUint16 {
			return lrBuild(p, "stock64")
		}
		if mode == "flat16" {
			q.narrow = make([]uint16, len(p))
			for i := range p {
				q.narrow[i] = uint16(q.size)
				q.size += p[i].Len
			}
		} else {
			q.small = make([]uint32, len(p))
			for i := range p {
				q.small[i] = uint32(q.size)
				q.size += p[i].Len
			}
		}
		return q
	case "sample8":
		q.stride = 8
	}
	q.base = make([]int64, (len(p)+q.stride-1)/q.stride)
	if mode == "relative" || mode == "model" {
		q.small = make([]uint32, len(p))
	}
	for i := range p {
		block := i / q.stride
		if i%q.stride == 0 {
			q.base[block] = q.size
		}
		if q.small != nil {
			rel := q.size - q.base[block]
			if rel > math.MaxUint32 {
				// Previously filled checkpoint data remain valid. No partial lower table is read.
				q.small = nil
				q.mode = "sample32"
			} else {
				q.small[i] = uint32(rel)
			}
		}
		q.size += p[i].Len
	}
	return q
}

func lrUpper(k []int64, x int64) int {
	lo, hi := 0, len(k)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if k[mid] <= x {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func (q lrOffsets) guess(x int64) (int, bool) {
	// Saturate the guess before accessing either boundary. Rounding may affect
	// hit rate but never the result, including very uneven or large layouts.
	b := min(len(q.base)-1, int(float64(x)*float64(len(q.base))/float64(q.size)))
	return b, q.base[b] <= x && (b+1 == len(q.base) || x < q.base[b+1])
}

func (q lrOffsets) find(x int64) (int, int64) {
	if x < 0 || x >= q.size {
		return -1, 0
	}
	switch q.mode {
	case "stock64":
		i := sort.Search(len(q.base), func(i int) bool { return q.base[i] > x }) - 1
		return i, q.base[i]
	case "flat64":
		i := lrUpper(q.base, x) - 1
		return i, q.base[i]
	case "flat32":
		n := uint32(x)
		lo, hi := 0, len(q.small)
		for lo < hi {
			m := int(uint(lo+hi) >> 1)
			if q.small[m] <= n {
				lo = m + 1
			} else {
				hi = m
			}
		}
		return lo - 1, int64(q.small[lo-1])
	case "flat16":
		n := uint16(x)
		lo, hi := 0, len(q.narrow)
		for lo < hi {
			m := int(uint(lo+hi) >> 1)
			if q.narrow[m] <= n {
				lo = m + 1
			} else {
				hi = m
			}
		}
		return lo - 1, int64(q.narrow[lo-1])
	}
	block, hit := 0, false
	if q.mode == "model" {
		block, hit = q.guess(x)
	}
	if !hit {
		block = lrUpper(q.base, x) - 1
	}
	at := q.base[block]
	first, end := block*q.stride, min((block+1)*q.stride, len(q.pieces))
	if q.small != nil {
		lo, hi := first, end
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if int64(q.small[mid]) <= x-at {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		return lo - 1, at + int64(q.small[lo-1])
	}
	for i := first; i < end; i++ {
		next := at + q.pieces[i].Len
		if x < next {
			return i, at
		}
		at = next
	}
	panic("bad piece bracket")
}

func lrCDC(tb testing.TB, name string) []authPiece {
	tb.Helper()
	f, e := os.Open(filepath.Join(os.Getenv("LR31_FIXTURES"), name))
	if e != nil {
		tb.Fatal(e)
	}
	defer f.Close()
	ch := newCDCChunker(f)
	defer ch.release()
	var p []authPiece
	for {
		v, e := ch.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			tb.Fatal(e)
		}
		p = append(p, authPiece{Len: int64(len(v))})
	}
	return p
}

type lrCase struct {
	name string
	p    []authPiece
}

func lrCases(tb testing.TB) []lrCase {
	lua := lrCDC(tb, "lua.tar")
	ngx := lrCDC(tb, "nginx.tar")
	zs := lrCDC(tb, "zstd-src-fragment.tar")
	expand := func(p []authPiece, n int, seed int64) []authPiece {
		r := rand.New(rand.NewSource(seed))
		a := make([]authPiece, n)
		for i := range a {
			a[i] = p[r.Intn(len(p))]
		}
		return a
	}
	phased := make([]authPiece, 8192)
	for i := range phased {
		phased[i].Len = 16384
		if i >= len(phased)/2 {
			phased[i].Len = 262144
		}
	}
	return []lrCase{
		{"lua-native", lua}, {"nginx-native", ngx}, {"lua128", expand(lua, 128, 3101)},
		{"nginx8192", expand(ngx, 8192, 3102)}, {"zstd8192", expand(zs, 8192, 3103)},
		{"nginx65536", expand(ngx, 65536, 3104)}, {"phased8192", phased},
	}
}

var lrModes = []string{"stock64", "flat64", "flat32", "flat16", "sample8", "sample32", "relative", "model"}

func lrQueries(q lrOffsets, count int) []int64 {
	r := rand.New(rand.NewSource(310763))
	asks := make([]int64, count)
	for i := range asks {
		asks[i] = r.Int63n(q.size)
	}
	return asks
}

func TestLR31Probe(t *testing.T) {
	cases := lrCases(t)
	for _, sz := range []int64{65535, 65536, 1<<32 - 1, 1 << 32, 1<<32 + 1, 1 << 44} {
		cases = append(cases, lrCase{fmt.Sprintf("total%d", sz), []authPiece{{Len: 1}, {Len: sz - 3}, {Len: 1}, {Len: 1}}})
	}
	for _, c := range cases {
		oracle := lrBuild(c.p, "stock64")
		starts := append([]int64(nil), oracle.base...)
		asks := lrQueries(oracle, 10000)
		for i, at := range starts {
			// At the start and final byte we know the result analytically, without a shared search.
			asks = append(asks, at-1, at, at+1, at+c.p[i].Len-1)
		}
		asks = append(asks, -1, oracle.size)
		for _, m := range lrModes {
			q := lrBuild(c.p, m)
			hits := 0
			for j, x := range asks {
				got, at := q.find(x)
				want, y := oracle.find(x)
				if got != want || at != y || (got >= 0 && !(at <= x && x < at+c.p[got].Len)) {
					t.Fatalf("%s/%s off=%d: %d,%d != %d,%d", c.name, m, x, got, at, want, y)
				}
				if m == "model" && q.mode == m && j < 10000 {
					_, h := q.guess(x)
					if h {
						hits++
					}
				}
			}
			t.Logf("LR31 case=%s n=%d bytes=%d mode=%s actual=%s indexBytes=%d checks=%d modelHits=%d", c.name, len(c.p), q.size, m, q.mode, 8*len(q.base)+4*len(q.small)+2*len(q.narrow), len(asks), hits)
		}
	}
}

func BenchmarkLR31(b *testing.B) {
	for _, c := range lrCases(b) {
		for _, m := range lrModes {
			// Flat16 is a boundary control, not a viable representation on these fixtures.
			if m == "flat16" {
				continue
			}
			q := lrBuild(c.p, m)
			asks := lrQueries(q, 16384)
			b.Run(c.name+"/"+m+"/random", func(b *testing.B) {
				b.ReportAllocs()
				var value int64
				j := 0
				for b.Loop() {
					i, at := q.find(asks[j&16383])
					value += at + int64(i)
					j++
				}
				lrOffsetSink = value
			})
			b.Run(c.name+"/"+m+"/first", func(b *testing.B) {
				b.ReportAllocs()
				j := 0
				for b.Loop() {
					s := lrBuild(c.p, m)
					i, at := s.find(asks[j&16383])
					lrOffsetSink = int64(i) + at
					lrIndexSink = s
					j++
				}
			})
		}
	}
}
