package main

import (
	"crypto/subtle"
	"encoding/binary"
)

var gexp [510]byte
var glog [256]int

func init() {
	x := 1
	for i := range 255 {
		gexp[i], gexp[i+255] = byte(x), byte(x)
		glog[x] = i
		if x <<= 1; x&0x100 != 0 {
			x ^= 0x11d
		}
	}
}

func gmul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gexp[glog[a]+glog[b]]
}

// ---- pinned engine kernels (zeros3.go 16j), copied ----

func protDouble(acc []byte) {
	n := len(acc) &^ 7
	for i := 0; i < n; i += 8 {
		v := binary.LittleEndian.Uint64(acc[i:])
		binary.LittleEndian.PutUint64(acc[i:], v<<1&0xfefefefefefefefe^v>>7&0x0101010101010101*0x1d)
	}
	for i := n; i < len(acc); i++ {
		acc[i] = acc[i]<<1 ^ acc[i]>>7*0x1d
	}
}

func protMulAdd(dst, src []byte, c byte) {
	switch c {
	case 0:
	case 1:
		subtle.XORBytes(dst[:len(src)], dst[:len(src)], src)
	default:
		var t [256]byte
		for x := 1; x < 256; x++ {
			t[x] = gexp[glog[c]+glog[x]]
		}
		dst = dst[:len(src)]
		for i, v := range src {
			dst[i] ^= t[v]
		}
	}
}

func protFold(acc []byte, i int, src []byte) {
	for range i {
		protDouble(acc)
	}
	subtle.XORBytes(acc, acc, src[:len(acc)])
}

// ---- candidates ----

const lanes = 0x0101010101010101

// mulPow multiplies every byte lane of v by 2^i (1 <= i <= 4) in one step: the i bits that leave a lane come back
// as their carry-less product with 0x1d, which for i <= 4 stays inside the lane.
func mulPow(v uint64, i uint) uint64 {
	low := uint64(0xff<<i&0xff) * lanes
	r := v << i & low
	for j := uint(0); j < i; j++ {
		r ^= v >> (8 - i + j) & lanes * (0x1d << j)
	}
	return r
}

func mulPowByte(x byte, i uint) byte {
	for range i {
		x = x<<1 ^ x>>7*0x1d
	}
	return x
}

// foldPow sets acc = 2^i*acc ^ src over len(acc) in one pass (i = 0: XOR).
func foldPow(acc []byte, i int, src []byte) {
	if i == 0 {
		subtle.XORBytes(acc, acc, src[:len(acc)])
		return
	}
	src = src[:len(acc)]
	n := len(acc) &^ 7
	switch i {
	case 1:
		for o := 0; o < n; o += 8 {
			v := binary.LittleEndian.Uint64(acc[o:])
			binary.LittleEndian.PutUint64(acc[o:], v<<1&0xfefefefefefefefe^v>>7&lanes*0x1d^binary.LittleEndian.Uint64(src[o:]))
		}
	case 2:
		for o := 0; o < n; o += 8 {
			v := binary.LittleEndian.Uint64(acc[o:])
			binary.LittleEndian.PutUint64(acc[o:], v<<2&0xfcfcfcfcfcfcfcfc^v>>6&lanes*0x1d^v>>7&lanes*0x3a^binary.LittleEndian.Uint64(src[o:]))
		}
	case 3:
		for o := 0; o < n; o += 8 {
			v := binary.LittleEndian.Uint64(acc[o:])
			binary.LittleEndian.PutUint64(acc[o:], v<<3&0xf8f8f8f8f8f8f8f8^v>>5&lanes*0x1d^v>>6&lanes*0x3a^v>>7&lanes*0x74^binary.LittleEndian.Uint64(src[o:]))
		}
	default:
		for o := 0; o < n; o += 8 {
			binary.LittleEndian.PutUint64(acc[o:], mulPow(binary.LittleEndian.Uint64(acc[o:]), uint(i))^binary.LittleEndian.Uint64(src[o:]))
		}
	}
	for o := n; o < len(acc); o++ {
		acc[o] = mulPowByte(acc[o], uint(i)) ^ src[o]
	}
}

// mulAddRows sets dst ^= sum_t c[t]*src[t] (each src at least len(dst) long): Horner over the coefficient bits, so the
// doublings are shared by every source and the additions are plain XORs. Works in blocks that stay in L1.
func mulAddRows(dst []byte, src [][]byte, c []byte) {
	const block = 4 << 10
	var acc [block]byte
	var or byte
	for _, v := range c {
		or |= v
	}
	if or == 0 {
		return
	}
	top := 7
	for or>>top == 0 {
		top--
	}
	for lo := 0; lo < len(dst); lo += block {
		hi := min(lo+block, len(dst))
		a := acc[:hi-lo]
		clear(a)
		for b := top; b >= 0; b-- {
			if b != top {
				protDouble(a)
			}
			for t, s := range src {
				if c[t]>>b&1 != 0 {
					subtle.XORBytes(a, a, s[lo:hi])
				}
			}
		}
		subtle.XORBytes(dst[lo:hi], dst[lo:hi], a)
	}
}
