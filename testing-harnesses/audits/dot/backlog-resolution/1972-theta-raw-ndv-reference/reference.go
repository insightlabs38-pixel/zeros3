// Independent zero-dependency bottom-k Theta reference. Test-only, not an Iceberg Alpha writer.
package main

import (
	"bufio"
	"container/heap"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

func fmix(h uint64) uint64 {
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}
func murmur(b []byte, seed uint64) uint64 {
	const c1 uint64 = 0x87c37b91114253d5
	const c2 uint64 = 0x4cf5ad432745937f
	h1, h2 := seed, seed
	n := uint64(len(b))
	for len(b) >= 16 {
		k1 := binary.LittleEndian.Uint64(b)
		k2 := binary.LittleEndian.Uint64(b[8:])
		b = b[16:]
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
		h1 = bits.RotateLeft64(h1, 27)
		h1 += h2
		h1 = h1*5 + 0x52dce729
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
		h2 = bits.RotateLeft64(h2, 31)
		h2 += h1
		h2 = h2*5 + 0x38495ab5
	}
	var k1, k2 uint64
	for i, x := range b {
		if i < 8 {
			k1 |= uint64(x) << uint(8*i)
		} else {
			k2 |= uint64(x) << uint(8*(i-8))
		}
	}
	if len(b) > 8 {
		k2 *= c2
		k2 = bits.RotateLeft64(k2, 33)
		k2 *= c1
		h2 ^= k2
	}
	if len(b) > 0 {
		k1 *= c1
		k1 = bits.RotateLeft64(k1, 31)
		k1 *= c2
		h1 ^= k1
	}
	h1 ^= n
	h2 ^= n
	h1 += h2
	h2 += h1
	h1 = fmix(h1)
	h2 = fmix(h2)
	return h1 + h2
}

type maxHeap []uint64

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxHeap) Push(x any)        { *h = append(*h, x.(uint64)) }
func (h *maxHeap) Pop() any          { a := *h; x := a[len(a)-1]; *h = a[:len(a)-1]; return x }

const maxTheta = uint64(math.MaxInt64)

type sketch struct {
	k     int
	theta uint64
	empty bool
	h     maxHeap
	seen  map[uint64]bool
}

func newSketch(k int) *sketch {
	return &sketch{k: k, theta: maxTheta, empty: true, seen: make(map[uint64]bool)}
}
func (s *sketch) addHash(h uint64) {
	s.empty = false
	if h == 0 || h >= s.theta || s.seen[h] {
		return
	}
	if len(s.h) < s.k {
		heap.Push(&s.h, h)
		s.seen[h] = true
		return
	}
	if h >= s.h[0] {
		s.theta = h
		return
	}
	old := s.h[0]
	delete(s.seen, old)
	s.theta = old
	s.h[0] = h
	s.seen[h] = true
	heap.Fix(&s.h, 0)
}
func (s *sketch) add(b []byte) {
	if len(b) > 0 {
		s.addHash(murmur(b, 9001) >> 1)
	}
}
func (s *sketch) merge(v *sketch) {
	if v.empty {
		return
	}
	s.empty = false
	if v.theta < s.theta {
		s.theta = v.theta
		for len(s.h) > 0 && s.h[0] >= s.theta {
			delete(s.seen, heap.Pop(&s.h).(uint64))
		}
	}
	for _, h := range v.h {
		s.addHash(h)
	}
}
func (s *sketch) entries() []uint64 { a := slices.Clone([]uint64(s.h)); slices.Sort(a); return a }
func (s *sketch) estimate() float64 {
	if s.empty {
		return 0
	}
	return float64(len(s.h)) * float64(maxTheta) / float64(s.theta)
}
func (s *sketch) encode() []byte {
	pre := 2
	flag := byte(0x1a)
	if s.empty {
		pre = 1
		flag |= 4
	} else if s.theta != maxTheta {
		pre = 3
	} else if len(s.h) == 1 {
		pre = 1
	}
	b := make([]byte, 8*pre+8*len(s.h))
	b[0] = byte(pre)
	b[1] = 3
	b[2] = 3
	b[5] = flag
	binary.LittleEndian.PutUint16(b[6:], 0x93cc)
	if pre >= 2 {
		binary.LittleEndian.PutUint32(b[8:], uint32(len(s.h)))
	}
	if pre == 3 {
		binary.LittleEndian.PutUint64(b[16:], s.theta)
	}
	for i, h := range s.entries() {
		binary.LittleEndian.PutUint64(b[8*(pre+i):], h)
	}
	return b
}
func parse(b []byte, k int) (*sketch, error) {
	bad := func() (*sketch, error) {
		return nil, fmt.Errorf("unsupported compact v3 ordered little-endian geometry")
	}
	if len(b) < 8 || b[1] != 3 || b[2] != 3 || b[3] != 0 || b[4] != 0 || binary.LittleEndian.Uint16(b[6:]) != 0x93cc || b[5]&^byte(4) != 0x1a {
		return bad()
	}
	s := newSketch(k)
	pre := int(b[0])
	count := 0
	switch pre {
	case 1:
		if b[5]&4 != 0 {
			if len(b) != 8 {
				return bad()
			}
			return s, nil
		}
		count = 1
	case 2, 3:
		if len(b) < 8*pre || b[5]&4 != 0 {
			return bad()
		}
		count = int(binary.LittleEndian.Uint32(b[8:]))
		if pre == 3 {
			s.theta = binary.LittleEndian.Uint64(b[16:])
			if s.theta == 0 || s.theta >= maxTheta {
				return bad()
			}
		} else if count < 2 {
			return bad()
		}
	default:
		return bad()
	}
	if count > (len(b)-8*pre)/8 || len(b) != 8*(pre+count) {
		return bad()
	}
	s.empty = false
	var prev uint64
	for i := 0; i < count; i++ {
		h := binary.LittleEndian.Uint64(b[8*(pre+i):])
		if h <= prev || h >= s.theta {
			return bad()
		}
		prev = h
		s.addHash(h)
	}
	return s, nil
}
func check(e error) {
	if e != nil {
		panic(e)
	}
}
func read(p string, fn func([]byte)) {
	f, e := os.Open(p)
	check(e)
	defer f.Close()
	r := bufio.NewReader(f)
	var b []byte
	for {
		var n uint32
		e = binary.Read(r, binary.LittleEndian, &n)
		if e == io.EOF {
			return
		}
		check(e)
		if n > 64<<20 {
			panic("source value bound")
		}
		if cap(b) < int(n) {
			b = make([]byte, n)
		} else {
			b = b[:n]
		}
		_, e = io.ReadFull(r, b)
		check(e)
		fn(b)
	}
}
func main() {
	if len(os.Args) < 4 {
		panic("input path output dir k")
	}
	p, o := os.Args[1], os.Args[2]
	k, e := strconv.Atoi(os.Args[3])
	check(e)
	check(os.MkdirAll(o, 0700))
	a, m := newSketch(k), newSketch(k)
	parts := make([]*sketch, 7)
	for i := range parts {
		parts[i] = newSketch(k)
	}
	n := 0
	truth := map[string]bool{}
	read(p, func(b []byte) {
		if len(b) > 0 {
			truth[string(b)] = true
		}
		a.add(b)
		parts[n%len(parts)].add(b)
		n++
	})
	for _, x := range parts {
		m.merge(x)
	}
	if a.theta != m.theta || !slices.Equal(a.entries(), m.entries()) {
		panic("partition union not deterministic")
	}
	b := a.encode()
	v, e := parse(b, k)
	check(e)
	if !slices.Equal(a.entries(), v.entries()) || a.theta != v.theta || a.empty != v.empty {
		panic("roundtrip")
	}
	check(os.WriteFile(filepath.Join(o, "native.sketch"), b, 0600))
	for i, x := range parts {
		check(os.WriteFile(filepath.Join(o, fmt.Sprintf("part-%d.sketch", i)), x.encode(), 0600))
	}
	if len(os.Args) > 4 {
		ext, e := os.ReadFile(os.Args[4])
		check(e)
		v, e := parse(ext, 1<<22)
		check(e)
		if len(truth) <= k && (v.theta != maxTheta || !slices.Equal(v.entries(), a.entries())) {
			panic("external exact hash identity")
		}
		common := min(v.theta, a.theta)
		filter := func(s *sketch) []uint64 { a := s.entries(); i, _ := slices.BinarySearch(a, common); return a[:i] }
		if !slices.Equal(filter(a), filter(v)) {
			panic("external samples differ below common theta")
		}
	}
	check(json.NewEncoder(os.Stdout).Encode(map[string]any{"rows": n, "truth": len(truth), "retained": len(a.h), "theta": a.theta, "estimate": a.estimate(), "bytes": len(b), "merge_exact": true}))
}
