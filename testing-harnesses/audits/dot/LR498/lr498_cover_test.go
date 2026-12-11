package main

import "encoding/binary"

func lr498Cover(recs [][]byte, budget, hbits, stride int) []byte {
	const k, d = 1024, 8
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
	freq := make([]uint16, 1<<hbits) // records holding the d-mer (a record counts once)
	last := make([]uint16, 1<<hbits) // last record to count it, plus one
	buf := make([]byte, 0, n)
	for ri, r := range recs {
		for i := ri % stride; i+d <= len(r); i += stride {
			if h := hash(r[i:]); last[h] != uint16(ri+1) {
				last[h] = uint16(ri + 1)
				freq[h]++
			}
		}
		buf = append(buf, r...)
	}
	seg := last // reused: occurrences of each d-mer in the sliding segment
	clear(seg)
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
				if seg[h] == 0 {
					score += uint64(freq[h])
				}
				seg[h]++
				if i-lo >= k-d+1 {
					o := hash(buf[i-(k-d+1):])
					if seg[o]--; seg[o] == 0 {
						score -= uint64(freq[o])
					}
				}
				if i-lo >= k-d && score > best {
					best, at = score, i-(k-d)
				}
			}
			for i := max(lo, hi-k); i+d <= hi; i++ {
				seg[hash(buf[i:])] = 0
			}
			if at < 0 {
				continue
			}
			s := buf[at : at+k]
			for i := 0; i+d <= len(s); i++ {
				freq[hash(s[i:])] = 0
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
