package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"time"
)

type Coord struct {
	Row        int
	Start, End int64
}
type Q struct {
	Len    []uint32
	End    []int64
	Total  int64
	Offset []int64
}
type Idx struct {
	End32 []uint32
	Bases []int64
	Size  int
}

func makeQ(n, family, seed int) Q {
	r := rand.New(rand.NewPCG(uint64(9001+seed), uint64(431+family)))
	q := Q{Len: make([]uint32, n), End: make([]int64, n), Offset: make([]int64, 1<<16)}
	for i := range q.Len {
		switch family {
		case 0:
			q.Len[i] = 16<<10 + r.Uint32N(96<<10)
		case 1:
			q.Len[i] = 32<<10 + r.Uint32N(224<<10)
		case 2:
			q.Len[i] = 256 << 10
			if r.Uint32N(4) == 0 {
				q.Len[i] = 1 + r.Uint32N(2048)
			}
		}
		q.Total += int64(q.Len[i])
		q.End[i] = q.Total
	}
	for i := range q.Offset {
		switch i % 8 {
		case 0:
			q.Offset[i] = 0
		case 1:
			q.Offset[i] = q.Total - 1
		case 2:
			q.Offset[i] = q.End[r.IntN(n)] - 1
		case 3:
			q.Offset[i] = q.End[r.IntN(n-1)]
		default:
			if i%3 == 0 {
				q.Offset[i] = q.Total/3 + r.Int64N(max(1, q.Total/100))
			} else {
				q.Offset[i] = r.Int64N(q.Total)
			}
		}
	}
	return q
}
func stock(q Q, x int64) Coord {
	lo, hi := 0, len(q.End)
	for lo < hi {
		m := (lo + hi) / 2
		if q.End[m] <= x {
			lo = m + 1
		} else {
			hi = m
		}
	}
	start := int64(0)
	if lo > 0 {
		start = q.End[lo-1]
	}
	return Coord{lo, start, q.End[lo]}
}
func direct(v []uint32, x int64) Coord {
	lo, hi := 0, len(v)
	u := uint32(x)
	for lo < hi {
		m := (lo + hi) / 2
		if v[m] <= u {
			lo = m + 1
		} else {
			hi = m
		}
	}
	start := uint32(0)
	if lo > 0 {
		start = v[lo-1]
	}
	return Coord{lo, int64(start), int64(v[lo])}
}
func build(q Q, k int, maybeAbsolute bool) Idx {
	if maybeAbsolute && q.Total <= math.MaxUint32 {
		v := make([]uint32, len(q.End))
		for i, e := range q.End {
			v[i] = uint32(e)
		}
		return Idx{End32: v}
	}
	out := Idx{End32: make([]uint32, len(q.End)), Bases: make([]int64, 0, (len(q.End)+k-1)/k), Size: k}
	var b int64
	for i, e := range q.End {
		if e-b > math.MaxUint32 {
			panic("relative end too wide")
		}
		out.End32[i] = uint32(e - b)
		if i%k == k-1 || i == len(q.End)-1 {
			out.Bases = append(out.Bases, e)
			b = e
		}
	}
	return out
}
func blocks(z Idx, x int64) Coord {
	if z.Size == 0 {
		return direct(z.End32, x)
	}
	lo, hi := 0, len(z.Bases)
	for lo < hi {
		m := (lo + hi) / 2
		if z.Bases[m] <= x {
			lo = m + 1
		} else {
			hi = m
		}
	}
	b := int64(0)
	if lo > 0 {
		b = z.Bases[lo-1]
	}
	anchor := lo * z.Size
	g, h := anchor, min(anchor+z.Size, len(z.End32))
	u := uint32(x - b)
	for g < h {
		m := (g + h) / 2
		if z.End32[m] <= u {
			g = m + 1
		} else {
			h = m
		}
	}
	start := b
	if g > anchor {
		start += int64(z.End32[g-1])
	}
	return Coord{g, start, b + int64(z.End32[g])}
}

var sink uint64

func main() {
	for _, shift := range []int64{-1, 0, 1} {
		q := makeQ(16385, 2, 991)
		target := 1<<32 + shift
		q.Total = 0
		for i := range q.Len {
			q.Len[i] = 256 << 10
			if i == len(q.Len)-2 {
				q.Len[i] = 256<<10 - 2
			}
			if i == len(q.Len)-1 {
				q.Len[i] = uint32(target - q.Total)
			}
			q.Total += int64(q.Len[i])
			q.End[i] = q.Total
		}
		if q.Total != target {
			panic("bad exact total")
		}
		for _, v := range []Idx{build(q, 128, false), build(q, 128, true)} {
			for i, e := range q.End {
				if blocks(v, e-1) != stock(q, e-1) {
					panic("bad edge")
				}
				if i+1 < len(q.End) && blocks(v, e) != stock(q, e) {
					panic("bad next edge")
				}
			}
		}
	}
	fmt.Println("family,rows,total,seed,round,mode,lanebytes,queries,ns,signature")
	for _, n := range []int{16385, 65537} {
		for f := range 3 {
			for _, seed := range []int{13, 29} {
				q := makeQ(n, f, seed)
				z := []Idx{build(q, 32, true), build(q, 32, false), build(q, 128, true), build(q, 128, false)}
				for _, x := range q.Offset {
					ref := stock(q, x)
					for j, c := range z {
						if got := blocks(c, x); got != ref {
							panic(fmt.Sprint(n, f, seed, j, x, ref, got))
						}
					}
				}
				for r := range 7 {
					for i := range 6 {
						j := (r + i + seed) % 6
						runtime.GC()
						start := time.Now()
						var acc uint64
						var s Coord
						for _, x := range q.Offset {
							if j == 0 || j == 5 {
								s = stock(q, x)
							} else {
								s = blocks(z[j-1], x)
							}
							acc += uint64(s.Row) ^ uint64(s.Start) ^ uint64(s.End)
						}
						delta := time.Since(start).Nanoseconds()
						sink = acc
						capBytes := 8 * len(q.End)
						if j > 0 && j < 5 {
							capBytes = 4*len(z[j-1].End32) + 8*len(z[j-1].Bases)
						}
						fmt.Printf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", f, n, q.Total, seed, r, j, capBytes, len(q.Offset), delta, acc)
					}
				}
			}
		}
	}
	runtime.KeepAlive(sink)
}
