package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"hash/crc64"
	"math"
)

var xzBad = errors.New("unsupported or inconsistent embedded XZ stream")

type xzBlock struct {
	start, end, decoded, dict int
	check                     []byte
}
type xzFrame struct {
	kind   byte
	blocks []xzBlock
}

func xzVLI(b []byte, p *int) (uint64, error) {
	var n uint64
	for i := 0; i < 9; i++ {
		if *p >= len(b) {
			return 0, xzBad
		}
		x := b[*p]
		*p++
		n |= uint64(x&127) << uint(7*i)
		if x&128 == 0 {
			if i > 0 && x == 0 {
				return 0, xzBad
			}
			return n, nil
		}
	}
	return 0, xzBad
}
func xzZeros(b []byte) bool {
	for _, x := range b {
		if x != 0 {
			return false
		}
	}
	return true
}
func xzParse(b []byte, want, maxDict, maxBlocks int) (xzFrame, error) {
	var f xzFrame
	if want < 0 || maxDict < 0 || maxBlocks < 0 || len(b) < 24 || len(b)%4 != 0 || !bytes.Equal(b[:6], []byte{0xfd, '7', 'z', 'X', 'Z', 0}) || b[6] != 0 || crc32.ChecksumIEEE(b[6:8]) != binary.LittleEndian.Uint32(b[8:12]) {
		return f, xzBad
	}
	f.kind = b[7]
	checkSize := 0
	switch f.kind {
	case 0:
	case 1:
		checkSize = 4
	case 4:
		checkSize = 8
	case 10:
		checkSize = 32
	default:
		return f, xzBad
	}
	footer := b[len(b)-12:]
	if !bytes.Equal(footer[10:], []byte{'Y', 'Z'}) || !bytes.Equal(footer[8:10], b[6:8]) || crc32.ChecksumIEEE(footer[4:10]) != binary.LittleEndian.Uint32(footer[:4]) {
		return f, xzBad
	}
	indexSize := (uint64(binary.LittleEndian.Uint32(footer[4:8])) + 1) * 4
	if indexSize > uint64(len(b)-24) {
		return f, xzBad
	}
	iat := len(b) - 12 - int(indexSize)
	idx := b[iat : len(b)-12]
	if len(idx) < 8 || idx[0] != 0 || crc32.ChecksumIEEE(idx[:len(idx)-4]) != binary.LittleEndian.Uint32(idx[len(idx)-4:]) {
		return f, xzBad
	}
	idx = idx[:len(idx)-4]
	p := 1
	count, e := xzVLI(idx, &p)
	if e != nil || count > uint64(maxBlocks) || count > uint64((len(idx)-p)/2) {
		return f, xzBad
	}
	at, total := 12, 0
	for k := uint64(0); k < count; k++ {
		unp, e := xzVLI(idx, &p)
		if e != nil {
			return f, e
		}
		dec, e := xzVLI(idx, &p)
		if e != nil || dec > uint64(want-total) || unp > uint64(iat-at) || unp < 8+uint64(checkSize) {
			return f, xzBad
		}
		padded := (unp + 3) &^ uint64(3)
		if padded > uint64(iat-at) || at >= iat {
			return f, xzBad
		}
		end := at + int(padded)
		hs := (int(b[at]) + 1) * 4
		if b[at] == 0 || hs < 8 || uint64(hs+checkSize) >= unp {
			return f, xzBad
		}
		h := b[at : at+hs]
		if crc32.ChecksumIEEE(h[:hs-4]) != binary.LittleEndian.Uint32(h[hs-4:]) || h[1]&0x3f != 0 {
			return f, xzBad
		}
		payload := int(unp) - hs - checkSize
		hp := 2
		hdr := h[:hs-4]
		if h[1]&0x40 != 0 {
			v, e := xzVLI(hdr, &hp)
			if e != nil || v != uint64(payload) {
				return f, xzBad
			}
		}
		if h[1]&0x80 != 0 {
			v, e := xzVLI(hdr, &hp)
			if e != nil || v != dec {
				return f, xzBad
			}
		}
		id, e := xzVLI(hdr, &hp)
		if e != nil || id != 0x21 {
			return f, xzBad
		}
		n, e := xzVLI(hdr, &hp)
		if e != nil || n != 1 || hp >= len(hdr) {
			return f, xzBad
		}
		prop := uint(hdr[hp])
		hp++
		if prop > 28 || !xzZeros(hdr[hp:]) {
			return f, xzBad
		}
		dict := int64(2|prop&1) << uint(prop/2+11)
		if dict > int64(maxDict) || dict > math.MaxInt {
			return f, xzBad
		}
		ps, pe := at+hs, at+hs+payload
		if b[pe-1] != 0 || !xzZeros(b[pe:end-checkSize]) {
			return f, xzBad
		}
		f.blocks = append(f.blocks, xzBlock{ps, pe, int(dec), int(dict), b[end-checkSize : end]})
		total += int(dec)
		at = end
	}
	if at != iat || total != want || len(idx)-p > 3 || !xzZeros(idx[p:]) {
		return f, xzBad
	}
	return f, nil
}

var xzCRC = crc64.MakeTable(crc64.ECMA)

func xzCheck(kind byte, data, check []byte) bool {
	switch kind {
	case 0:
		return len(check) == 0
	case 1:
		return len(check) == 4 && crc32.ChecksumIEEE(data) == binary.LittleEndian.Uint32(check)
	case 4:
		return len(check) == 8 && crc64.Checksum(data, xzCRC) == binary.LittleEndian.Uint64(check)
	case 10:
		h := sha256.Sum256(data)
		return bytes.Equal(h[:], check)
	}
	return false
}
