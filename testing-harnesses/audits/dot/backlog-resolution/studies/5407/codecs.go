package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
)

func spillFast5401(src, dst []byte, tab []uint16) ([]byte, bool) {
	clear(tab)
	dst = dst[:0]
	n := len(src)
	if n == 0 || n > 65536 || len(tab) == 0 || len(tab)&(len(tab)-1) != 0 {
		return nil, false
	}
	put := func(b byte) bool {
		if len(dst) == cap(dst) {
			return false
		}
		dst = append(dst, b)
		return true
	}
	extend := func(n int) bool {
		for n >= 255 {
			if !put(255) {
				return false
			}
			n -= 255
		}
		return put(byte(n))
	}
	data := func(p []byte) bool {
		if len(p) > cap(dst)-len(dst) {
			return false
		}
		dst = append(dst, p...)
		return true
	}
	anchor, i := 0, 0
	for i+12 <= n {
		h := int((binary.LittleEndian.Uint32(src[i:]) * 2654435761) >> uint(32-(bitsLen5401(len(tab))-1)))
		m := int(tab[h]) - 1
		tab[h] = uint16(i + 1)
		if m < 0 || i <= m || i-m > 65535 || !bytes.Equal(src[m:m+4], src[i:i+4]) {
			i++
			continue
		}
		l := 4
		for i+l < n-5 && src[m+l] == src[i+l] {
			l++
		}
		lit := i - anchor
		mc := l - 4
		if !put(byte(min(lit, 15)<<4 | min(mc, 15))) {
			return nil, false
		}
		if lit >= 15 && !extend(lit-15) {
			return nil, false
		}
		if !data(src[anchor:i]) || !put(byte(i-m)) || !put(byte((i-m)>>8)) {
			return nil, false
		}
		if mc >= 15 && !extend(mc-15) {
			return nil, false
		}
		i += l
		anchor = i
	}
	lit := n - anchor
	if !put(byte(min(lit, 15) << 4)) {
		return nil, false
	}
	if lit >= 15 && !extend(lit-15) {
		return nil, false
	}
	if !data(src[anchor:]) {
		return nil, false
	}
	return dst, true
}
func bitsLen5401(n int) int {
	b := 0
	for n > 0 {
		n >>= 1
		b++
	}
	return b
}

// Bounded test-only decode into a preallocated exact output. Independent
// native decoder cross-check is run for every retained compressed block.
func spillRead5401(src, out []byte) ([]byte, error) {
	i, j := 0, 0
	extra := func(v int) (int, bool) {
		if v < 15 {
			return v, true
		}
		for i < len(src) {
			x := int(src[i])
			i++
			if v > len(out)-x {
				return 0, false
			}
			v += x
			if x != 255 {
				return v, true
			}
		}
		return 0, false
	}
	for i < len(src) {
		tok := src[i]
		i++
		n, ok := extra(int(tok >> 4))
		if !ok || n > len(src)-i || n > len(out)-j {
			return nil, fmt.Errorf("literal bounds")
		}
		copy(out[j:], src[i:i+n])
		i += n
		j += n
		if i == len(src) {
			if j != len(out) {
				return nil, fmt.Errorf("output length")
			}
			return out, nil
		}
		if i+2 > len(src) {
			return nil, fmt.Errorf("offset")
		}
		off := int(binary.LittleEndian.Uint16(src[i:]))
		i += 2
		n, ok = extra(int(tok & 15))
		if !ok || off <= 0 || off > j || n > len(out)-j-4 {
			return nil, fmt.Errorf("match bounds")
		}
		n += 4
		for k := 0; k < n; k++ {
			out[j+k] = out[j+k-off]
		}
		j += n
	}
	return nil, fmt.Errorf("incomplete block")
}

func spillFast5407(src, dst []byte, tab []uint16) ([]byte, bool) {
	clear(tab)
	dst = dst[:0]
	n := len(src)
	if n == 0 || n > 65536 || len(tab) == 0 || len(tab)&(len(tab)-1) != 0 {
		return nil, false
	}
	put := func(b byte) bool {
		if len(dst) == cap(dst) {
			return false
		}
		dst = append(dst, b)
		return true
	}
	extend := func(n int) bool {
		for n >= 255 {
			if !put(255) {
				return false
			}
			n -= 255
		}
		return put(byte(n))
	}
	data := func(p []byte) bool {
		if len(p) > cap(dst)-len(dst) {
			return false
		}
		dst = append(dst, p...)
		return true
	}
	anchor, i := 0, 0
	shift := uint(32 - (bitsLen5407(len(tab)) - 1))
	for i+12 <= n {
		h := int((binary.LittleEndian.Uint32(src[i:]) * 2654435761) >> shift)
		m := int(tab[h]) - 1
		tab[h] = uint16(i + 1)
		if m < 0 || i <= m || i-m > 65535 || binary.LittleEndian.Uint32(src[m:]) != binary.LittleEndian.Uint32(src[i:]) {
			i++
			continue
		}
		l := 4
		for i+l+8 <= n-5 {
			x := binary.LittleEndian.Uint64(src[m+l:]) ^ binary.LittleEndian.Uint64(src[i+l:])
			if x != 0 {
				l += bits.TrailingZeros64(x) / 8
				break
			}
			l += 8
		}
		for i+l < n-5 && src[m+l] == src[i+l] {
			l++
		}
		lit := i - anchor
		mc := l - 4
		if !put(byte(min(lit, 15)<<4 | min(mc, 15))) {
			return nil, false
		}
		if lit >= 15 && !extend(lit-15) {
			return nil, false
		}
		if !data(src[anchor:i]) || !put(byte(i-m)) || !put(byte((i-m)>>8)) {
			return nil, false
		}
		if mc >= 15 && !extend(mc-15) {
			return nil, false
		}
		i += l
		anchor = i
	}
	lit := n - anchor
	if !put(byte(min(lit, 15) << 4)) {
		return nil, false
	}
	if lit >= 15 && !extend(lit-15) {
		return nil, false
	}
	if !data(src[anchor:]) {
		return nil, false
	}
	return dst, true
}
func bitsLen5407(n int) int {
	b := 0
	for n > 0 {
		n >>= 1
		b++
	}
	return b
}

// Bounded test-only decode into a preallocated exact output. Independent
// native decoder cross-check is run for every retained compressed block.
func spillRead5407(src, out []byte) ([]byte, error) {
	i, j := 0, 0
	extra := func(v int) (int, bool) {
		if v < 15 {
			return v, true
		}
		for i < len(src) {
			x := int(src[i])
			i++
			if v > len(out)-x {
				return 0, false
			}
			v += x
			if x != 255 {
				return v, true
			}
		}
		return 0, false
	}
	for i < len(src) {
		tok := src[i]
		i++
		n, ok := extra(int(tok >> 4))
		if !ok || n > len(src)-i || n > len(out)-j {
			return nil, fmt.Errorf("literal bounds")
		}
		copy(out[j:], src[i:i+n])
		i += n
		j += n
		if i == len(src) {
			if j != len(out) {
				return nil, fmt.Errorf("output length")
			}
			return out, nil
		}
		if i+2 > len(src) {
			return nil, fmt.Errorf("offset")
		}
		off := int(binary.LittleEndian.Uint16(src[i:]))
		i += 2
		n, ok = extra(int(tok & 15))
		if !ok || off <= 0 || off > j || n > len(out)-j-4 {
			return nil, fmt.Errorf("match bounds")
		}
		n += 4
		k := copy(out[j:j+n], out[j-off:j])
		for k < n {
			k += copy(out[j+k:j+n], out[j:j+k])
		}
		j += n
	}
	return nil, fmt.Errorf("incomplete block")
}
