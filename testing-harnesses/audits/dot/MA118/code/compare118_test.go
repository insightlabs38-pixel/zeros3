package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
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

func data118(t testing.TB) []heap118 {
	t.Helper()
	if os.Getenv("MA118_HEAPS") == "" {
		t.Skip("set MA118_HEAPS")
	}
	files, e := filepath.Glob(os.Getenv("MA118_HEAPS"))
	if e != nil || len(files) == 0 {
		t.Fatal(files, e)
	}
	var all []heap118
	for _, f := range files {
		file, e := os.Open(f)
		if e != nil {
			t.Fatal(e)
		}
		var x heap118
		e = gob.NewDecoder(file).Decode(&x)
		file.Close()
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, x)
	}
	return all
}

func TestMA118Exact(t *testing.T) {
	r := rand.New(rand.NewSource(118))
	for k := 0; k < 385; k++ {
		var n = k * 41
		if k >= 375 {
			n = maxEnds118 + k - 380
		}
		h := make([]byte, n)
		if k < 375 {
			for i := range h {
				if r.Intn(1+k%41) > 0 {
					h[i] = byte(1 + r.Intn(255))
				}
			}
		} else if k%2 != 0 && n > 0 {
			h[n-1] = 21
		}
		compare118(t, h, nil)
	}
	for _, x := range data118(t) {
		compare118(t, x.Raw, append(slices.Clone(x.Put), x.Get...))
	}
}
func compare118(t *testing.T, h []byte, trace []uint32) {
	t.Helper()
	a, ok := ends118(h, "stock")
	for _, m := range []string{"count", "index", "word", "hybrid"} {
		u, v := ends118(h, m)
		if v != ok || !slices.Equal(u, a) {
			t.Fatal(m, len(h), len(a), len(u))
		}
	}
	if !ok {
		return
	}
	var dir = directory118(a, len(h), 9)
	if len(trace) == 0 {
		for j := 0; j < min(512, len(h)+1); j++ {
			trace = append(trace, uint32(j*(len(h)+1)/min(512, len(h)+1)))
		}
		trace = append(trace, ^uint32(0))
	}
	for _, off := range trace {
		x, e := end118(h, a, nil, 0, 0, off)
		for _, w := range []int{8, 16, 32, 64} {
			u, ok := end118(h, a, nil, 0, w, off)
			v, ok2 := end118(h, a, dir, 9, w, off)
			if x != u || x != v || e != ok || e != ok2 {
				t.Fatal(len(h), off, w, x, u, v, e, ok, ok2)
			}
		}
	}
}

var result118 []uint32
var sum118 uint64

func BenchmarkMA118Heaps(b *testing.B) {
	for _, x := range data118(b) {
		a, ok := ends118(x.Raw, "stock")
		if !ok {
			b.Fatal(x.Name, "too many entries")
		}
		b.Run(x.Name, func(b *testing.B) {
			for _, m := range []string{"stock", "count", "index", "word", "hybrid"} {
				b.Run("prep/"+m, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						result118, _ = ends118(x.Raw, m)
					}
				})
			}
			for _, k := range []struct {
				name        string
				shift, scan int
			}{{"stock", 0, 0}, {"s8", 0, 8}, {"s16", 0, 16}, {"s32", 0, 32}, {"s64", 0, 64}, {"d8", 8, 0}, {"d9", 9, 0}, {"d10", 10, 0}, {"d9-s16", 9, 16}} {
				var dir []uint32
				if k.shift != 0 {
					dir = directory118(a, len(x.Raw), k.shift)
				}
				for j, q := range [][]uint32{x.Put, x.Get} {
					trace := q
					b.Run(fmt.Sprintf("trace%d/%s", j, k.name), func(b *testing.B) {
						b.ReportAllocs()
						var ss uint64
						for b.Loop() {
							for _, off := range trace {
								u, ok := end118(x.Raw, a, dir, k.shift, k.scan, off)
								if ok {
									ss += uint64(u)
								}
							}
						}
						sum118 = ss
					})
				}
			}
		})
	}
}
