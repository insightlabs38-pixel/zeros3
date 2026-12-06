package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sort"
	"testing"
)

const maxEnds118 = 1 << 18

func ends118(h []byte, mode string) ([]uint32, bool) {
	n := 0
	if mode == "stock" || mode == "index" || mode == "word" {
		for _, b := range h {
			if b == 0 {
				n++
				if n > maxEnds118 {
					return nil, false
				}
			}
		}
	} else {
		for at := 0; at < len(h); at += 16 << 10 {
			n += bytes.Count(h[at:min(len(h), at+(16<<10))], []byte{0})
			if n > maxEnds118 {
				return nil, false
			}
		}
	}
	a := make([]uint32, 0, n)
	if mode == "word" {
		j := 0
		for j+8 <= len(h) {
			v := binary.LittleEndian.Uint64(h[j:])
			if (v-0x0101010101010101)&^v&0x8080808080808080 != 0 {
				for k := 0; k < 8; k++ {
					if h[j+k] == 0 {
						a = append(a, uint32(j+k))
					}
				}
			}
			j += 8
		}
		for ; j < len(h); j++ {
			if h[j] == 0 {
				a = append(a, uint32(j))
			}
		}
	} else if mode == "index" || mode == "hybrid" && n <= len(h)/12 {
		for at := 0; at < len(h); {
			p := bytes.IndexByte(h[at:], 0)
			if p < 0 {
				break
			}
			at += p
			a = append(a, uint32(at))
			at++
		}
	} else {
		for i, b := range h {
			if b == 0 {
				a = append(a, uint32(i))
			}
		}
	}
	return a, true
}

func directory118(ends []uint32, lenHeap, shift int) []uint32 {
	size := lenHeap >> shift
	b := make([]uint32, size+2)
	at := 0
	for j := range b {
		f := uint32(j << shift)
		for at < len(ends) && ends[at] < f {
			at++
		}
		b[j] = uint32(at)
	}
	return b
}

func end118(h []byte, e, dir []uint32, shift, scan int, off uint32) (uint32, bool) {
	if uint64(off) >= uint64(len(h)) {
		return 0, false
	}
	if scan != 0 {
		hi := min(len(h), int(off)+scan)
		if n := bytes.IndexByte(h[off:hi], 0); n >= 0 {
			return off + uint32(n), true
		}
	}
	lo, hi := 0, len(e)
	if dir != nil {
		i := int(off) >> shift
		lo, hi = int(dir[i]), min(len(e), int(dir[i+1])+1)
	}
	j := lo + sort.Search(hi-lo, func(i int) bool { return e[lo+i] >= off })
	if j >= len(e) {
		return 0, false
	}
	return e[j], true
}

var stressEnds118 []uint32
var stressOK118 bool

func BenchmarkMA118Density(b *testing.B) {
	for _, x := range []struct{ n, stride int }{{64 << 10, 2}, {64 << 10, 20}, {1 << 20, 31}, {8 << 20, 97}, {8 << 20, 4096}, {1 << 20, 1}} {
		h := bytes.Repeat([]byte("n"), x.n)
		for i := x.stride - 1; i < len(h); i += x.stride {
			h[i] = 0
		}
		for _, mode := range []string{"stock", "count", "index", "word", "hybrid"} {
			b.Run(fmt.Sprintf("%d-%d/%s", x.n, x.stride, mode), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					stressEnds118, stressOK118 = ends118(h, mode)
				}
			})
		}
	}
}
