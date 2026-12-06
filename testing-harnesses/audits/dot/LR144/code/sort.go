package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"slices"
	"time"
)

type desc struct {
	sha [32]byte
	n   uint32
}

func lexical(a, b desc) int { return bytes.Compare(a.sha[:], b.sha[:]) }
func wide(a, b desc) int {
	if d := cmp.Compare(binary.BigEndian.Uint64(a.sha[:8]), binary.BigEndian.Uint64(b.sha[:8])); d != 0 {
		return d
	}
	return bytes.Compare(a.sha[8:], b.sha[8:])
}
func index(a desc, bits int) int {
	if bits == 8 {
		return int(a.sha[0])
	}
	return int(binary.BigEndian.Uint16(a.sha[:2]) >> 4)
}
func alreadyLikely(a []desc) bool { // heuristic only; still call stock sort after a veto.
	if len(a) < 8192 {
		return true
	}
	inc, dec := true, true
	// evenly spaced samples, spanning runs rather than only the first bucket.
	for i := 1; i < 64; i++ {
		x, y := a[(i-1)*(len(a)-1)/63], a[i*(len(a)-1)/63]
		d := lexical(x, y)
		inc = inc && d <= 0
		dec = dec && d >= 0
		if !inc && !dec {
			return false
		}
	}
	return true
}
func radixInPlace(a []desc, bits int, guard bool) bool {
	if guard && alreadyLikely(a) {
		slices.SortFunc(a, lexical)
		return false
	}
	var raw [4096]int
	p := raw[:1<<bits]
	m := 0
	for _, x := range a {
		j := index(x, bits)
		p[j]++
		m = max(m, p[j])
	}
	if guard && m > len(a)/3 {
		slices.SortFunc(a, lexical)
		return false
	}
	var endRaw [4096]int
	end := endRaw[:len(p)]
	t := 0
	for i, x := range p {
		p[i] = t
		t += x
		end[i] = t
	}
	for k := range p {
		for p[k] < end[k] {
			j := index(a[p[k]], bits)
			if j == k {
				p[k]++
				continue
			}
			if p[j] >= end[j] {
				panic("invalid bucket state")
			}
			a[p[k]], a[p[j]] = a[p[j]], a[p[k]]
			p[j]++
		}
	}
	lo := 0
	for _, hi := range end {
		if hi-lo > 1 {
			slices.SortFunc(a[lo:hi], wide)
		}
		lo = hi
	}
	return true
}
func scatter(a []desc) bool {
	var lo, end [256]int
	for _, x := range a {
		lo[x.sha[0]]++
	}
	p := 0
	for i, x := range lo {
		lo[i] = p
		p += x
		end[i] = p
	}
	b := make([]desc, len(a))
	for _, x := range a {
		j := x.sha[0]
		b[lo[j]] = x
		lo[j]++
	}
	start := 0
	for _, hi := range end {
		if hi-start > 1 {
			slices.SortFunc(b[start:hi], wide)
		}
		start = hi
	}
	copy(a, b)
	return true
}
func stock(a []desc) bool { slices.SortFunc(a, lexical); return false }
func pre64(a []desc) bool { slices.SortFunc(a, wide); return false }
func synth(src []byte, n, seed int, shape string) []desc {
	r := rand.New(rand.NewSource(int64(seed)))
	out := make([]desc, n)
	for i := range out {
		id := i + seed*n
		if shape == "copies" {
			id = seed*n + (i % 192)
		}
		var b [80]byte
		binary.LittleEndian.PutUint64(b[:], uint64(id))
		off := id * 16787 % (len(src) - 72)
		copy(b[8:], src[off:off+72])
		d := sha256.Sum256(b[:])
		if shape == "skew" {
			if i%10 < 8 {
				d[0] = 177
			}
		}
		out[i] = desc{d, uint32(32 + (id % 100000))}
	}
	switch shape {
	case "sorted":
		stock(out)
	case "backwards":
		stock(out)
		slices.Reverse(out)
	case "runs":
		for lo := 0; lo < len(out); lo += 2048 {
			stock(out[lo:min(len(out), lo+2048)])
		}
	default:
		r.Shuffle(n, func(i, j int) { out[i], out[j] = out[j], out[i] })
	}
	return out
}
func proof(a []desc) ([32]byte, int) {
	h := sha256.New()
	var b [36]byte
	distinct := 0
	for i, d := range a {
		if i > 0 {
			if lexical(a[i-1], d) > 0 {
				panic("not sorted")
			}
			if a[i-1].sha == d.sha {
				if a[i-1].n != d.n {
					panic("inconsistent lengths")
				}
				continue
			}
		}
		distinct++
		copy(b[:32], d.sha[:])
		binary.LittleEndian.PutUint32(b[32:], d.n)
		h.Write(b[:])
	}
	return [32]byte(h.Sum(nil)), distinct
}
func main() {
	if len(os.Args) != 2 {
		panic("usage: sort INPUT")
	}
	src, e := os.ReadFile(os.Args[1])
	if e != nil || len(src) < 100 {
		panic(e)
	}
	arms := []struct {
		name string
		op   func([]desc) bool
	}{
		{"stock", stock}, {"prefix64", pre64},
		{"msd8", func(a []desc) bool { return radixInPlace(a, 8, false) }},
		{"guard8", func(a []desc) bool { return radixInPlace(a, 8, true) }},
		{"guard12", func(a []desc) bool { return radixInPlace(a, 12, true) }},
		{"scatter8", scatter},
	}
	for _, n := range []int{4096, 32768, 262144} {
		for _, shape := range []string{"random", "sorted", "backwards", "copies", "skew", "runs"} {
			for rep := range 5 {
				source := synth(src, n, 7+rep, shape)
				expect := slices.Clone(source)
				stock(expect)
				want, k := proof(expect)
				for i := range arms {
					arm := arms[(i+rep)%len(arms)]
					rows := slices.Clone(source)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					partition := arm.op(rows)
					ns := time.Since(t0)
					runtime.ReadMemStats(&b)
					got, card := proof(rows)
					if !slices.Equal(rows, expect) || got != want || k != card {
						panic("exact comparator or duplicate order changed")
					}
					fmt.Printf("LR144 shape=%s n=%d rep=%d arm=%s distinct=%d partition=%t ns=%d heap=%d alloc=%d digest=%x\n", shape, n, rep, arm.name, card, partition, ns.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, got)
				}
			}
		}
	}
}
