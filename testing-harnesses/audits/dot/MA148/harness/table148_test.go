package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

type tableScratch148 struct {
	lens [64]uint32
	sums [64][32]byte
	offs [64]int
}

func parsePackBlocks148(codec byte, stored []byte, storedLen int, logical uint32, scratch *tableScratch148, view bool) (packBlocks, error) {
	var b packBlocks
	if len(stored) < packBlockHeader {
		return b, fmt.Errorf("blocked payload header is truncated (%w)", errChunkCorrupt)
	}
	b.log, b.coder, b.dict = stored[0], stored[1], [32]byte(stored[4:36])
	n := int(binary.LittleEndian.Uint16(stored[2:4]))
	coder, minBlocks := packCoderDeflate, 2
	if codec == packCodecNative {
		coder, minBlocks = packCoderLZRC, 1
	} else if codec != packCodecBlocked {
		return b, fmt.Errorf("codec %d is not restartable (%w)", codec, errChunkCorrupt)
	}
	if b.log < packBlockMinLog || b.log > packBlockMaxLog || b.coder != coder || n < minBlocks || n != (int(logical)+b.size()-1)>>b.log {
		return b, fmt.Errorf("blocked payload header is invalid (%w)", errChunkCorrupt)
	}
	tbl := packBlockHeader + n*packBlockEntry
	if len(stored) < tbl {
		return b, fmt.Errorf("blocked payload table is truncated (%w)", errChunkCorrupt)
	}
	if !view {
		if scratch != nil && n <= len(scratch.lens) {
			b.lens, b.sums, b.offs = scratch.lens[:n], scratch.sums[:n], scratch.offs[:n]
		} else {
			b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)
		}
	}
	off := tbl
	for i := range n {
		e := stored[packBlockHeader+i*packBlockEntry:]
		l := binary.LittleEndian.Uint32(e)
		if !view {
			b.lens[i], b.sums[i], b.offs[i] = l, [32]byte(e[4:36]), off
		}
		lo, hi := b.blockSpan(i, logical)
		if k := int(l &^ packBlockRaw); l&packBlockRaw != 0 && k != hi-lo || l&packBlockRaw == 0 && (k == 0 || k >= hi-lo) {
			return b, fmt.Errorf("blocked payload block %d length is invalid (%w)", i, errChunkCorrupt)
		}
		off += int(l &^ packBlockRaw)
	}
	if off != storedLen {
		return b, fmt.Errorf("blocked payload blocks do not tile the record (%w)", errChunkCorrupt)
	}
	return b, nil
}

func proveTable148(stored []byte, logical uint32, sum [32]byte, dst *[]byte, dict packDictFunc, scratch *tableScratch148, view bool) error {
	codec := byte(packCodecBlocked)
	if e := checkPackLengths(codec, uint32(len(stored)), logical); e != nil {
		return fmt.Errorf("chunk %x: %w", sum, e)
	}
	b, e := parsePackBlocks148(codec, stored, len(stored), logical, scratch, view)
	if e != nil {
		return fmt.Errorf("chunk %x: %w", sum, e)
	}
	d, e := b.dictBytes(dict)
	if e != nil {
		return fmt.Errorf("chunk %x: %w", sum, e)
	}
	n := int(binary.LittleEndian.Uint16(stored[2:4]))
	off := packBlockHeader + n*packBlockEntry
	h := sha256.New()
	for i := 0; i < n; i++ {
		var l uint32
		var hash [32]byte
		if view {
			entry := stored[packBlockHeader+i*packBlockEntry:]
			l = binary.LittleEndian.Uint32(entry[:4])
			hash = [32]byte(entry[4:36])
		} else {
			l, hash = b.lens[i], b.sums[i]
			if off != b.offs[i] {
				return fmt.Errorf("internal block table offset mismatch")
			}
		}
		p := stored[off : off+int(l&^packBlockRaw)]
		off += len(p)
		if l&packBlockRaw != 0 {
			if sha256.Sum256(p) != hash {
				return fmt.Errorf("chunk %x: block %d is corrupt (%w)", sum, i, errChunkCorrupt)
			}
			h.Write(p)
			continue
		}
		lo, hi := b.blockSpan(i, logical)
		buf := packProofBuffer(dst, hi-lo, 0)
		if view {
			if e := inflateExact(buf, p, d.data); e != nil {
				return fmt.Errorf("chunk %x: block %d is malformed or does not end at the block length (%w)", sum, i, errChunkCorrupt)
			}
			if sha256.Sum256(buf) != hash {
				return fmt.Errorf("chunk %x: block %d is corrupt (%w)", sum, i, errChunkCorrupt)
			}
		} else if e := b.decodeBlock(i, p, d, buf, true, nil); e != nil {
			return fmt.Errorf("chunk %x: %w", sum, e)
		}
		h.Write(buf)
	}
	var got [32]byte
	h.Sum(got[:0])
	if got != sum {
		return fmt.Errorf("chunk %x is corrupt (%w)", sum, errChunkCorrupt)
	}
	return nil
}

func TestMA148ExactTables(t *testing.T) {
	for _, bl := range []uint8{12, 14, 16, 17} {
		for _, mix := range []bool{false, true} {
			original, stored, digest := fixtures147(t, bl, mix)
			for ci := 0; ci < 5; ci++ {
				b := append([]byte(nil), stored...)
				switch ci {
				case 1:
					b = b[:35]
				case 2:
					b[packBlockHeader+4] ^= 1
				case 3:
					for j := 0; j < 4; j++ {
						b[packBlockHeader+packBlockEntry+j] = 0
					}
				case 4:
					b = append(b, 0)
				}
				var a, work []byte
				var q tableScratch148
				want := proveBlockedPayload147(b, uint32(len(original)), digest, &a, nil)
				for j := 0; j < 2; j++ {
					got := proveTable148(b, uint32(len(original)), digest, &work, nil, &q, j == 1)
					if (want == nil) != (got == nil) || want != nil && want.Error() != got.Error() {
						t.Fatal("proof diagnostic differs", bl, mix, ci, j, want, got)
					}
				}
			}
		}
	}
}
func BenchmarkMA148Tables(b *testing.B) {
	for _, bl := range []uint8{12, 14, 16, 17} {
		for _, mix := range []bool{false, true} {
			body, wire, key := fixtures147(b, bl, mix)
			logical := uint32(len(body))
			for _, p := range []string{"own", "scratch", "view"} {
				b.Run(fmt.Sprintf("%d/%t/%s", bl, mix, p), func(b *testing.B) {
					var w []byte
					var q tableScratch148
					// Reserve decoded block memory before the timer to expose table cost.
					work := packProofBuffer(&w, 1<<bl, 0)
					if len(work) == 0 {
						b.Fatal("no scratch")
					}
					b.SetBytes(int64(logical))
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						var e error
						if p == "own" {
							e = proveBlockedPayload147(wire, logical, key, &w, nil)
						} else {
							e = proveTable148(wire, logical, key, &w, nil, &q, p == "view")
						}
						if e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}

func BenchmarkMA148Parse(b *testing.B) {
	for _, bl := range []uint8{12, 16, 17} {
		data, wire, _ := fixtures147(b, bl, false)
		for _, p := range []string{"own", "scratch", "view"} {
			b.Run(fmt.Sprintf("%d/%s", bl, p), func(b *testing.B) {
				var q tableScratch148
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					var h packBlocks
					var e error
					if p == "own" {
						h, e = parsePackBlocksCodec(packCodecBlocked, wire, len(wire), uint32(len(data)))
					} else {
						h, e = parsePackBlocks148(packCodecBlocked, wire, len(wire), uint32(len(data)), &q, p == "view")
					}
					if e != nil || h.log != bl {
						b.Fatal("parse changed", e)
					}
				}
			})
		}
	}
}
