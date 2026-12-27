package main

import (
	"bytes"
	"encoding/binary"
	"math/bits"
)

func stockArrayZstd2093(p []byte, checksum bool) []byte {
	out := binary.LittleEndian.AppendUint32(make([]byte, 0, len(p)/2+32), repZSmagicStd)
	n := uint64(len(p))
	var fcs []byte
	var code byte
	switch {
	case n < 256:
		fcs = []byte{byte(n)}
	case n < 65536+256:
		code, fcs = 1, binary.LittleEndian.AppendUint16(nil, uint16(n-256))
	case n < 1<<32:
		code, fcs = 2, binary.LittleEndian.AppendUint32(nil, uint32(n))
	default:
		code, fcs = 3, binary.LittleEndian.AppendUint64(nil, n)
	}
	fhd := code<<6 | 1<<5
	if checksum {
		fhd |= 1 << 2
	}
	out = append(append(out, fhd), fcs...)
	m := stockNewArrayMatcher2093(p)
	rep := [3]int{1, 4, 8} // the decoder's repeated offsets, which stay from block to block
	if len(p) == 0 {
		out = append(out, repZSblockHeader(true, repZSBlockRaw, 0)...)
	}
	for start := 0; start < len(p); {
		end := min(len(p), start+repZSmaxBlock)
		last := end == len(p)
		block := p[start:end]
		if same := bytes.Count(block, block[:1]) == len(block); same {
			out = append(append(out, repZSblockHeader(last, repZSBlockRLE, len(block))...), block[0])
			for i := start; i+4 <= end; i += 64 {
				m.insert(i)
			}
			start = end
			continue
		}
		before := rep
		var trip []repZSseqRec
		var lits []byte
		lit := start
		for i := start; i+4 <= end; {
			c, n := m.find(i, end, lit, rep[0])
			if n == 0 {
				m.insert(i)
				i += 1 + (i-lit)>>8 // faster over what does not repeat
				continue
			}
			for c > 0 && i > lit && p[c-1] == p[i-1] && n < arrayZstdMaxMatch { // back over literals
				c, i, n = c-1, i-1, n+1
			}
			off := i - c
			r := repZSseqRec{ll: uint32(i - lit), ml: uint32(n), of: uint32(off) + 3}
			if r.ll > 0 && off == rep[0] {
				r.of = 1
			} else {
				rep = [3]int{off, rep[0], rep[1]}
			}
			trip = append(trip, r)
			lits = append(lits, p[lit:i]...)
			for k := i; k < i+n && k+4 <= end; k += max(1, n/32) {
				m.insert(k)
			}
			i += n
			lit = i
		}
		lits = append(lits, p[lit:end]...)
		var comp []byte
		if body, err := arrayZstdBlock(lits, trip); err == nil && len(body) < len(block) && (len(trip) > 0 || len(lits) >= 64) {
			comp = body
		}
		if comp != nil {
			out = append(append(out, repZSblockHeader(last, repZSBlockCompressed, len(comp))...), comp...)
		} else {
			out = append(append(out, repZSblockHeader(last, repZSBlockRaw, len(block))...), block...)
			rep = before // a raw block leaves the decoder's offsets as they were
		}
		start = end
	}
	if checksum {
		x := repZSnewXXH64()
		x.write(p)
		out = binary.LittleEndian.AppendUint32(out, uint32(x.sum()))
	}
	return out
}

type stockArrayMatcher2093 struct {
	p    []byte
	head []int32
	prev []int32
	mask int
}

func stockNewArrayMatcher2093(p []byte) *stockArrayMatcher2093 {
	w := 1 << bits.Len(uint(max(len(p), 1)))
	w = min(w, arrayZstdWindow)
	m := &stockArrayMatcher2093{p: p, head: make([]int32, 1<<arrayZstdHashBits), prev: make([]int32, w), mask: w - 1}
	for i := range m.head {
		m.head[i] = -1
	}
	return m
}

func (m *stockArrayMatcher2093) hash(i int) uint32 {
	return binary.LittleEndian.Uint32(m.p[i:]) * 2654435761 >> (32 - arrayZstdHashBits)
}

func (m *stockArrayMatcher2093) insert(i int) {
	if i+4 > len(m.p) {
		return
	}
	h := m.hash(i)
	m.prev[i&m.mask] = m.head[h]
	m.head[h] = int32(i)
}

// find gives the source and length of the best match at i that ends by end, preferring the repeated offset rep while
// literals come before it; length 0: none of at least four bytes.
func (m *stockArrayMatcher2093) find(i, end, lit, rep int) (src, n int) {
	p := m.p
	limit := min(end-i, arrayZstdMaxMatch)
	length := func(c int) int {
		k := 0
		for k+8 <= limit {
			if x := binary.LittleEndian.Uint64(p[c+k:]) ^ binary.LittleEndian.Uint64(p[i+k:]); x != 0 {
				return k + bits.TrailingZeros64(x)/8
			}
			k += 8
		}
		for k < limit && p[c+k] == p[i+k] {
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
