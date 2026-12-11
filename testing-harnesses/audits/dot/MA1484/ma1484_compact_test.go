package main

import (
	"encoding/binary"
	"fmt"
)

type ma1484Table struct {
	log, coder uint8
	dict       [32]byte
	rows       []byte
	small      [8]int
	large      []int
}

func (b *ma1484Table) size() int { return 1 << b.log }
func (b *ma1484Table) blockSpan(i int, logical uint32) (int, int) {
	return i << b.log, min(int(logical), (i+1)<<b.log)
}
func (b *ma1484Table) entry(i int) (uint32, [32]byte, int) {
	e := b.rows[i*packBlockEntry:][:packBlockEntry]
	off := 0
	if b.large != nil {
		off = b.large[i]
	} else {
		off = b.small[i]
	}
	return binary.LittleEndian.Uint32(e), [32]byte(e[4:]), off
}
func ma1484Parse(codec byte, stored []byte, storedLen int, logical uint32) (ma1484Table, error) {
	var b ma1484Table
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
	b.rows = stored[packBlockHeader:tbl:tbl]
	if n > len(b.small) {
		b.large = make([]int, n)
	}
	off := tbl
	for i := range n {
		e := stored[packBlockHeader+i*packBlockEntry:]
		l := binary.LittleEndian.Uint32(e)
		if b.large != nil {
			b.large[i] = off
		} else {
			b.small[i] = off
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
