package main

import (
	"encoding/binary"
	"math/bits"
)

func run74(b []byte, i, j int) int {
	k := 8
	for i+k+8 <= len(b) {
		d := binary.LittleEndian.Uint64(b[i+k:]) ^ binary.LittleEndian.Uint64(b[j+k:])
		if d != 0 {
			return k + bits.TrailingZeros64(d)/8
		}
		k += 8
	}
	for i+k < len(b) && b[i+k] == b[j+k] {
		k++
	}
	return k
}

// Covered bytes are verified equal under a previous local reference. This is
// a proxy for native match area, not an upper or lower bound on compressed size.
func coverage74(b []byte, threshold int, sampleMask uint64) (int, bool) {
	if len(b) < 64 {
		return 0, false
	}
	var code [4096]uint64
	var pos [4096]uint32
	covered, front := 0, 0
	for i := 0; i+8 <= len(b); i++ {
		x := binary.LittleEndian.Uint64(b[i:])
		h := bits.RotateLeft64((x^(x>>31))*0x9e3779b185ebca87, 23)
		if h&sampleMask != 0 {
			continue
		}
		k := int(h>>40) & (len(code) - 1)
		if i >= front && pos[k] != 0 && code[k] == x && i-int(pos[k]-1) >= 8 {
			j := int(pos[k] - 1)
			n := run74(b, i, j)
			// A short match may be cheap in LZ but is not evidence for a
			// costly trial on an otherwise dense high-entropy record.
			if n >= 24 {
				covered += n
				front = i + n
				if covered*100 >= threshold*len(b) {
					return covered, true
				}
			}
		}
		code[k], pos[k] = x, uint32(i+1)
	}
	return covered, false
}
func coverGate74(threshold int, mask uint64) func([]byte) bool {
	return func(b []byte) bool {
		if lzrcWorthTrying(b) {
			return true
		}
		_, ok := coverage74(b, threshold, mask)
		return ok
	}
}
func sampledCover74(b []byte) bool {
	if sample74(b, false) {
		return true
	}
	_, ok := coverage74(b, 12, 31)
	return ok
}
func sampledPredict74(b []byte) bool {
	if sample74(b, false) {
		return true
	}
	const w = 512
	var h [256]uint32
	if len(b) < 8192 {
		return false
	}
	for i := 0; i < 8; i++ {
		o := i * (len(b) - w) / 7
		for j := o + 1; j < o+w; j++ {
			h[byte(b[j]-b[j-1])]++
		}
	}
	if h074(&h, 8*(w-1)) < 6.8 {
		return true
	}
	_, ok := coverage74(b, 12, 31)
	return ok
}
