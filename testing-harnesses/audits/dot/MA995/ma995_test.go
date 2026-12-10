package main

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type ma995Trace struct {
	key uint32
	ptr bool
}

var ma995TraceDst *[]ma995Trace
var ma995Sink uint64

func ma995TraceLookup(m map[uint32]uint64, k uint32, ptr bool) (uint64, bool) {
	if ma995TraceDst != nil {
		*ma995TraceDst = append(*ma995TraceDst, ma995Trace{k, ptr})
	}
	v, ok := m[k]
	return v, ok
}

type ma995Row struct{ key, off uint32 }
type ma995Sorted struct {
	base uint64
	rows []ma995Row
	fan  [1025]uint32
}
type ma995Probed struct {
	base uint64
	rows []ma995Row
	z    uint32
	zOK  bool
}

func ma995AddressBase(u []exeUnit) (base uint64, ok bool) {
	if len(u) == 0 {
		return 0, true
	}
	lo, hi := u[0].va, u[0].va
	for _, r := range u[1:] {
		lo = min(lo, r.va)
		hi = max(hi, r.va)
	}
	return lo, hi-lo <= math.MaxUint32
}
func ma995Sort(u []exeUnit) *ma995Sorted {
	b, ok := ma995AddressBase(u)
	if !ok {
		return nil
	}
	d := &ma995Sorted{base: b, rows: make([]ma995Row, len(u))}
	for i, r := range u {
		d.rows[i] = ma995Row{r.hash, uint32(r.va - b)}
	}
	slices.SortFunc(d.rows, func(a, b ma995Row) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	})
	j := 0
	for i := range 1024 {
		d.fan[i] = uint32(j)
		for j < len(d.rows) && int(d.rows[j].key>>22) == i {
			j++
		}
	}
	d.fan[1024] = uint32(j)
	return d
}
func (d *ma995Sorted) find(k uint32) (uint64, bool) {
	b := k >> 22
	rows := d.rows[d.fan[b]:d.fan[b+1]]
	lo, hi := 0, len(rows)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if rows[mid].key < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(rows) && rows[lo].key == k {
		return d.base + uint64(rows[lo].off), true
	}
	return 0, false
}
func ma995Mix(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}
func ma995Start(k uint32, n int) int { return int(uint64(ma995Mix(k)) * uint64(n) >> 32) }
func ma995Open(u []exeUnit) *ma995Probed {
	b, ok := ma995AddressBase(u)
	if !ok {
		return nil
	}
	d := &ma995Probed{base: b, rows: make([]ma995Row, (len(u)*5+3)/4+1)}
	for _, r := range u {
		v := uint32(r.va - b)
		if r.hash == 0 {
			d.z, d.zOK = v, true
			continue
		}
		i := ma995Start(r.hash, len(d.rows))
		for d.rows[i].key != 0 {
			i++
			if i == len(d.rows) {
				i = 0
			}
		}
		d.rows[i] = ma995Row{r.hash, v}
	}
	return d
}
func (d *ma995Probed) find(k uint32) (uint64, bool) {
	if k == 0 {
		if d.zOK {
			return d.base + uint64(d.z), true
		}
		return 0, false
	}
	i := ma995Start(k, len(d.rows))
	for {
		v := d.rows[i]
		if v.key == k {
			return d.base + uint64(v.off), true
		}
		if v.key == 0 {
			return 0, false
		}
		i++
		if i == len(d.rows) {
			i = 0
		}
	}
}
func ma995Map(u []exeUnit) map[uint32]uint64 {
	m := make(map[uint32]uint64, len(u))
	for _, r := range u {
		m[r.hash] = r.va
	}
	return m
}
func TestMA995NarrowExactMap(t *testing.T) {
	for _, us := range [][]exeUnit{{}, {{va: 0, hash: 0}, {va: math.MaxUint32, hash: 7}}, {{va: 1 << 60, hash: 0}, {va: 1<<60 + 9, hash: 11}}} {
		m := ma995Map(us)
		for _, b := range []func(uint32) (uint64, bool){ma995Sort(us).find, ma995Open(us).find} {
			for _, k := range []uint32{0, 1, 6, 7, 11, math.MaxUint32} {
				w, a := m[k]
				v, c := b(k)
				if a != c || (a && w != v) {
					t.Fatal("exact lookup mismatch")
				}
			}
		}
	}
	tooWide := []exeUnit{{va: 0, hash: 0}, {va: 1 << 32, hash: 8}}
	if ma995Sort(tooWide) != nil || ma995Open(tooWide) != nil {
		t.Fatal("used narrow for large span")
	}
	for _, name := range []string{"link-linux", "asm-windows.exe"} {
		t.Run(name, func(t *testing.T) {
			original, e := os.ReadFile("../../ma992/data/" + name)
			mustOK(t, e)
			im, e := exeParse(original)
			mustOK(t, e)
			unit, ref, e := exeParseUnits(exeUnitTable(im.units))
			mustOK(t, e)
			restored := bytes.Clone(original)
			parsed, e := exeNormalize(restored, im)
			mustOK(t, e)
			var trace []ma995Trace
			func() {
				ma995TraceDst = &trace
				defer func() { ma995TraceDst = nil }()
				for i, r := range parsed.regions {
					b := restored[r.off : r.off+r.size]
					if r.code {
						mustOK(t, parsed.exeRestore(i, b, 0, 0, r.size))
					} else {
						parsed.restorePtrs(i, b, 0, 0, r.size)
					}
				}
			}()
			if !bytes.Equal(restored, original) {
				t.Fatal("trace collection changed original bytes")
			}
			if len(trace) < 1024 {
				t.Fatal("insufficient native lookups")
			}
			var crc, ptr, hit uint64
			for _, k := range trace {
				if k.ptr {
					ptr++
				}
				if _, ok := ref[k.key]; ok {
					hit++
				}
				var a = [4]byte{byte(k.key >> 24), byte(k.key >> 16), byte(k.key >> 8), byte(k.key)}
				crc = uint64(crc32.Update(uint32(crc), crc32.IEEETable, a[:]))
			}
			t.Logf("MA995 trace=%s units=%d queries=%d hit=%d pointer=%d crc32=%08x", name, len(unit), len(trace), hit, ptr, crc)
			sorted, probed := ma995Sort(unit), ma995Open(unit)
			if sorted == nil || probed == nil {
				t.Fatal("narrow width unsuitable")
			}
			mapFind := func(k uint32) (uint64, bool) { v, ok := ref[k]; return v, ok }
			lookups := []func(uint32) (uint64, bool){mapFind, sorted.find, probed.find}
			for _, q := range trace {
				want, hit := mapFind(q.key)
				for _, f := range lookups[1:] {
					got, ok := f(q.key)
					if ok != hit || (ok && got != want) {
						t.Fatal("replay lookup differs")
					}
				}
			}
			for _, q := range unit {
				for _, f := range lookups[1:] {
					got, ok := f(q.hash)
					if !ok || got != q.va {
						t.Fatal("unit row differs")
					}
				}
			}
			builders := []func() any{func() any { return ma995Map(unit) }, func() any { return ma995Sort(unit) }, func() any { return ma995Open(unit) }}
			shuffled := slices.Clone(trace)
			rand.New(rand.NewPCG(33, 53)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			for round := range 8 {
				for j := range builders {
					arm := (j + round) % len(builders)
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					const repeats = 12
					all := [repeats]any{}
					start := time.Now()
					for i := range all {
						all[i] = builders[arm]()
					}
					build := time.Since(start)
					runtime.ReadMemStats(&m1)
					runtime.KeepAlive(all)
					t.Logf("MA995 build=%s round=%d arm=%d ns=%d B=%d", name, round, arm, build.Nanoseconds()/repeats, (m1.TotalAlloc-m0.TotalAlloc)/repeats)
					for i, qs := range [][]ma995Trace{trace, shuffled} {
						f := lookups[arm]
						var sum uint64
						start = time.Now()
						for range 4 {
							for _, q := range qs {
								v, ok := f(q.key)
								if ok {
									sum += v*17 + 1
								}
							}
						}
						wall := time.Since(start)
						ma995Sink = sum
						t.Logf("MA995 lookup=%s lane=%d round=%d arm=%d ns=%d exact=%016x", name, i, round, arm, wall.Nanoseconds(), sum)
					}
				}
			}
			if testing.Verbose() {
				fmt.Println("MA995 exact unit map and restore", name)
			}
		})
	}
}
