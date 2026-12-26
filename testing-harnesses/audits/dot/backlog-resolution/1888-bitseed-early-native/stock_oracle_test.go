package main

import (
	"math"
	"math/bits"
)

func stockGF2IndexSource1866(base []byte, cfg gf2MatchConfig) gf2Index {
	slots := len(base) * cfg.alignments / cfg.stride
	index := make(gf2Index, slots)
	gf2IndexSourceRange(index, base, 0, len(base), cfg)
	return index
}

func fullSeedHint1888(base []byte, cfg gf2MatchConfig, slots int) int {
	if slots < 1<<20 {
		return slots
	}
	const buckets = 1 << 16
	const sample = 128
	var seen [buckets / 64]uint64
	for start := 0; start+8 < len(base); start += cfg.stride {
		for shift := 0; shift < cfg.alignments; shift++ {
			h := gf2Word(base, start*8+shift)
			h ^= h >> 30
			h *= 0xbf58476d1ce4e5b9
			h ^= h >> 27
			h *= 0x94d049bb133111eb
			h ^= h >> 31
			if h&(sample-1) != 0 {
				continue
			}
			at := (h >> 7) & (buckets - 1)
			seen[at>>6] |= 1 << (at & 63)
		}
	}
	marked := 0
	for _, v := range seen {
		marked += bits.OnesCount64(v)
	}
	if marked == buckets {
		return slots
	}
	estimate := -buckets * math.Log1p(-float64(marked)/buckets) * sample
	// Only substantial repetition earns a smaller hint; retain margin for
	// the sampled estimate and let the normal map grow for any miss.
	if estimate <= float64(slots)/4 {
		return min(slots, max(4096, int(math.Ceil(estimate*1.25))))
	}
	return slots
}
