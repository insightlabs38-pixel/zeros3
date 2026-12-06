package main

import (
	"math/rand"
	"testing"
)

func TestMA148RangeTableExact(t *testing.T) {
	rng := rand.New(rand.NewSource(148))
	for _, block := range []uint8{12, 14, 16, 17} {
		for _, mixed := range []bool{false, true} {
			original, stored, _ := fixtures147(t, block, mixed)
			logical := uint32(len(original))
			owned, e := parsePackBlocksCodec(packCodecBlocked, stored, len(stored), logical)
			must147(t, e)
			for q := 0; q < 512; q++ {
				lo := int64(rng.Intn(len(original)))
				hi := min(int64(len(original)), lo+1+int64(rng.Intn(1<<17)))
				k, l := lo>>owned.log, (hi-1)>>owned.log
				expectLo, expectHi := owned.offs[k], owned.offs[l]+int(owned.lens[l]&^packBlockRaw)
				req := blockRange148{lo: lo, hi: hi}
				_, e := parseBlockRanges148(packCodecBlocked, stored, len(stored), logical, true, &req)
				must147(t, e)
				if req.start != expectLo || req.end != expectHi {
					t.Fatal("physical span differs", block, mixed, q, req, expectLo, expectHi)
				}
			}
			for _, width := range []int{0, 1, packBlockHeader - 1, packBlockHeader + 1} {
				req := blockRange148{lo: 0, hi: 4096}
				_, want := parsePackBlocksCodec(packCodecBlocked, stored[:width], len(stored), logical)
				_, got := parseBlockRanges148(packCodecBlocked, stored[:width], len(stored), logical, true, &req)
				if want == nil || got == nil || want.Error() != got.Error() {
					t.Fatal("table status changed", width, want, got)
				}
			}
			req := blockRange148{lo: -1, hi: 4096}
			if _, e := parseBlockRanges148(packCodecBlocked, stored, len(stored), logical, true, &req); e == nil {
				t.Fatal("invalid demand")
			}
		}
	}
}
