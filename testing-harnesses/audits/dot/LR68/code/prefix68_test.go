package main

import (
	"bytes"
	"encoding/binary"
	"sort"
	"unsafe"
)

// External prototype: no production constructor, on-disk stream or default
// takes this path. All byte pools below own their memory independently.
type compact68 struct {
	k0, stride int
	widths     []uint8
	data       []byte
	ends       []uint32
	order      []uint32
	inverse    []uint32
	word       bool
	spill      []split68
	wide       []byte
	bucket     []uint32
	sub        []radix68
}
type split68 struct{ item, start uint32 }
type radix68 struct {
	parent uint8
	_      [3]byte
	pos    [17]uint32
}

func pack68(p *repIXPrefixIndex, mode string) *compact68 {
	q := &compact68{k0: p.k0, widths: append([]uint8(nil), p.widths...), order: append([]uint32(nil), p.order...),
		bucket: append([]uint32(nil), p.bucket...)}
	switch mode {
	case "fixed4", "radix4", "rank4", "rankword4":
		q.stride = 4
	case "fixed8":
		q.stride = 8
	case "ragged":
		q.stride = 0
	default:
		panic("unknown compact lane")
	}
	total, overN, overB := 0, 0, 0
	for _, w := range q.widths {
		n := min(int(w), 32)
		total += n
		if n > q.stride {
			overN++
			overB += n
		}
	}
	if mode == "rank4" || mode == "rankword4" {
		q.inverse = make([]uint32, len(q.order))
		for rank, id := range q.order {
			q.inverse[id] = uint32(rank)
		}
		q.word = mode == "rankword4" && overN == 0
	}
	if q.stride == 0 {
		q.ends = make([]uint32, len(q.widths)+1)
		q.data = make([]byte, 0, total)
		for i, w := range q.widths {
			q.data = append(q.data, p.ids[i][:min(int(w), 32)]...)
			q.ends[i+1] = uint32(len(q.data))
		}
	} else {
		q.data = make([]byte, len(q.widths)*q.stride)
		q.spill = make([]split68, 0, overN)
		q.wide = make([]byte, 0, overB)
		for i, w := range q.widths {
			b := p.ids[i][:]
			slot := i
			if q.inverse != nil {
				slot = int(q.inverse[i])
			}
			copy(q.data[slot*q.stride:(slot+1)*q.stride], b)
			if n := min(int(w), 32); n > q.stride {
				q.spill = append(q.spill, split68{uint32(i), uint32(len(q.wide))})
				q.wide = append(q.wide, b[:n]...)
			}
		}
	}
	if mode == "radix4" && len(q.bucket) > 0 {
		for x := 0; x < 256; x++ {
			j, end := int(q.bucket[x]), int(q.bucket[x+1])
			if end-j < 48 {
				continue
			}
			r := radix68{parent: uint8(x)}
			for k := 0; k < 16; k++ {
				r.pos[k] = uint32(j)
				for j < end && int(p.ids[p.order[j]][1]>>4) == k {
					j++
				}
			}
			r.pos[16] = uint32(end)
			q.sub = append(q.sub, r)
		}
	}
	return q
}

func stockBytes68(p *repIXPrefixIndex) int {
	return int(unsafe.Sizeof(*p)) + cap(p.ids)*32 + cap(p.order)*4 + cap(p.widths) + cap(p.bucket)*4
}
func (q *compact68) live() int {
	return int(unsafe.Sizeof(*q)) + cap(q.widths) + cap(q.data) + cap(q.ends)*4 + cap(q.order)*4 + cap(q.inverse)*4 + cap(q.wide) +
		cap(q.spill)*int(unsafe.Sizeof(split68{})) + cap(q.sub)*int(unsafe.Sizeof(radix68{})) + cap(q.bucket)*4
}

func (q *compact68) key(i uint32) []byte {
	if q.stride == 0 {
		return q.data[q.ends[i]:q.ends[i+1]]
	}
	n := min(32, int(q.widths[i]))
	if n <= q.stride {
		slot := i
		if q.inverse != nil {
			slot = q.inverse[i]
		}
		j := int(slot) * q.stride
		return q.data[j : j+q.stride]
	}
	j := sort.Search(len(q.spill), func(k int) bool { return q.spill[k].item >= i })
	return q.wide[q.spill[j].start : int(q.spill[j].start)+n]
}

func (q *compact68) rankKey(r int) []byte {
	i := q.order[r]
	if q.inverse != nil && int(q.widths[i]) <= q.stride {
		j := r * q.stride
		return q.data[j : j+q.stride]
	}
	return q.key(i)
}

func (q *compact68) Put(dst []byte, i uint32) ([]byte, error) {
	if uint64(i) >= uint64(len(q.widths)) {
		return dst, repIXbad("reference %d outside table of %d", i, len(q.widths))
	}
	w := int(q.widths[i])
	b := append(dst, q.key(i)[:min(w, 32)]...)
	if w > 32 {
		return b, repIXbad("identity not unique")
	}
	return b, nil
}

func (q *compact68) Get(b []byte) (uint32, []byte, error) {
	if q.k0 > 0 && len(b) >= q.k0 {
		lo, hi := 0, len(q.order)
		if len(q.bucket) > 0 {
			p := int(b[0])
			lo, hi = int(q.bucket[p]), int(q.bucket[p+1])
			if len(q.sub) > 0 && len(b) > 1 && hi-lo >= 48 {
				k := sort.Search(len(q.sub), func(k int) bool { return int(q.sub[k].parent) >= p })
				if k < len(q.sub) && int(q.sub[k].parent) == p {
					n := b[1] >> 4
					lo, hi = int(q.sub[k].pos[n]), int(q.sub[k].pos[n+1])
				}
			}
		}
		needle := b[:min(len(b), 32)]
		var j int
		if q.word {
			var buf [4]byte
			copy(buf[:], needle)
			v := binary.BigEndian.Uint32(buf[:])
			j = lo + sort.Search(hi-lo, func(k int) bool {
				return binary.BigEndian.Uint32(q.data[4*(lo+k):]) >= v
			})
		} else {
			j = lo + sort.Search(hi-lo, func(k int) bool {
				return bytes.Compare(q.rankKey(lo+k), needle) >= 0
			})
		}
		for k := max(lo, j-1); k <= j && k < hi; k++ {
			i := q.order[k]
			n := int(q.widths[i])
			if n <= 32 && n <= len(b) && bytes.Equal(q.key(i)[:n], b[:n]) {
				return i, b[n:], nil
			}
		}
	}
	return q.narrow(b)
}

func (q *compact68) narrow(b []byte) (uint32, []byte, error) {
	if len(b) < q.k0 {
		return 0, nil, repIXbad("reference stream truncated")
	}
	lo, hi := 0, len(q.order)
	for n := q.k0; n <= 32; n++ {
		if n > len(b) {
			return 0, nil, repIXbad("reference stream truncated")
		}
		// At n=k0 every candidate retains at least n bytes; for later
		// levels this is guaranteed by the prior non-singleton interval.
		// A width of 33 is represented by the full 32 debugging bytes.
		p := b[:n]
		l := lo + sort.Search(hi-lo, func(j int) bool {
			return bytes.Compare(q.rankKey(lo + j)[:n], p) >= 0
		})
		h := l + sort.Search(hi-l, func(j int) bool {
			return bytes.Compare(q.rankKey(l + j)[:n], p) > 0
		})
		if h-l == 1 {
			return q.order[l], b[n:], nil
		}
		if h == l {
			break
		}
		lo, hi = l, h
	}
	return 0, nil, repIXbad("reference to an unknown identity")
}
