package main

import "encoding/binary"

func ma1444PackedCover(recs [][]byte, budget int) []byte {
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
	table := make([]uint32, 1<<hbits)
	const freqMask uint32 = (1 << 16) - 1
	const segOne uint32 = 1 << 16
	buf := make([]byte, 0, n)
	for ri, r := range recs {
		for i := 0; i+d <= len(r); i++ {
			h := hash(r[i:])
			v := table[h]
			if v>>16 != uint32(ri+1) {
				table[h] = ((v & freqMask) + 1) | (uint32(ri+1) << 16)
			}
		}
		buf = append(buf, r...)
	}
	for i, v := range table {
		table[i] = v & freqMask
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
				v := table[h]
				if v < segOne {
					score += uint64(v)
				}
				table[h] = v + segOne
				if i-lo >= k-d+1 {
					o := hash(buf[i-(k-d+1):])
					v := table[o] - segOne
					if v < segOne {
						score -= uint64(v)
					}
					table[o] = v
				}
				if i-lo >= k-d && score > best {
					best, at = score, i-(k-d)
				}
			}
			for i := max(lo, hi-k); i+d <= hi; i++ {
				table[hash(buf[i:])] &= freqMask
			}
			if at < 0 {
				continue
			}
			s := buf[at : at+k]
			for i := 0; i+d <= len(s); i++ {
				table[hash(s[i:])] &^= freqMask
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
