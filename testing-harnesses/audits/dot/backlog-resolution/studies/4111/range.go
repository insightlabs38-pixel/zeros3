package main

import (
	"encoding/binary"
	"sort"
)

type ex4111 struct {
	at    int
	value byte
}

var expand4111 = [256]uint32{}
var cases4111 = [256]uint64{}

func init() {
	for b := 0; b < 256; b++ {
		var v uint32
		var m uint64
		for j := 0; j < 4; j++ {
			v |= uint32("ACGT"[(b>>uint(6-2*j))&3]) << uint(8*j)
		}
		for j := 0; j < 8; j++ {
			if b&(1<<uint(7-j)) != 0 {
				m |= uint64(32) << uint(8*j)
			}
		}
		expand4111[b] = v
		cases4111[b] = m
	}
}
func overlay4111(dst []byte, lo int, ex []ex4111) {
	for i := sort.Search(len(ex), func(i int) bool { return ex[i].at >= lo }); i < len(ex) && ex[i].at < lo+len(dst); i++ {
		dst[ex[i].at-lo] = ex[i].value
	}
}
func scalar4111(dst []byte, packed, casebits []byte, ex []ex4111, lo int) {
	for j := range dst {
		i := lo + j
		dst[j] = "ACGT"[(packed[i/4]>>uint(6-2*(i%4)))&3]
	}
	overlay4111(dst, lo, ex)
	for j := range dst {
		i := lo + j
		if casebits[i/8]&(1<<uint(7-i%8)) != 0 {
			dst[j] |= 32
		}
	}
}
func wide4111(dst []byte, packed, casebits []byte, ex []ex4111, lo int) {
	i, j := lo, 0
	for j < len(dst) && i%4 != 0 {
		dst[j] = "ACGT"[(packed[i/4]>>uint(6-2*(i%4)))&3]
		i++
		j++
	}
	for len(dst)-j >= 4 {
		binary.LittleEndian.PutUint32(dst[j:j+4], expand4111[packed[i/4]])
		i += 4
		j += 4
	}
	for j < len(dst) {
		dst[j] = "ACGT"[(packed[i/4]>>uint(6-2*(i%4)))&3]
		j++
		i++
	}
	overlay4111(dst, lo, ex)
	i, j = lo, 0
	for j < len(dst) && i%8 != 0 {
		if casebits[i/8]&(1<<uint(7-i%8)) != 0 {
			dst[j] |= 32
		}
		i++
		j++
	}
	for len(dst)-j >= 8 {
		m := cases4111[casebits[i/8]]
		if m != 0 {
			binary.LittleEndian.PutUint64(dst[j:j+8], binary.LittleEndian.Uint64(dst[j:j+8])|m)
		}
		i += 8
		j += 8
	}
	for j < len(dst) {
		if casebits[i/8]&(1<<uint(7-i%8)) != 0 {
			dst[j] |= 32
		}
		i++
		j++
	}
}
