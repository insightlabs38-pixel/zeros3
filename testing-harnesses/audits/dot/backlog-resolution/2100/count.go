package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
)

const (
	arrayZstdWindow   = 1 << 22
	arrayZstdMaxMatch = 131074
	arrayZstdHashBits = 16
	arrayZstdDepth    = 8
)

type counts struct{ Calls, Words, Bytes, Visits, Early, Boundary int64 }
type oldMatcher struct {
	p     []byte
	head  []int32
	prev  []int32
	mask  int
	stats counts
}

func newOld(p []byte) *oldMatcher {
	w := 1 << bits.Len(uint(max(len(p), 1)))
	w = min(w, arrayZstdWindow)
	m := &oldMatcher{p: p, head: make([]int32, 1<<arrayZstdHashBits), prev: make([]int32, w), mask: w - 1}
	for i := range m.head {
		m.head[i] = -1
	}
	return m
}

func (m *oldMatcher) hash(i int) uint32 {
	return binary.LittleEndian.Uint32(m.p[i:]) * 2654435761 >> (32 - arrayZstdHashBits)
}

func (m *oldMatcher) insert(i int) {
	if i+4 > len(m.p) {
		return
	}
	h := m.hash(i)
	m.prev[i&m.mask] = m.head[h]
	m.head[h] = int32(i)
}

// find gives the source and length of the best match at i that ends by end, preferring the repeated offset rep while
// literals come before it; length 0: none of at least four bytes.
func (m *oldMatcher) find(i, end, lit, rep int) (src, n int) {
	p := m.p
	limit := min(end-i, arrayZstdMaxMatch)
	length := func(c int) int {
		m.stats.Calls++
		k := 0
		for k+8 <= limit {
			m.stats.Words++
			if x := binary.LittleEndian.Uint64(p[c+k:]) ^ binary.LittleEndian.Uint64(p[i+k:]); x != 0 {
				return k + bits.TrailingZeros64(x)/8
			}
			k += 8
		}
		for k < limit {
			m.stats.Bytes++
			if p[c+k] != p[i+k] {
				break
			}
			k++
		}
		return k
	}
	if i > lit && rep <= i && binary.LittleEndian.Uint32(p[i-rep:]) == binary.LittleEndian.Uint32(p[i:]) {
		src, n = i-rep, length(i-rep)
	}
	want := binary.LittleEndian.Uint32(p[i:])
	c := int(m.head[m.hash(i)])
	for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {
		m.stats.Visits++
		if binary.LittleEndian.Uint32(p[c:]) == want {
			if k := length(c); k > n+2 || n == 0 && k >= 4 {
				src, n = c, k
			}
		}
		next := int(m.prev[c&m.mask])
		if next >= c {
			break
		}
		c = next
	}
	if n < 4 {
		return 0, 0
	}
	return src, n
}

type optMatcher struct {
	p     []byte
	head  []int32
	prev  []int32
	mask  int
	stats counts
}

func newOpt(p []byte) *optMatcher {
	w := 1 << bits.Len(uint(max(len(p), 1)))
	w = min(w, arrayZstdWindow)
	m := &optMatcher{p: p, head: make([]int32, 1<<arrayZstdHashBits), prev: make([]int32, w), mask: w - 1}
	for i := range m.head {
		m.head[i] = -1
	}
	return m
}

func (m *optMatcher) hash(i int) uint32 {
	return binary.LittleEndian.Uint32(m.p[i:]) * 2654435761 >> (32 - arrayZstdHashBits)
}

func (m *optMatcher) insert(i int) {
	if i+4 > len(m.p) {
		return
	}
	h := m.hash(i)
	m.prev[i&m.mask] = m.head[h]
	m.head[h] = int32(i)
}

// find gives the source and length of the best match at i that ends by end, preferring the repeated offset rep while
// literals come before it; length 0: none of at least four bytes.
func (m *optMatcher) find(i, end, lit, rep int) (src, n int) {
	p := m.p
	limit := min(end-i, arrayZstdMaxMatch)
	length := func(c int) int {
		m.stats.Calls++
		k := 0
		for k+8 <= limit {
			m.stats.Words++
			if x := binary.LittleEndian.Uint64(p[c+k:]) ^ binary.LittleEndian.Uint64(p[i+k:]); x != 0 {
				return k + bits.TrailingZeros64(x)/8
			}
			k += 8
		}
		for k < limit {
			m.stats.Bytes++
			if p[c+k] != p[i+k] {
				break
			}
			k++
		}
		return k
	}
	if i > lit && rep <= i && binary.LittleEndian.Uint32(p[i-rep:]) == binary.LittleEndian.Uint32(p[i:]) {
		src, n = i-rep, length(i-rep)
	}
	want := binary.LittleEndian.Uint32(p[i:])
	c := int(m.head[m.hash(i)])
	for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {
		m.stats.Visits++
		if n > 0 && limit <= n+2 {
			m.stats.Early++
			break
		}
		if binary.LittleEndian.Uint32(p[c:]) == want {
			if n > 0 && p[c+n+2] != p[i+n+2] {
				m.stats.Boundary++
			} else {
				if k := length(c); k > n+2 || n == 0 && k >= 4 {
					src, n = c, k
				}
			}
		}
		next := int(m.prev[c&m.mask])
		if next >= c {
			break
		}
		c = next
	}
	if n < 4 {
		return 0, 0
	}
	return src, n
}

func main() {
	var m struct {
		Files []struct {
			File string
			Size int
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2093/numeric-manifest.json")
	if e != nil {
		panic(e)
	}
	if e = json.Unmarshal(b, &m); e != nil {
		panic(e)
	}
	for _, f := range m.Files {
		p, e := os.ReadFile(filepath.Join("/tmp/zs-resume/studies/2093/numeric", f.File))
		if e != nil {
			panic(e)
		}
		if len(p) < 4 {
			continue
		}
		a, b := newOld(p), newOpt(p)
		for i := 0; i+4 <= len(p); i++ {
			if i%13 == 0 {
				rep := 1
				if i > 16 {
					rep = 1 + i%16
				}
				lit := max(0, i-11)
				end := min(len(p), i+300+(i%211))
				s, n := a.find(i, end, lit, rep)
				ss, nn := b.find(i, end, lit, rep)
				if s != ss || n != nn {
					panic("exact matcher difference")
				}
			}
			a.insert(i)
			b.insert(i)
		}
		fmt.Printf("%s %d old=%+v opt=%+v\n", f.File, len(p), a.stats, b.stats)
	}
}
