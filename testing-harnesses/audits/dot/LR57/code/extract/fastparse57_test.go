package main

import (
	"encoding/binary"
	"fmt"
)

func lr57CommandsOnly(src []byte, lim repSNLimits) (cmds []repSNCmd, err error) {
	lim = lim.norm()
	ulen, n := binary.Uvarint(src)
	if n <= 0 || n > 5 || ulen > 1<<32-1 {
		return nil, repSNcorrupt("length prefix")
	}
	if n != repSNuvLen(ulen) {
		return nil, fmt.Errorf("%w: length prefix is not minimal", repSNErrNoncanon)
	}
	if int64(ulen) > lim.MaxDecoded {
		return nil, fmt.Errorf("%w: declared length %d", repSNErrLimit, ulen)
	}
	// every input byte can produce at most 64 output bytes (a 2-byte copy1 yields 11, a
	// 3-byte copy2 yields 64): this rejects absurd declared lengths before allocating.
	if ulen > uint64(len(src)-n)*64 {
		return nil, repSNcorrupt("declared length %d cannot come from %d input bytes", ulen, len(src)-n)
	}
	out := 0
	s := n
	for s < len(src) {
		if len(cmds) >= lim.MaxCommands {
			return nil, fmt.Errorf("%w: commands", repSNErrLimit)
		}
		tag := src[s]
		s++
		var c repSNCmd
		switch tag & 3 {
		case 0:
			ln := uint32(tag >> 2)
			form := uint8(0)
			if ln >= 60 {
				form = uint8(ln - 59)
				if s+int(form) > len(src) {
					return nil, repSNcorrupt("truncated literal length")
				}
				ln = 0
				for i := 0; i < int(form); i++ {
					ln |= uint32(src[s+i]) << (8 * i)
				}
				s += int(form)
			}
			if ln == 1<<32-1 {
				return nil, repSNcorrupt("literal length overflow")
			}
			ln++
			if uint64(ln) > uint64(len(src)-s) {
				return nil, repSNcorrupt("literal of %d bytes with %d input left", ln, len(src)-s)
			}
			if uint64(out)+uint64(ln) > ulen {
				return nil, repSNcorrupt("literal overruns the declared length")
			}
			out += int(ln)
			s += int(ln)
			c = repSNCmd{Kind: repSNLiteral, Form: form, Len: ln}
		case 1:
			if s >= len(src) {
				return nil, repSNcorrupt("truncated copy1")
			}
			c = repSNCmd{Kind: repSNCopy1, Len: 4 + uint32(tag>>2)&7, Off: uint32(tag>>5)<<8 | uint32(src[s])}
			s++
		case 2:
			if s+2 > len(src) {
				return nil, repSNcorrupt("truncated copy2")
			}
			c = repSNCmd{Kind: repSNCopy2, Len: 1 + uint32(tag>>2), Off: uint32(binary.LittleEndian.Uint16(src[s:]))}
			s += 2
		default:
			if s+4 > len(src) {
				return nil, repSNcorrupt("truncated copy4")
			}
			c = repSNCmd{Kind: repSNCopy4, Len: 1 + uint32(tag>>2), Off: binary.LittleEndian.Uint32(src[s:])}
			s += 4
		}
		if c.Kind != repSNLiteral {
			if c.Off == 0 || uint64(c.Off) > uint64(out) {
				return nil, repSNcorrupt("copy offset %d with %d bytes produced", c.Off, out)
			}
			if uint64(out)+uint64(c.Len) > ulen {
				return nil, repSNcorrupt("copy overruns the declared length")
			}
			out += int(c.Len)
		}
		cmds = append(cmds, c)
	}
	if uint64(out) != ulen {
		return nil, repSNcorrupt("decoded %d bytes, declared %d", out, ulen)
	}
	return cmds, nil
}

// lr57AppendChecked parses an explicit correction run directly into the
// already-owned command slice. It preserves the original complete-token
// checks without making a temporary slice for each alternating run.
func lr57AppendChecked(dst []repSNCmd, b []byte, count, budget uint64) ([]repSNCmd, uint64, error) {
	var used uint64
	for i := uint64(0); i < count; i++ {
		h, n := binary.Uvarint(b)
		if n <= 0 || n != repSNuvLen(h) {
			return nil, 0, repSNErrRecipe
		}
		b = b[n:]
		code := uint8(h & 7)
		l := h >> 3
		if l == 0 || l > 1<<32-1 || l > budget-used {
			return nil, 0, repSNErrRecipe
		}
		c := repSNCmd{Len: uint32(l)}
		switch {
		case code == 0:
			c.Kind, c.Form = repSNLiteral, repSNminForm(c.Len)
		case code <= 3:
			c.Kind = code
		default:
			c.Kind, c.Form = repSNLiteral, code-3
			if c.Form <= repSNminForm(c.Len) {
				return nil, 0, repSNErrRecipe
			}
		}
		if c.Kind != repSNLiteral {
			o, n := binary.Uvarint(b)
			if n <= 0 || n != repSNuvLen(o) || o == 0 || o > 1<<32-1 {
				return nil, 0, repSNErrRecipe
			}
			b = b[n:]
			c.Off = uint32(o)
			if e := repSNcheckCopyForm(c); e != nil {
				return nil, 0, e
			}
		}
		dst = append(dst, c)
		used += l
	}
	if len(b) != 0 {
		return nil, 0, repSNErrRecipe
	}
	return dst, used, nil
}
