package main

import "math/bits"

func (s streamSet) has1154Stock(h uint64) bool {
	if s.n == 0 {
		return false
	}
	want, _ := bits.Mul64(h, uint64(s.n)<<s.p)
	at, end := 0, 8*len(s.bits)
	v := uint64(0)
	for range s.n {
		for {
			if at >= end {
				return true
			}
			one := s.bits[at/8]>>(7-at%8)&1 == 1
			if at++; !one {
				break
			}
			v += 1 << s.p
		}
		if at+int(s.p) > end {
			return true
		}
		low := uint64(0)
		for range s.p {
			low = low<<1 | uint64(s.bits[at/8]>>(7-at%8)&1)
			at++
		}
		if v += low; v >= want {
			return v == want
		}
	}
	return false
}
