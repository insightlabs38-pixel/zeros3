package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const one = uint64(1) << 63

type triple struct {
	a, b uint32
	typ  int8
}
type graph struct {
	name    string
	sha     [32]byte
	ids     []uint32
	edges   []triple
	off, to []uint32
}

func cmpT(a, b triple) int {
	if a.a != b.a {
		if a.a < b.a {
			return -1
		}
		return 1
	}
	if a.b != b.b {
		if a.b < b.b {
			return -1
		}
		return 1
	}
	return int(a.typ) - int(b.typ)
}
func parse(name string, raw []byte) graph {
	g := graph{name: name, sha: sha256.Sum256(raw)}
	ids := map[uint32]bool{}
	s := bufio.NewScanner(bytes.NewReader(raw))
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		f := strings.Fields(v)
		if len(f) != 3 {
			panic("source triple")
		}
		a, e := strconv.ParseUint(f[0], 10, 32)
		b, e2 := strconv.ParseUint(f[1], 10, 32)
		t, e3 := strconv.ParseInt(f[2], 10, 8)
		if e != nil || e2 != nil || e3 != nil || t < -1 || t > 2 {
			panic("source")
		}
		g.edges = append(g.edges, triple{uint32(a), uint32(b), int8(t)})
		ids[uint32(a)], ids[uint32(b)] = true, true
	}
	if s.Err() != nil {
		panic(s.Err())
	}
	for i := range ids {
		g.ids = append(g.ids, i)
	}
	slices.Sort(g.ids)
	slices.SortFunc(g.edges, cmpT)
	at := map[uint32]uint32{}
	for i, v := range g.ids {
		at[v] = uint32(i)
	}
	g.off = make([]uint32, len(g.ids)+1)
	for _, e := range g.edges {
		g.off[at[e.a]+1]++
	}
	for i := 1; i < len(g.off); i++ {
		g.off[i] += g.off[i-1]
	}
	g.to = make([]uint32, len(g.edges))
	for i, e := range g.edges {
		g.to[i] = at[e.b]
	}
	return g
}
func load(p string) []graph {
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
	r := tar.NewReader(z)
	var gs []graph
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		n := filepath.Base(h.Name)
		if !strings.HasPrefix(n, "as-caida") || !strings.HasSuffix(n, ".txt") {
			continue
		}
		b, e := io.ReadAll(r)
		if e != nil {
			panic(e)
		}
		gs = append(gs, parse(n, b))
	}
	slices.SortFunc(gs, func(a, b graph) int { return strings.Compare(a.name, b.name) })
	if len(gs) != 122 {
		panic(fmt.Sprint("actual windows ", len(gs)))
	}
	return gs
}

type mask5617 [2]uint64
type span5617 struct{ a, b int }

func (m mask5617) has(i int) bool { return i >= 0 && i < 122 && m[i>>6]&(uint64(1)<<uint(i&63)) != 0 }
func (m mask5617) spans() []span5617 {
	var out []span5617
	for i := 0; i < 122; {
		if !m.has(i) {
			i++
			continue
		}
		a := i
		for i < 122 && m.has(i) {
			i++
		}
		out = append(out, span5617{a, i})
	}
	return out
}
func code5617(m mask5617, mode int) []byte {
	if mode == 1 {
		return binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64([]byte{1}, m[0]), m[1])
	}
	s := m.spans()
	b := []byte{0}
	prev := 0
	for _, v := range s {
		b = binary.AppendUvarint(b, uint64(v.a-prev))
		b = binary.AppendUvarint(b, uint64(v.b-v.a))
		prev = v.b
	}
	return b
}
func decode5617(b []byte) mask5617 {
	if len(b) == 0 {
		panic("carrier")
	}
	var m mask5617
	if b[0] == 1 {
		if len(b) != 17 {
			panic("bitmap extent")
		}
		m[0] = binary.LittleEndian.Uint64(b[1:])
		m[1] = binary.LittleEndian.Uint64(b[9:])
		if m[1]>>58 != 0 {
			panic("bitmap bounds")
		}
		return m
	}
	if b[0] != 0 {
		panic("carrier kind")
	}
	b = b[1:]
	prev := 0
	for len(b) > 0 {
		a, n := binary.Uvarint(b)
		if n <= 0 || a > 122 {
			panic("start")
		}
		b = b[n:]
		l, n := binary.Uvarint(b)
		if n <= 0 || l == 0 || l > 122 {
			panic("length")
		}
		b = b[n:]
		start := prev + int(a)
		end := start + int(l)
		if end > 122 || start >= end || prev != 0 && start == prev {
			panic("canonical interval")
		}
		for i := start; i < end; i++ {
			m[i>>6] |= 1 << uint(i&63)
		}
		prev = end
	}
	return m
}
func select5617(b []byte, a, z int) int {
	if a < 0 || z < a || z > 122 {
		panic("query")
	}
	if b[0] == 1 {
		m := decode5617(b)
		n := 0
		for i := a; i < z; i++ {
			if m.has(i) {
				n++
			}
		}
		return n
	}
	b = b[1:]
	out, prev := 0, 0
	for len(b) > 0 {
		gap, n := binary.Uvarint(b)
		b = b[n:]
		l, n := binary.Uvarint(b)
		b = b[n:]
		lo := prev + int(gap)
		hi := lo + int(l)
		if lo >= z {
			break
		}
		out += max(0, min(hi, z)-max(lo, a))
		prev = hi
	}
	return out
}
func bitmapSelect5617(m mask5617, a, z int) int {
	n := 0
	for i := 0; i < 2; i++ {
		lo, hi := max(0, a-i*64), min(64, z-i*64)
		if lo >= hi {
			continue
		}
		var keep uint64 = ^uint64(0)
		if hi < 64 {
			keep = (uint64(1) << uint(hi)) - 1
		}
		keep &= ^((uint64(1) << uint(lo)) - 1)
		n += bits.OnesCount64(m[i] & keep)
	}
	return n
}
func main() {
	gs := load(os.Args[1])
	actual := map[triple]mask5617{}
	var axis []int64
	for i, g := range gs {
		date := strings.TrimSuffix(strings.TrimPrefix(g.name, "as-caida"), ".txt")
		t, e := time.Parse("20060102", date)
		if e != nil {
			panic(e)
		}
		axis = append(axis, t.Unix())
		for _, e := range g.edges {
			m := actual[e]
			m[i>>6] |= 1 << uint(i&63)
			actual[e] = m
		}
	}
	axis = append(axis, axis[len(axis)-1]+86400)
	if !slices.IsSorted(axis) {
		panic("axis")
	}
	keys := make([]triple, 0, len(actual))
	for k := range actual {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, cmpT)
	var abs, interval, bitmap, adaptive, chosen, spans int64
	var carriers [][]byte
	for _, k := range keys {
		m := actual[k]
		s := m.spans()
		spans += int64(len(s))
		abs += int64(len(s) * 16)
		i, b := code5617(m, 0), code5617(m, 1)
		interval += int64(len(i))
		bitmap += int64(len(b))
		z := i
		if len(b) < len(i) {
			z = b
			chosen++
		}
		adaptive += int64(len(z))
		if decode5617(i) != m || decode5617(b) != m || decode5617(z) != m {
			panic("bit identity")
		}
		carriers = append(carriers, z)
		// Exact actual-axis intervals, nonempty and ordered, reconstruct every observed membership.
		for _, v := range s {
			if axis[v.a] >= axis[v.b] {
				panic("time geometry")
			}
		}
	}
	rng := rand.New(rand.NewPCG(5617, 266))
	var baseN, packedN int64
	var baseNs, packedNs, bitmapNs int64
	for q := 0; q < 32; q++ {
		a := rng.IntN(122)
		z := min(122, a+1+rng.IntN(16))
		st := time.Now()
		for _, k := range keys {
			m := actual[k]
			n := 0
			for _, s := range m.spans() {
				n += max(0, min(s.b, z)-max(s.a, a))
			}
			baseN += int64(n)
		}
		baseNs += time.Since(st).Nanoseconds()
		st = time.Now()
		for i, k := range keys {
			n := select5617(carriers[i], a, z)
			if n != bitmapSelect5617(actual[k], a, z) {
				panic("selected interval exact")
			}
			packedN += int64(n)
		}
		packedNs += time.Since(st).Nanoseconds()
		st = time.Now()
		for _, k := range keys {
			_ = bitmapSelect5617(actual[k], a, z)
		}
		bitmapNs += time.Since(st).Nanoseconds()
	}
	if baseN != packedN {
		panic("aggregate")
	}
	fmt.Printf("sourceWindows122 uniqueEdges%d spans%d absoluteBytes%d axisListBytes%d bitmapBytes%d adaptiveBytes%d axisBytes%d bitmapChosen%d queries32 exactMembership%d baseNs%d comparedPackedNs%d bitmapLoopNs%d exact=yes\n", len(keys), spans, abs, interval, bitmap, adaptive, len(axis)*8, chosen, baseN, baseNs, packedNs, bitmapNs)
}
