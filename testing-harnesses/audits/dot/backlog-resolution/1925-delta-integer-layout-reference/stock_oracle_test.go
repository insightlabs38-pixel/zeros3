package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// Test-only exact integer-delta layout: original varint header, each original block
// header and the final partial miniblock's non-value padding. Values themselves
// are canonical native-width words. No persisted ZeroS3 format is introduced.
type intHeader1925 struct {
	block, minis, count, pos int
	first                    uint64
}

func maskInt1925(v uint64, width int) uint64 {
	if width == 4 {
		return uint64(uint32(v))
	}
	return v
}
func intHeaderRead1925(b []byte, width int) (intHeader1925, error) {
	var h intHeader1925
	if width != 4 && width != 8 {
		return h, fmt.Errorf("integer width")
	}
	pos := 0
	uv := func() (uint64, bool) {
		v, n := binary.Uvarint(b[pos:])
		if n <= 0 {
			return 0, false
		}
		pos += n
		return v, true
	}
	blk, k := uv()
	if !k || blk == 0 || blk > 65536 || blk%128 != 0 {
		return h, fmt.Errorf("integer block")
	}
	mini, k := uv()
	if !k || mini == 0 || mini > blk || blk%mini != 0 || (blk/mini)%32 != 0 {
		return h, fmt.Errorf("integer miniblocks")
	}
	count, k := uv()
	if !k || count > repPQMaxPageValues {
		return h, fmt.Errorf("integer count")
	}
	first, n := binary.Varint(b[pos:])
	if n <= 0 {
		return h, fmt.Errorf("integer first")
	}
	pos += n
	return intHeader1925{int(blk), int(mini), int(count), pos, maskInt1925(uint64(first), width)}, nil
}
func appendField1925(out, x []byte) []byte {
	out = binary.AppendUvarint(out, uint64(len(x)))
	return append(out, x...)
}
func takeField1925(b *[]byte) ([]byte, error) {
	n, k := binary.Uvarint(*b)
	if k <= 0 || n > uint64(len(*b)-k) {
		return nil, fmt.Errorf("layout field")
	}
	v := (*b)[k : k+int(n)]
	*b = (*b)[k+int(n):]
	return v, nil
}
func readBits1925(b []byte, pos, w int) uint64 {
	var v uint64
	for k := 0; k < w; k++ {
		v |= uint64((b[(pos+k)/8]>>((pos+k)%8))&1) << k
	}
	return v
}
func writeBits1925(b []byte, pos, w int, v uint64) bool {
	if w < 64 && v>>w != 0 {
		return false
	}
	for k := 0; k < w; k++ {
		if v>>k&1 != 0 {
			b[(pos+k)/8] |= 1 << ((pos + k) % 8)
		}
	}
	return true
}
func appendWord1925(b []byte, v uint64, width int) []byte {
	if width == 4 {
		return binary.LittleEndian.AppendUint32(b, uint32(v))
	}
	return binary.LittleEndian.AppendUint64(b, v)
}
func word1925(b []byte, width int) uint64 {
	if width == 4 {
		return uint64(binary.LittleEndian.Uint32(b))
	}
	return binary.LittleEndian.Uint64(b)
}
func decodeIntRef1925(b []byte, width int, maxPage int64) (canonical, layout []byte, err error) {
	h, e := intHeaderRead1925(b, width)
	if e != nil {
		return nil, nil, e
	}
	if int64(h.count)*int64(width) > maxPage {
		return nil, nil, fmt.Errorf("canonical page bound")
	}
	layout = appendField1925(nil, b[:h.pos])
	if h.count == 0 {
		if h.pos != len(b) {
			return nil, nil, fmt.Errorf("trailing empty data")
		}
		return nil, layout, nil
	}
	canonical = appendWord1925(make([]byte, 0, h.count*width), h.first, width)
	pos := h.pos
	prev := h.first
	remain := h.count - 1
	miniValues := h.block / h.minis
	for remain > 0 {
		start := pos
		min, n := binary.Varint(b[pos:])
		if n <= 0 || len(b)-pos-n < h.minis {
			return nil, nil, fmt.Errorf("integer block head")
		}
		pos += n
		widths := b[pos : pos+h.minis]
		pos += h.minis
		layout = appendField1925(layout, b[start:pos])
		for _, bw := range widths {
			if remain == 0 {
				break
			}
			w := int(bw)
			if w > width*8 {
				return nil, nil, fmt.Errorf("physical width")
			}
			length := miniValues * w / 8
			if length > len(b)-pos {
				return nil, nil, fmt.Errorf("integer miniblock size")
			}
			raw := b[pos : pos+length]
			pos += length
			live := minInt1925(remain, miniValues)
			for k := 0; k < live; k++ {
				rel := readBits1925(raw, k*w, w)
				prev = maskInt1925(prev+uint64(min)+rel, width)
				canonical = appendWord1925(canonical, prev, width)
			}
			remain -= live
			if live < miniValues {
				bits := live * w
				tail := bytes.Clone(raw[bits/8:])
				if len(tail) > 0 && bits%8 != 0 {
					tail[0] &= ^byte((1 << (bits % 8)) - 1)
				}
				layout = appendField1925(layout, tail)
			}
		}
	}
	if pos != len(b) {
		return nil, nil, fmt.Errorf("trailing integer data")
	}
	return canonical, layout, nil
}
func minInt1925(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func encodeIntRef1925(canonical, layout []byte, width int) ([]byte, error) {
	header, e := takeField1925(&layout)
	if e != nil {
		return nil, e
	}
	h, e := intHeaderRead1925(header, width)
	if e != nil || h.pos != len(header) || len(canonical) != h.count*width {
		return nil, fmt.Errorf("exact integer layout header")
	}
	out := bytes.Clone(header)
	if h.count == 0 {
		if len(layout) != 0 {
			return nil, fmt.Errorf("empty integer layout")
		}
		return out, nil
	}
	if word1925(canonical, width) != h.first {
		return nil, fmt.Errorf("first integer mismatch")
	}
	prev := h.first
	remain := h.count - 1
	i := 1
	miniValues := h.block / h.minis
	for remain > 0 {
		head, e := takeField1925(&layout)
		if e != nil {
			return nil, e
		}
		min, n := binary.Varint(head)
		if n <= 0 || len(head)-n != h.minis {
			return nil, fmt.Errorf("integer layout block")
		}
		out = append(out, head...)
		for _, bw := range head[n:] {
			if remain == 0 {
				break
			}
			w := int(bw)
			if w > width*8 {
				return nil, fmt.Errorf("integer layout width")
			}
			live := minInt1925(remain, miniValues)
			chunk := make([]byte, miniValues*w/8)
			if live < miniValues {
				tail, e := takeField1925(&layout)
				bits := live * w
				if e != nil || len(tail) != len(chunk)-bits/8 {
					return nil, fmt.Errorf("exact integer pad")
				}
				if len(tail) > 0 && bits%8 != 0 && tail[0]&byte((1<<(bits%8))-1) != 0 {
					return nil, fmt.Errorf("pad overlaps values")
				}
				copy(chunk[bits/8:], tail)
			}
			for k := 0; k < live; k++ {
				v := word1925(canonical[i*width:], width)
				rel := maskInt1925(v-prev-uint64(min), width)
				if !writeBits1925(chunk, k*w, w, rel) {
					return nil, fmt.Errorf("value exceeds stored width")
				}
				prev = v
				i++
			}
			out = append(out, chunk...)
			remain -= live
		}
	}
	if len(layout) != 0 {
		return nil, fmt.Errorf("trailing integer layout")
	}
	return out, nil
}
