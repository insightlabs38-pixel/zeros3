package main

import (
	"encoding/binary"
	"math/bits"
)

func ma1445SparseCover(recs [][]byte, budget int) []byte {
	const k, d = 1024, 8
	hbits := 20
	if budget > packDictMaxBytes {
		hbits = 22 // a larger sample needs a larger d-mer table
	}
	hash := func(b []byte) uint32 {
		return uint32(binary.LittleEndian.Uint64(b) * 0x9E3779B97F4A7C15 >> (64 - hbits))
	}
	if len(recs) >= 1<<16 {
		recs = recs[:1<<16-1]
	}
	n := 0
	for _, r := range recs {
		n += len(r)
	}
	if n < k || budget < 1<<10 {
		return nil
	}
	// Low bits count distinct records; high bits first track the last
	// record and later track multiplicity inside the current window.
	if n > 128<<10 {
		return coverPackDict(recs, budget)
	}
	sizeBits := bits.Len(uint(2*n - 1))
	table := make([]uint64, 1<<sizeBits)
	slot := func(h uint32) int {
		key := h + 1
		i := int(key * 0x9E3779B9 >> (32 - sizeBits))
		for {
			a := uint32(table[i] >> 32)
			if a == 0 || a == key {
				return i
			}
			i = (i + 1) & (len(table) - 1)
		}
	}
	get := func(h uint32) (int, uint32, bool) {
		i := slot(h)
		v := table[i]
		return i, uint32(v), v != 0
	}
	put := func(i int, h, v uint32) { table[i] = uint64(h+1)<<32 | uint64(v) }
	const freqMask uint32 = (1 << 16) - 1
	const segOne uint32 = 1 << 16
	buf := make([]byte, 0, n)
	for ri, r := range recs {
		for i := 0; i+d <= len(r); i++ {
			h := hash(r[i:])
			i, v, _ := get(h)
			if v>>16 != uint32(ri+1) {
				put(i, h, ((v&freqMask)+1)|(uint32(ri+1)<<16))
			}
		}
		buf = append(buf, r...)
	}
	for i, v := range table {
		table[i] = v &^ (uint64(0xffff) << 16)
	}
	dict := make([]byte, budget)
	tail := budget
	epochs := max(1, budget/k)
	size := max(k, len(buf)/epochs)
	for pass := 0; pass < 4 && tail > 0; pass++ {
		for e := 0; e < epochs && tail > 0; e++ {
			lo, hi := e*size, min(len(buf), (e+1)*size)
			if hi-lo < k {
				continue
			}
			var score, best uint64
			at := -1
			for i := lo; i+d <= hi; i++ {
				h := hash(buf[i:])
				if slot, v, ok := get(h); ok {
					if v < segOne {
						score += uint64(v)
					}
					put(slot, h, v+segOne)
				}
				if i-lo >= k-d+1 {
					h := hash(buf[i-(k-d+1):])
					if slot, v, ok := get(h); ok {
						v -= segOne
						if v < segOne {
							score -= uint64(v)
						}
						put(slot, h, v)
					}
				}
				if i-lo >= k-d && score > best {
					best, at = score, i-(k-d)
				}
			}
			for i := max(lo, hi-k); i+d <= hi; i++ {
				h := hash(buf[i:])
				if slot, v, ok := get(h); ok {
					put(slot, h, v&freqMask)
				}
			}
			if at < 0 {
				continue
			}
			s := buf[at : at+k]
			for i := 0; i+d <= len(s); i++ {
				h := hash(s[i:])
				if slot, v, ok := get(h); ok {
					put(slot, h, v&^freqMask)
				}
			}
			m := min(len(s), tail)
			copy(dict[tail-m:tail], s[len(s)-m:])
			tail -= m
		}
	}
	if budget-tail < 1<<10 {
		return nil
	}
	return dict[tail:]
}
