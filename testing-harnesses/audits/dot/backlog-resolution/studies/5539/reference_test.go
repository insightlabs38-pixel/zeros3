package main

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"math"
	"math/big"
	"math/bits"
	"os"
	"runtime"
	"testing"
	"time"
)

type weighted5539 struct {
	n      uint64
	s      [24]byte
	lo, hi int64
}

func (a *weighted5539) add(v int64, present bool, w uint64) bool {
	if !present || w == 0 {
		return true
	}
	if w > math.MaxInt64-a.n {
		return false
	}
	hi, lo := bits.Mul64(uint64(v), w)
	upper := uint64(0)
	if v < 0 {
		hi -= w
		upper = math.MaxUint64
	}
	bagAdd192(a.s[:], lo, hi, upper)
	if a.n == 0 {
		a.lo = v
		a.hi = v
	} else {
		a.lo = min(a.lo, v)
		a.hi = max(a.hi, v)
	}
	a.n += w
	return true
}
func (a *weighted5539) merge(b *weighted5539, w uint64) bool {
	if b.n == 0 || w == 0 {
		return true
	}
	h, n := bits.Mul64(b.n, w)
	if h != 0 || n > math.MaxInt64-a.n {
		return false
	}
	x := binary.LittleEndian.Uint64(b.s[:])
	y := binary.LittleEndian.Uint64(b.s[8:])
	z := binary.LittleEndian.Uint64(b.s[16:])
	hi0, lo := bits.Mul64(x, w)
	hi1, lo1 := bits.Mul64(y, w)
	_, lo2 := bits.Mul64(z, w)
	mid, c := bits.Add64(hi0, lo1, 0)
	upper := hi1 + lo2 + c
	bagAdd192(a.s[:], lo, mid, upper)
	if a.n == 0 {
		a.lo = b.lo
		a.hi = b.hi
	} else {
		a.lo = min(a.lo, b.lo)
		a.hi = max(a.hi, b.hi)
	}
	a.n += n
	return true
}
func (a *weighted5539) value() *big.Int {
	v := big.NewInt(int64(binary.LittleEndian.Uint64(a.s[16:])))
	v.Lsh(v, 64)
	v.Add(v, new(big.Int).SetUint64(binary.LittleEndian.Uint64(a.s[8:])))
	v.Lsh(v, 64)
	v.Add(v, new(big.Int).SetUint64(binary.LittleEndian.Uint64(a.s[:])))
	return v
}

type oracle5539 struct {
	n      uint64
	s      big.Int
	lo, hi int64
}

func (a *oracle5539) add(v int64, p bool, w uint64) {
	if !p || w == 0 {
		return
	}
	if a.n == 0 {
		a.lo = v
		a.hi = v
	} else {
		a.lo = min(a.lo, v)
		a.hi = max(a.hi, v)
	}
	a.n += w
	var x, y big.Int
	x.SetInt64(v)
	y.SetUint64(w)
	a.s.Add(&a.s, x.Mul(&x, &y))
}

// Same scratch reuse strategy as native narrow factorAggregate: one term and weight
// reused for all contributions, with independent group sum ownership.
func (a *oracle5539) addReused(v int64, p bool, w uint64, term, weight *big.Int) {
	if !p || w == 0 {
		return
	}
	if a.n == 0 {
		a.lo = v
		a.hi = v
	} else {
		a.lo = min(a.lo, v)
		a.hi = max(a.hi, v)
	}
	a.n += w
	term.SetInt64(v)
	weight.SetUint64(w)
	a.s.Add(&a.s, term.Mul(term, weight))
}
func (a *oracle5539) merge(b *oracle5539, w uint64) {
	if b.n == 0 || w == 0 {
		return
	}
	if a.n == 0 {
		a.lo = b.lo
		a.hi = b.hi
	} else {
		a.lo = min(a.lo, b.lo)
		a.hi = max(a.hi, b.hi)
	}
	a.n += b.n * w
	var x, y big.Int
	y.SetUint64(w)
	a.s.Add(&a.s, x.Mul(&b.s, &y))
}
func exact5539(t *testing.T, a *weighted5539, b *oracle5539) {
	t.Helper()
	v := a.value()
	if a.n != b.n || a.lo != b.lo || a.hi != b.hi || v.Cmp(&b.s) != 0 {
		t.Fatal("wide state mismatch", a, b, v)
	}
	if a.n != 0 {
		want, _ := new(big.Rat).SetFrac(&b.s, new(big.Int).SetUint64(b.n)).Float64()
		if math.Float64bits(bagMean(v, a.n, 0)) != math.Float64bits(want) {
			t.Fatal("mean")
		}
	}
}

type event5539 struct {
	Project string
	T, V    int64
}

func TestNativeWeightedBag5539(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5539"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	var rows []event5539
	for sc.Scan() {
		var r event5539
		if e = json.Unmarshal(sc.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, r)
	}
	if sc.Err() != nil || len(rows) != 21559 {
		t.Fatal("fixture", sc.Err(), len(rows))
	}
	proj := map[string]uint64{}
	size := map[int64]uint64{}
	for _, r := range rows[2048:8192] {
		proj[r.Project]++
	}
	for _, r := range rows[1024:7168] {
		size[r.V]++
	}
	type item struct {
		k string
		v int64
		p bool
		w uint64
	}
	var items []item
	for i, r := range rows {
		w := proj[r.Project] * size[r.V]
		if w != 0 {
			items = append(items, item{r.Project, r.T%1000000000 - 500000000, i%17 != 0, w}, item{r.Project, r.V, i%29 != 0, w})
		}
	}
	if len(items) < 100 {
		t.Fatal("nonempty source", len(items))
	}
	a := map[string]*weighted5539{}
	b := map[string]*oracle5539{}
	for _, r := range items {
		if a[r.k] == nil {
			a[r.k] = new(weighted5539)
			b[r.k] = new(oracle5539)
		}
		if !a[r.k].add(r.v, r.p, r.w) {
			t.Fatal("source decline")
		}
		b[r.k].add(r.v, r.p, r.w)
	}
	for k, x := range a {
		exact5539(t, x, b[k])
		var m weighted5539
		var o oracle5539
		if !m.merge(x, 17) {
			t.Fatal("merge decline")
		}
		o.merge(b[k], 17)
		exact5539(t, &m, &o)
	}
	// Signed-edge and exact group-count bound: no mutated state on refusal.
	for _, v := range []int64{math.MinInt64, math.MaxInt64, -1, 0, 1} {
		var x weighted5539
		var y oracle5539
		w := uint64(math.MaxInt64 / 3)
		if !x.add(v, true, w) {
			t.Fatal("wide add")
		}
		y.add(v, true, w)
		exact5539(t, &x, &y)
		var m weighted5539
		var o oracle5539
		if !m.merge(&x, 3) {
			t.Fatal("wide merge")
		}
		o.merge(&y, 3)
		exact5539(t, &m, &o)
		old := m
		if m.merge(&x, 1) || m != old {
			t.Fatal("overflow merge modified")
		}
		if !m.add(-v, true, 1) {
			t.Fatal("last count")
		}
		o.add(-v, true, 1)
		exact5539(t, &m, &o)
		old = m
		if m.add(v, true, 1) || m != old {
			t.Fatal("overflow add modified")
		}
		if !m.add(v, false, math.MaxUint64) || m != old {
			t.Fatal("null")
		}
	}
	for rep := 0; rep < 4; rep++ {
		for i := 0; i < 3; i++ {
			variant := (rep + i) % 3
			runtime.GC()
			var old, after runtime.MemStats
			runtime.ReadMemStats(&old)
			start := time.Now()
			if variant != 1 {
				g := map[string]*oracle5539{}
				var term, weight big.Int
				for j := 0; j < 16; j++ {
					for _, r := range items {
						if g[r.k] == nil {
							g[r.k] = new(oracle5539)
						}
						if variant == 0 {
							g[r.k].add(r.v, r.p, r.w)
						} else {
							g[r.k].addReused(r.v, r.p, r.w, &term, &weight)
						}
					}
				}
				for k, v := range g {
					var w oracle5539
					w.merge(b[k], 16)
					if v.s.Cmp(&w.s) != 0 || v.n != w.n {
						t.Fatal("oracle repeat")
					}
				}
			} else {
				g := map[string]*weighted5539{}
				for j := 0; j < 16; j++ {
					for _, r := range items {
						if g[r.k] == nil {
							g[r.k] = new(weighted5539)
						}
						if !g[r.k].add(r.v, r.p, r.w) {
							t.Fatal("repeat decline")
						}
					}
				}
				for k, v := range g {
					var w oracle5539
					w.merge(b[k], 16)
					exact5539(t, v, &w)
				}
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			t.Logf("source items%d groups%d rep%d variant%d ns%d alloc%d", len(items), len(a), rep, variant, elapsed.Nanoseconds(), after.TotalAlloc-old.TotalAlloc)
		}
	}
}
