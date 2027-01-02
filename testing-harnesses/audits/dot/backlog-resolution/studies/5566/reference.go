package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

type pair struct{ a, b uint32 }

func enc(x uint64) string {
	n := (bits.Len64(x) + 7) / 8
	b := []byte{0x20 + byte(n)}
	for n--; n >= 0; n-- {
		b = append(b, byte(x>>(8*n)))
	}
	return string(b)
}
func num(s string) uint64 {
	var v uint64
	for i := 1; i < len(s); i++ {
		v = v<<8 | uint64(s[i])
	}
	return v
}
func read(p string) ([]pair, uint32) {
	f, e := os.Open(p)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	s := bufio.NewScanner(z)
	var a []pair
	var maxID uint32
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		fs := strings.Fields(v)
		if len(fs) != 2 {
			panic(v)
		}
		x, e := strconv.ParseUint(fs[0], 10, 32)
		y, e2 := strconv.ParseUint(fs[1], 10, 32)
		if e != nil || e2 != nil {
			panic(v)
		}
		a = append(a, pair{uint32(x), uint32(y)})
		maxID = max(maxID, uint32(x), uint32(y))
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	return a, maxID
}

type result struct {
	n     int
	most  uint64
	names bool
	keys  []string
}

func decision(rows, n int, most uint64) bool {
	f := float64(max(n, 1))
	return !(float64(most) <= 4*f || 2*float64(rows)*math.Log2(float64(most+1)/f)/8 <= 12*f)
}
func stock(edges []pair, keys []string, force bool) result {
	ends := map[string]struct{}{}
	for _, e := range edges {
		ends[keys[e.a]] = struct{}{}
		ends[keys[e.b]] = struct{}{}
	}
	l := make([]string, 0, len(ends))
	for v := range ends {
		l = append(l, v)
	}
	slices.Sort(l)
	var m uint64
	for _, v := range l {
		m = max(m, num(v))
	}
	r := result{n: len(l), most: m, names: force || decision(len(edges), len(l), m)}
	if r.names {
		r.keys = l
	}
	return r
}
func bitmap(edges []pair, keys []string, maxID uint32, force bool) result {
	mask := make([]uint64, (uint64(maxID)+64)/64)
	n := 0
	var m uint64
	take := func(s string) {
		v := num(s)
		if v > uint64(maxID) {
			panic("bound")
		}
		bit := uint64(1) << (v % 64)
		if mask[v/64]&bit == 0 {
			mask[v/64] |= bit
			n++
			m = max(m, v)
		}
	}
	for _, e := range edges {
		take(keys[e.a])
		take(keys[e.b])
	}
	r := result{n: n, most: m, names: force || decision(len(edges), n, m)}
	if r.names {
		r.keys = make([]string, 0, n)
		for i, b := range mask {
			for b != 0 {
				j := bits.TrailingZeros64(b)
				r.keys = append(r.keys, keys[uint64(i)*64+uint64(j)])
				b &= b - 1
			}
		}
	}
	return r
}
func measure(fn func() result) (result, int64, uint64) {
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	st := time.Now()
	r := fn()
	ns := time.Since(st).Nanoseconds()
	runtime.ReadMemStats(&b)
	return r, ns, b.TotalAlloc - a.TotalAlloc
}
func main() {
	for _, p := range os.Args[1:] {
		g, maxID := read(p)
		if maxID > 20_000_000 {
			panic("bounded source")
		}
		keys := make([]string, int(maxID)+1)
		for i := range keys {
			keys[i] = enc(uint64(i))
		}
		for _, force := range []bool{false, true} {
			for j := 0; j < 3; j++ {
				var a, b result
				var an, bn int64
				var ab, bb uint64
				if j%2 == 0 {
					a, an, ab = measure(func() result { return stock(g, keys, force) })
					b, bn, bb = measure(func() result { return bitmap(g, keys, maxID, force) })
				} else {
					b, bn, bb = measure(func() result { return bitmap(g, keys, maxID, force) })
					a, an, ab = measure(func() result { return stock(g, keys, force) })
				}
				if a.n != b.n || a.most != b.most || a.names != b.names || !slices.Equal(a.keys, b.keys) {
					panic("exact distinct/form/name identity")
				}
				fmt.Printf("%s rows%d distinct%d high%d forceNames%t selectedNames%t trial%d stockNs%d bitmapNs%d stockAlloc%d bitmapAlloc%d exact=yes\n", filepath.Base(p), len(g), a.n, a.most, force, a.names, j, an, bn, ab, bb)
			}
		}
	}
}
