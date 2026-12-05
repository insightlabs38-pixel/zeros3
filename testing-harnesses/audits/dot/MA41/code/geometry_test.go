package main

import (
	"bytes"
	"testing"
)

// Use the same source archive bytes for one-byte, interior, and cross-segment
// requests, including frame headers, skippable metadata and checksums.
func TestMA41RangeGeometry(t *testing.T) {
	for _, mode := range []string{"explicit", "model", "mixed"} {
		f := lr29Prepare(t, "mix-frames", mode)
		var block, checksum, header, skipped, fallback int
		for _, s := range f.sk.segs {
			switch s.block {
			case -3:
				skipped++
			case -2:
				checksum++
			case -1:
				header++
			default:
				block++
				if f.sk.s.Frames[s.frame].Blocks[s.block].Type == repZSBlockFallback {
					fallback++
				}
			}
			for _, delta := range []int64{-1, 0, 1, max(0, s.n-1)} {
				for _, n := range []int64{1, 17, 4096} {
					lo := s.off + delta
					if lo < 0 || lo >= int64(len(f.raw)) {
						continue
					}
					n = min(n, int64(len(f.raw))-lo)
					var dst bytes.Buffer
					if _, e := f.run(&dst, lo, n); e != nil || !bytes.Equal(dst.Bytes(), f.raw[lo:lo+n]) {
						t.Fatalf("mode=%s frame=%d block=%d range=%d:%d err=%v", mode, s.frame, s.block, lo, n, e)
					}
				}
			}
		}
		if header != 3 || skipped != 1 || checksum != 3 || block == 0 {
			t.Fatalf("did not exercise controls: frames=%d skip=%d checksum=%d block=%d", header, skipped, checksum, block)
		}
		t.Logf("MA41GEOMETRY mode=%s frames=%d skippable=%d checksum=%d blocks=%d fallback=%d", mode, header, skipped, checksum, block, fallback)
	}
}
