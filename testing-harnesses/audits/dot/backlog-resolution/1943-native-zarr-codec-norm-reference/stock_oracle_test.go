package main

import (
	"encoding/binary"
	"math/big"
	"math/bits"
)

type zfNorm1943 struct {
	limbs    [10]uint64
	nan, inf int
}

func (a *zfNorm1943) add(k uint32) {
	e := uint(k >> 23 & 255)
	m := uint64(k & 0x7fffff)
	if e == 255 {
		if m == 0 {
			a.inf++
		} else {
			a.nan++
		}
		return
	}
	var shift uint
	if e != 0 {
		m |= 1 << 23
		shift = 2 * (e - 1)
	}
	v := m * m
	i, b := shift/64, shift%64
	lo, hi := v<<b, uint64(0)
	if b != 0 {
		hi = v >> (64 - b)
	}
	var carry uint64
	a.limbs[i], carry = bits.Add64(a.limbs[i], lo, 0)
	a.limbs[i+1], carry = bits.Add64(a.limbs[i+1], hi, carry)
	for j := i + 2; carry != 0; j++ {
		if j >= 10 {
			panic("unreachable finite float32 accumulator bound")
		}
		a.limbs[j], carry = bits.Add64(a.limbs[j], 0, carry)
	}
}
func zfFixed1943(b []byte, bigEndian bool) (a zfNorm1943) {
	for len(b) > 0 {
		var k uint32
		if bigEndian {
			k = binary.BigEndian.Uint32(b)
		} else {
			k = binary.LittleEndian.Uint32(b)
		}
		a.add(k)
		b = b[4:]
	}
	return
}
func (a zfNorm1943) integer() *big.Int {
	var raw [80]byte
	for i, v := range a.limbs {
		binary.BigEndian.PutUint64(raw[(9-i)*8:], v)
	}
	return new(big.Int).SetBytes(raw[:])
}
