package main

import "fmt"

// decodeBloscLZ2532 decodes the ordinary legacy BloscLZ stream into the
// caller's already sized destination. No extended Blizz stream is admitted.
func decodeBloscLZ2532(dst, src []byte) error {
	if len(src) == 0 || src[0]>>5 != 1 {
		return fmt.Errorf("unsupported BloscLZ stream marker")
	}
	i, j := 0, 0
	for i < len(src) {
		tag := int(src[i])
		i++
		if i == 1 {
			tag &= 31
		}
		if tag < 32 {
			n := tag + 1
			if n > len(src)-i || n > len(dst)-j {
				return fmt.Errorf("BloscLZ literal geometry")
			}
			copy(dst[j:j+n], src[i:i+n])
			i += n
			j += n
			continue
		}
		n := (tag >> 5) + 2
		if n == 9 {
			for {
				if i == len(src) {
					return fmt.Errorf("BloscLZ length")
				}
				v := int(src[i])
				i++
				if v > len(dst)-j-n {
					return fmt.Errorf("BloscLZ extent")
				}
				n += v
				if v != 255 {
					break
				}
			}
		}
		if i == len(src) {
			return fmt.Errorf("BloscLZ distance")
		}
		d := 1 + (tag&31)*256 + int(src[i])
		i++
		if d == 8192 {
			if len(src)-i < 2 {
				return fmt.Errorf("BloscLZ extended distance")
			}
			d += int(src[i])*256 + int(src[i+1])
			i += 2
		}
		if d > j || n > len(dst)-j {
			return fmt.Errorf("BloscLZ match geometry")
		}
		// Seed, then double the initialized region using overlapping-safe copy.
		copied := copy(dst[j:j+n], dst[j-d:j])
		for copied < n {
			copied += copy(dst[j+copied:j+n], dst[j:j+copied])
		}
		j += n
	}
	if j != len(dst) {
		return fmt.Errorf("BloscLZ output length")
	}
	return nil
}

// encodeBloscLZ2532 is an independent, single-candidate LZ parser of the
// legacy stream grammar. The caller can choose a raw block if not smaller.
func encodeBloscLZ2532(src []byte) []byte {
	if len(src) < 16 {
		return nil
	}
	table := make([]int, 1<<14)
	hash := func(at int) int {
		v := uint32(src[at]) | uint32(src[at+1])<<8 | uint32(src[at+2])<<16 | uint32(src[at+3])<<24
		return int(v * 2654435761 >> 18)
	}
	out := make([]byte, 0, len(src)/2)
	literal := func(a, b int) {
		for a < b {
			n := min(32, b-a)
			mark := byte(n - 1)
			if len(out) == 0 {
				mark |= 32
			}
			out = append(out, mark)
			out = append(out, src[a:a+n]...)
			a += n
		}
	}
	anchor := 0
	for i := 0; i+4 < len(src); {
		h := hash(i)
		prev := table[h] - 1
		table[h] = i + 1
		distance := i - prev
		if prev < 0 || distance > 73727 || src[prev] != src[i] || src[prev+1] != src[i+1] || src[prev+2] != src[i+2] || src[prev+3] != src[i+3] {
			i++
			continue
		}
		n := 4
		for i+n < len(src)-1 && src[prev+n] == src[i+n] {
			n++
		}
		if distance >= 8192 && n < 6 {
			i++
			continue
		}
		literal(anchor, i)
		d := distance - 1
		code := min(n-2, 7) << 5
		if distance >= 8192 {
			code |= 31
		} else {
			code |= d >> 8
		}
		out = append(out, byte(code))
		if n >= 9 {
			left := n - 9
			for left >= 255 {
				out = append(out, 255)
				left -= 255
			}
			out = append(out, byte(left))
		}
		if distance >= 8192 {
			v := distance - 8192
			out = append(out, 255, byte(v>>8), byte(v))
		} else {
			out = append(out, byte(d))
		}
		i += n
		anchor = i
		if i >= 4 && i+4 < len(src) {
			table[hash(i-3)] = i - 2
			table[hash(i-2)] = i - 1
			table[hash(i-1)] = i
		}
		if len(out) >= len(src) {
			return nil
		}
	}
	literal(anchor, len(src))
	if len(out) >= len(src) {
		return nil
	}
	return out
}
