package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type bloomProbe3252 struct {
	Hash  uint64
	Block uint32
	May   bool
}
type bloomReceipt3252 struct {
	Offset, HeaderBytes, BitsetBytes, DeclaredLength, WireRead int64
	HeaderSHA                                                  [32]byte
	Probes                                                     []bloomProbe3252
	Blocks                                                     int
}
type bloomLimits3252 struct {
	wire, filter, queryBytes int64
	header, queries          int
}
type bloomReader3252 struct {
	r    io.ReaderAt
	left int64
}

func (r *bloomReader3252) ReadAt(p []byte, off int64) (int, error) {
	if int64(len(p)) > r.left {
		return 0, fmt.Errorf("Bloom source budget")
	}
	r.left -= int64(len(p))
	return r.r.ReadAt(p, off)
}
func bloomHeader3252(b []byte) (int64, int, error) {
	r := repTCNewReader(b, repTCLimits{})
	seen := map[int16]bool{}
	var n int64
	empty := func(r *repTCReader) error {
		return r.Struct(func(_ int16, _ repTCType) error { return fmt.Errorf("unsupported Bloom union empty type") })
	}
	e := r.Struct(func(id int16, t repTCType) error {
		if seen[id] || id < 1 || id > 4 {
			return fmt.Errorf("unsupported Bloom header fields")
		}
		seen[id] = true
		if id == 1 {
			if t != repTCI32 {
				return fmt.Errorf("Bloom length type")
			}
			v, e := r.I32()
			n = int64(v)
			return e
		}
		if t != repTCStruct {
			return fmt.Errorf("Bloom union type")
		}
		count := 0
		err := r.Struct(func(k int16, t repTCType) error {
			count++
			if count != 1 || k != 1 || t != repTCStruct {
				return fmt.Errorf("Bloom algorithm/hash/compression profile")
			}
			return empty(r)
		})
		if err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("Bloom union absent")
		}
		return nil
	})
	if e != nil {
		return 0, 0, e
	}
	if len(seen) != 4 || n < 32 || n%32 != 0 || n/32 >= 1<<31 {
		return 0, 0, fmt.Errorf("Bloom bitset geometry")
	}
	return n, r.Pos(), nil
}
func bloomQuery3252(r io.ReaderAt, size int64, group, column int, queries [][]byte, l bloomLimits3252) (bloomReceipt3252, error) {
	var out bloomReceipt3252
	fail := func(e error) (bloomReceipt3252, error) { return bloomReceipt3252{}, e }
	if l.wire <= 0 || l.filter < 32 || l.header <= 0 || l.queries < 0 || l.queryBytes < 0 || len(queries) > l.queries || group < 0 || column < 0 {
		return fail(fmt.Errorf("Bloom budget"))
	}
	var total int64
	for _, q := range queries {
		if int64(len(q)) > l.queryBytes-total {
			return fail(fmt.Errorf("Bloom query input budget"))
		}
		total += int64(len(q))
	}
	rd := &bloomReader3252{r, l.wire}
	f, e := repPQOpen(rd, size, repPQLimits{})
	if e != nil {
		return fail(e)
	}
	if group >= len(f.RowGroups) || column >= len(f.Columns) {
		return fail(fmt.Errorf("Bloom column selection"))
	}
	c := f.RowGroups[group].Chunks[column]
	off, decl := c.Bloom[0], c.Bloom[1]
	if off < 4 || off >= f.FooterOff {
		return fail(fmt.Errorf("Bloom absent/offset"))
	}
	var n int64
	var h int
	var meta []byte
	for want := min(32, l.header); ; want = min(want*4, l.header) {
		extent := min(int64(want), f.FooterOff-off)
		if decl >= 0 {
			extent = min(extent, decl)
		}
		if extent <= 0 || extent > rd.left {
			return fail(fmt.Errorf("Bloom header extent/budget"))
		}
		meta = make([]byte, int(extent))
		if e = repPQreadFull(rd, meta, off); e != nil {
			return fail(e)
		}
		n, h, e = bloomHeader3252(meta)
		if e == nil {
			break
		}
		if !errors.Is(e, repTCErrShort) || want >= l.header || extent < int64(want) {
			return fail(e)
		}
	}
	length := int64(h) + n
	if n > l.filter || length > f.FooterOff-off || decl >= 0 && decl != length {
		return fail(fmt.Errorf("Bloom filter extent/budget"))
	}
	for _, g := range f.RowGroups {
		for _, q := range g.Chunks {
			if off < q.End && off+length > q.Start {
				return fail(fmt.Errorf("Bloom overlaps page data"))
			}
			for _, p := range [][2]int64{q.ColIdx, q.OffIdx} {
				if p[0] >= 0 && p[1] > 0 && off < p[0]+p[1] && off+length > p[0] {
					return fail(fmt.Errorf("Bloom overlaps page index"))
				}
			}
		}
	}
	salts := [8]uint32{0x47b6137b, 0x44974d91, 0x8824ad5b, 0xa2b7289d, 0x705495c7, 0x2df1424b, 0x9efc4947, 0x5c6bfb31}
	blocks := map[uint32][32]byte{}
	out = bloomReceipt3252{Offset: off, HeaderBytes: int64(h), BitsetBytes: n, DeclaredLength: decl, HeaderSHA: sha256.Sum256(meta[:h])}
	for _, q := range queries {
		hash := repZSnewXXH64()
		hash.write(q)
		v := hash.sum()
		block := uint32(((v >> 32) * uint64(n/32)) >> 32)
		data, ok := blocks[block]
		if !ok {
			if e = repPQreadFull(rd, data[:], off+int64(h)+32*int64(block)); e != nil {
				return fail(e)
			}
			blocks[block] = data
		}
		may := true
		for j, s := range salts {
			mask := uint32(1) << ((uint32(v) * s) >> 27)
			if binary.LittleEndian.Uint32(data[4*j:])&mask == 0 {
				may = false
				break
			}
		}
		out.Probes = append(out.Probes, bloomProbe3252{v, block, may})
	}
	out.Blocks = len(blocks)
	out.WireRead = l.wire - rd.left
	return out, nil
}
