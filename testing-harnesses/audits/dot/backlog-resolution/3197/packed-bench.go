package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"
)

func stock(p []byte, i, bw int) uint64 {
	if bw == 0 {
		return 0
	}
	bit := i * bw
	left := bw
	var out uint64
	shift := 0
	for left > 0 {
		off := bit % 8
		take := min(left, 8-off)
		x := uint64(p[bit/8]>>uint(off)) & ((uint64(1) << uint(take)) - 1)
		out |= x << uint(shift)
		shift += take
		bit += take
		left -= take
	}
	return out
}
func indexed(p []byte, i, bw int) uint64 {
	if bw == 0 {
		return 0
	}
	bit := i * bw
	at, off := bit>>3, uint(bit&7)
	var x uint64
	if len(p)-at >= 8 {
		x = binary.LittleEndian.Uint64(p[at:])
		if bw+int(off) > 64 {
			x = (x >> off) | uint64(p[at+8])<<(64-off)
		} else {
			x >>= off
		}
	} else {
		var tmp [8]byte
		copy(tmp[:], p[at:])
		x = binary.LittleEndian.Uint64(tmp[:]) >> off
	}
	if bw < 64 {
		x &= (uint64(1) << uint(bw)) - 1
	}
	return x
}

type cursor struct {
	p    []byte
	at   int
	word uint64
	bits int
}

func (c *cursor) next(bw int) uint64 {
	if bw == 0 {
		return 0
	}
	if c.bits >= bw {
		x := c.word
		if bw < 64 {
			x &= (uint64(1) << uint(bw)) - 1
		}
		c.word >>= uint(bw)
		c.bits -= bw
		return x
	}
	x := c.word
	have := c.bits
	need := bw - have
	if len(c.p)-c.at >= 8 {
		c.word = binary.LittleEndian.Uint64(c.p[c.at:])
		c.at += 8
		c.bits = 64
	} else {
		var tmp [8]byte
		copy(tmp[:], c.p[c.at:])
		c.word = binary.LittleEndian.Uint64(tmp[:])
		c.bits = 8 * (len(c.p) - c.at)
		c.at = len(c.p)
	}
	y := c.word
	if need < 64 {
		y &= (uint64(1) << uint(need)) - 1
	}
	x |= y << uint(have)
	c.word >>= uint(need)
	c.bits -= need
	return x
}

type vec struct {
	p     []byte
	n, bw int
}

var sink uint64

func run(x []vec, mode, repeat int) uint64 {
	var s uint64
	for k := 0; k < repeat; k++ {
		for _, v := range x {
			switch mode {
			case 0:
				for j := 0; j < v.n; j++ {
					s += stock(v.p, j, v.bw)
				}
			case 1:
				for j := 0; j < v.n; j++ {
					s += indexed(v.p, j, v.bw)
				}
			case 2:
				c := cursor{p: v.p}
				for j := 0; j < v.n; j++ {
					s += c.next(v.bw)
				}
			}
		}
	}
	sink = s
	return s
}
func main() {
	runtime.GOMAXPROCS(1)
	m, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var rows []struct {
		File           string
		Width, NonNull int
	}
	if e = json.Unmarshal(m, &rows); e != nil {
		panic(e)
	}
	var vs []vec
	hist := map[int]int{}
	values := 0
	for _, r := range rows {
		p, e := os.ReadFile(filepath.Join(os.Args[1], r.File))
		if e != nil {
			panic(e)
		}
		vsize := 1 << p[2]
		cnt := (r.NonNull + vsize - 1) / vsize
		for i := 0; i < cnt; i++ {
			at := 7 + int(binary.LittleEndian.Uint32(p[7+i*4:]))
			n := min(vsize, r.NonNull-i*vsize)
			bw := int(p[at+4+r.Width])
			a := at + 5 + r.Width
			l := (n*bw + 7) / 8
			vs = append(vs, vec{p[a : a+l], n, bw})
			hist[bw] += n
			values += n
		}
	}
	for _, v := range vs {
		c := cursor{p: v.p}
		for j := 0; j < v.n; j++ {
			a := stock(v.p, j, v.bw)
			if indexed(v.p, j, v.bw) != a || c.next(v.bw) != a {
				panic("actual differential")
			}
		}
	}
	rng := rand.New(rand.NewSource(3197))
	synthetic := 0
	for bw := 0; bw <= 64; bw++ {
		for n := 1; n <= 129; n++ {
			p := make([]byte, (n*bw+7)/8)
			rng.Read(p)
			c := cursor{p: p}
			for j := 0; j < n; j++ {
				a := stock(p, j, bw)
				if indexed(p, j, bw) != a || c.next(bw) != a {
					panic(fmt.Sprintf("synthetic %d %d %d", bw, n, j))
				}
				synthetic++
			}
		}
	}
	times := make([][]float64, 3)
	const repeat = 120
	want := run(vs, 0, 1)
	for i := 0; i < 7; i++ {
		for _, mode := range []int{i % 3, (i + 1) % 3, (i + 2) % 3} {
			start := time.Now()
			got := run(vs, mode, repeat)
			if got != want*repeat {
				panic("benchmark checksum")
			}
			times[mode] = append(times[mode], float64(time.Since(start).Nanoseconds())/float64(values*repeat))
		}
	}
	for _, a := range times {
		sort.Float64s(a)
	}
	fmt.Printf("actual vectors=%d values=%d synthetic=%d exact; widths=%v\n", len(vs), values, synthetic, hist)
	fmt.Printf("ns/value medians stock=%.3f indexed=%.3f cursor=%.3f; samples=%v\n", times[0][3], times[1][3], times[2][3], times)
}
