package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"testing"
)

func TestMA2726PackBatchBoundariesExact(t *testing.T) {
	p := rand.New(rand.NewSource(2726))
	for i := range 450 {
		n := p.Intn(4096)
		c := make([]compactCandidate, n)
		for j := range c {
			c[j].size = int64(p.Intn(64000))
			c[j].sum[0] = byte(j)
		}
		buf := slices.Clone(c)
		target := int64(p.Intn(1024 << 10))
		min := int64(p.Intn(256 << 10))
		a, x := ma2726StockBatches(c, target, min)
		b, y := planPackBatches(c, target, min)
		if len(a) != len(b) || !slices.Equal(x, y) || !slices.Equal(c, buf) {
			t.Fatal(i, target, min, len(a), len(b))
		}
		at := 0
		for j := range a {
			if !slices.Equal(a[j], b[j]) || cap(b[j]) != len(b[j]) || len(b[j]) == 0 || &b[j][0] != &c[at] {
				t.Fatal("wrong batch boundaries or detach", i, j)
			}
			at += len(b[j])
			tail := append(b[j], compactCandidate{size: -1})
			if tail[len(b[j])].size != -1 || !slices.Equal(c, buf) {
				t.Fatal("append crossed boundary", i, j)
			}
		}
		if len(y) > 0 && (cap(y) != len(y) || &y[0] != &c[at]) {
			t.Fatal("wrong tail")
		}
		if at+len(y) != n {
			t.Fatal("uncovered candidates")
		}
	}
}

func TestMA2726StagedPackBytesMatchStockBatches(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	var input []compactCandidate
	payload := map[[32]byte][]byte{}
	for i := range 17 {
		b := bytes.Repeat([]byte{byte(i), 0x82, byte(37 + i), 0x53}, 1024+i*47)
		if i%4 == 0 {
			b = genRandomBytes(int64(272600+i), len(b))
		}
		d := sha256.Sum256(b)
		payload[d] = b
		input = append(input, compactCandidate{sum: d, size: int64(len(b))})
	}
	read := func(d [32]byte) ([]byte, error) {
		b, ok := payload[d]
		if !ok {
			return nil, fmt.Errorf("missing digest")
		}
		return b, nil
	}
	stop := func(c compactCandidate, e error) error { return e }
	stock, tail := ma2726StockBatches(input, 25<<10, 12<<10)
	got, other := planPackBatches(input, 25<<10, 12<<10)
	if len(stock) != len(got) || len(stock) < 2 || len(tail) != len(other) || len(tail) != 0 {
		t.Fatal("missing batch coverage")
	}
	for _, level := range []tier{tierHot, tierWarm, tierCold} {
		for _, compressed := range []bool{false, true} {
			for i := range stock {
				old, _, e := s.stagePack(level, stock[i], read, stop, newBlockCompressor(compressed, 0))
				mustOK(t, e)
				fresh, _, e := s.stagePack(level, got[i], read, stop, newBlockCompressor(compressed, 0))
				mustOK(t, e)
				a, e := os.ReadFile(old)
				mustOK(t, e)
				b, e := os.ReadFile(fresh)
				mustOK(t, e)
				if !bytes.Equal(a, b) {
					t.Fatal("format or order changed", level, compressed, i)
				}
				if _, _, e = verifyPackFile(fresh); e != nil {
					t.Fatal(e)
				}
				mustOK(t, os.Remove(old))
				mustOK(t, os.Remove(fresh))
			}
		}
	}
	t.Logf("exact bytes in %d staged pack pairs", len(got)*6)
}

var ma2726Kept, ma2726Tail int

func BenchmarkMA2726PackBatchViews(b *testing.B) {
	for _, n := range []int{128, 32768, 262144, 1048576} {
		c := make([]compactCandidate, n)
		for i := range c {
			c[i].size = 16<<10 + int64(i%100)*347
		}
		for _, cap := range []int64{4 << 20, 32 << 20} {
			for _, r := range []struct {
				name string
				f    func([]compactCandidate, int64, int64) ([][]compactCandidate, []compactCandidate)
			}{{"stock", ma2726StockBatches}, {"views", planPackBatches}} {
				b.Run(fmt.Sprintf("%d/%d/%s", n, cap, r.name), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						a, t := r.f(c, cap, cap/4)
						ma2726Kept, ma2726Tail = len(a), len(t)
					}
				})
			}
		}
	}
}

// Wire just the filtering kernel to isolate its allocation contribution.
// The full carry tests above validate the source-and-destination gates.
func ma2726Filter(req []compactCandidate, have []bool, reuse bool) []compactCandidate {
	var out []compactCandidate
	if reuse {
		out = req[:0]
	}
	for i, c := range req {
		if !have[i] {
			out = append(out, c)
		}
	}
	return out
}
func TestMA2726CarryFilterExact(t *testing.T) {
	for _, n := range []int{0, 1, 9, 255, 8192} {
		c := make([]compactCandidate, n)
		for i := range c {
			c[i].size = int64(i * i)
			c[i].sum[0] = byte(i >> 3)
		}
		for _, every := range []int{1, 2, 7, n + 9} {
			copyForReuse := slices.Clone(c)
			have := make([]bool, n)
			for i := range have {
				have[i] = i%every == 0
			}
			a, b := ma2726Filter(c, have, false), ma2726Filter(copyForReuse, have, true)
			if !slices.Equal(a, b) {
				t.Fatal(n, every)
			}
		}
	}
}

var ma2726Filtered []compactCandidate

func BenchmarkMA2726CarryFilter(b *testing.B) {
	for _, n := range []int{2048, 131072, 524288} {
		in := make([]compactCandidate, n)
		have := make([]bool, n)
		for i := range in {
			in[i].size = int64(i + 19)
			have[i] = i%8 == 0
		}
		for _, reuse := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%v", n, reuse), func(b *testing.B) {
				work := make([]compactCandidate, n)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					copy(work, in)
					ma2726Filtered = ma2726Filter(work, have, reuse)
				}
			})
		}
	}
}
