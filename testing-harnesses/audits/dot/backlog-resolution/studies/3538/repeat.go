package main

import (
	"hash/crc32"
)

type crcMatrix3538 [32]uint32

func crcTimes3538(m *crcMatrix3538, v uint32) uint32 {
	var n uint32
	for i := 0; v != 0; i++ {
		if v&1 != 0 {
			n ^= m[i]
		}
		v >>= 1
	}
	return n
}
func crcSquare3538(m *crcMatrix3538) (r crcMatrix3538) {
	for i := range r {
		r[i] = crcTimes3538(m, m[i])
	}
	return
}
func crcRepeat3538(crc uint32, pat [4]byte, count uint64) uint32 {
	if count == 0 {
		return crc
	}
	var op crcMatrix3538
	for i := range op {
		v := uint32(1) << i
		for j := 0; j < 32; j++ {
			if v&1 != 0 {
				v = v>>1 ^ 0xedb88320
			} else {
				v >>= 1
			}
		}
		op[i] = v
	}
	r := crc32.ChecksumIEEE(pat[:])
	for count != 0 {
		if count&1 != 0 {
			crc = crcTimes3538(&op, crc) ^ r
		}
		count >>= 1
		if count != 0 {
			r = crcTimes3538(&op, r) ^ r
			op = crcSquare3538(&op)
		}
	}
	return crc
}
