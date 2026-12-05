package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

func ma97OriginalParse(src []byte, lim repSNLimits) (decoded []byte, cmds []repSNCmd, err error) {
	lim = lim.norm()
	ulen, n := binary.Uvarint(src)
	if n <= 0 || n > 5 || ulen > 1<<32-1 {
		return nil, nil, repSNcorrupt("length prefix")
	}
	if n != ma97OriginaluvLen(ulen) {
		return nil, nil, fmt.Errorf("%w: length prefix is not minimal", repSNErrNoncanon)
	}
	if int64(ulen) > lim.MaxDecoded {
		return nil, nil, fmt.Errorf("%w: declared length %d", repSNErrLimit, ulen)
	}
	// every input byte can produce at most 64 output bytes (a 2-byte copy1 yields 11, a
	// 3-byte copy2 yields 64): this rejects absurd declared lengths before allocating.
	if ulen > uint64(len(src)-n)*64 {
		return nil, nil, repSNcorrupt("declared length %d cannot come from %d input bytes", ulen, len(src)-n)
	}
	out := make([]byte, 0, ulen)
	s := n
	for s < len(src) {
		if len(cmds) >= lim.MaxCommands {
			return nil, nil, fmt.Errorf("%w: commands", repSNErrLimit)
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
					return nil, nil, repSNcorrupt("truncated literal length")
				}
				ln = 0
				for i := 0; i < int(form); i++ {
					ln |= uint32(src[s+i]) << (8 * i)
				}
				s += int(form)
			}
			if ln == 1<<32-1 {
				return nil, nil, repSNcorrupt("literal length overflow")
			}
			ln++
			if uint64(ln) > uint64(len(src)-s) {
				return nil, nil, repSNcorrupt("literal of %d bytes with %d input left", ln, len(src)-s)
			}
			if uint64(len(out))+uint64(ln) > ulen {
				return nil, nil, repSNcorrupt("literal overruns the declared length")
			}
			out = append(out, src[s:s+int(ln)]...)
			s += int(ln)
			c = repSNCmd{Kind: repSNLiteral, Form: form, Len: ln}
		case 1:
			if s >= len(src) {
				return nil, nil, repSNcorrupt("truncated copy1")
			}
			c = repSNCmd{Kind: repSNCopy1, Len: 4 + uint32(tag>>2)&7, Off: uint32(tag>>5)<<8 | uint32(src[s])}
			s++
		case 2:
			if s+2 > len(src) {
				return nil, nil, repSNcorrupt("truncated copy2")
			}
			c = repSNCmd{Kind: repSNCopy2, Len: 1 + uint32(tag>>2), Off: uint32(binary.LittleEndian.Uint16(src[s:]))}
			s += 2
		default:
			if s+4 > len(src) {
				return nil, nil, repSNcorrupt("truncated copy4")
			}
			c = repSNCmd{Kind: repSNCopy4, Len: 1 + uint32(tag>>2), Off: binary.LittleEndian.Uint32(src[s:])}
			s += 4
		}
		if c.Kind != repSNLiteral {
			if c.Off == 0 || uint64(c.Off) > uint64(len(out)) {
				return nil, nil, repSNcorrupt("copy offset %d with %d bytes produced", c.Off, len(out))
			}
			if uint64(len(out))+uint64(c.Len) > ulen {
				return nil, nil, repSNcorrupt("copy overruns the declared length")
			}
			for i := uint32(0); i < c.Len; i++ { // byte by byte: copies may overlap
				out = append(out, out[len(out)-int(c.Off)])
			}
		}
		cmds = append(cmds, c)
	}
	if uint64(len(out)) != ulen {
		return nil, nil, repSNcorrupt("decoded %d bytes, declared %d", len(out), ulen)
	}
	return out, cmds, nil
}

// Port source: zeros3-z3/snappyz3/snappy.go
func ma97OriginaluvLen(v uint64) int {
	var b [binary.MaxVarintLen64]byte
	return binary.PutUvarint(b[:], v)
}

// Port source: zeros3-z3/snappyz3/snappy.go
// Marshal serialises commands compactly. Each command is uvarint(len<<3 | code) and,
// for copies, uvarint(offset). Codes: 0 literal in its minimal form, 1/2/3 copy1/2/4,
// 4-7 a literal using a non-minimal form of 1-4 extra length bytes. The decoded length
// is not stored (the caller knows it), and neither is the command count: the list ends
// when the lengths sum to the decoded length.
func ma97OriginalMarshal(cmds []repSNCmd) []byte {
	b := make([]byte, 0, len(cmds)*3)
	for _, c := range cmds {
		code := uint64(c.Kind)
		if c.Kind == repSNLiteral && c.Form != repSNminForm(c.Len) {
			code = 3 + uint64(c.Form)
		}
		b = binary.AppendUvarint(b, uint64(c.Len)<<3|code)
		if c.Kind != repSNLiteral {
			b = binary.AppendUvarint(b, uint64(c.Off))
		}
	}
	return b
}

// Port source: zeros3-z3/snappyz3/snappy.go
// Unmarshal parses a recipe describing exactly decodedLen bytes; it must be consumed
// exactly. Counts and lengths are validated before any allocation.
func ma97OriginalUnmarshal(b []byte, decodedLen int64, lim repSNLimits) ([]repSNCmd, error) {
	lim = lim.norm()
	if decodedLen < 0 || decodedLen > lim.MaxDecoded {
		return nil, fmt.Errorf("%w: decoded length %d", repSNErrLimit, decodedLen)
	}
	var cmds []repSNCmd
	var total int64
	for total < decodedLen {
		if len(cmds) >= lim.MaxCommands {
			return nil, fmt.Errorf("%w: commands", repSNErrLimit)
		}
		t, n := binary.Uvarint(b)
		if n <= 0 || n != ma97OriginaluvLen(t) {
			return nil, fmt.Errorf("%w: command header", repSNErrRecipe)
		}
		b = b[n:]
		code, ln := uint8(t&7), t>>3
		if ln == 0 || ln > 1<<32-1 || int64(ln) > decodedLen-total {
			return nil, fmt.Errorf("%w: command length %d", repSNErrRecipe, ln)
		}
		c := repSNCmd{Len: uint32(ln)}
		switch {
		case code == 0:
			c.Kind, c.Form = repSNLiteral, repSNminForm(c.Len)
		case code <= 3:
			c.Kind = code
		default:
			c.Kind, c.Form = repSNLiteral, code-3
			if c.Form == repSNminForm(c.Len) {
				return nil, fmt.Errorf("%w: redundant literal form", repSNErrRecipe)
			}
			if c.Form < repSNminForm(c.Len) {
				return nil, fmt.Errorf("%w: literal length %d does not fit %d extra bytes", repSNErrRecipe, c.Len, c.Form)
			}
		}
		if c.Kind != repSNLiteral {
			off, m := binary.Uvarint(b)
			if m <= 0 || m != ma97OriginaluvLen(off) || off == 0 || off > 1<<32-1 {
				return nil, fmt.Errorf("%w: offset", repSNErrRecipe)
			}
			b = b[m:]
			c.Off = uint32(off)
			if err := ma97OriginalcheckCopyForm(c); err != nil {
				return nil, err
			}
		}
		total += int64(c.Len)
		cmds = append(cmds, c)
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("%w: %d trailing bytes", repSNErrRecipe, len(b))
	}
	return cmds, nil
}

// Port source: zeros3-z3/snappyz3/snappy.go
func ma97OriginalcheckCopyForm(c repSNCmd) error {
	switch c.Kind {
	case repSNCopy1:
		if c.Len < 4 || c.Len > 11 || c.Off >= 2048 {
			return fmt.Errorf("%w: copy1 length %d offset %d", repSNErrRecipe, c.Len, c.Off)
		}
	case repSNCopy2:
		if c.Len > 64 || c.Off > 0xffff {
			return fmt.Errorf("%w: copy2 length %d offset %d", repSNErrRecipe, c.Len, c.Off)
		}
	case repSNCopy4:
		if c.Len > 64 {
			return fmt.Errorf("%w: copy4 length %d", repSNErrRecipe, c.Len)
		}
	}
	return nil
}

// Port source: zeros3-z3/snappyz3/snappy.go
// Replay writes the original compressed block from the decoded child and the
// commands. It verifies that each copy equals the child at that position (so the
// replayed stream decodes to exactly child) and that the commands cover the child
// exactly. Output is written progressively; on error the caller discards it.
func ma97OriginalReplay(w io.Writer, child []byte, cmds []repSNCmd) error {
	var hdr [binary.MaxVarintLen32]byte
	n := binary.PutUvarint(hdr[:], uint64(len(child)))
	if uint64(len(child)) > 1<<32-1 {
		return fmt.Errorf("%w: child of %d bytes", repSNErrLimit, len(child))
	}
	if _, err := w.Write(hdr[:n]); err != nil {
		return err
	}
	pos := 0
	var buf [8]byte
	for i, c := range cmds {
		if c.Len == 0 || uint64(c.Len) > uint64(len(child)-pos) {
			return fmt.Errorf("%w: command %d overruns the child", repSNErrMismatch, i)
		}
		end := pos + int(c.Len)
		switch c.Kind {
		case repSNLiteral:
			if c.Form > 4 || c.Form < repSNminForm(c.Len) {
				return fmt.Errorf("%w: command %d literal form", repSNErrRecipe, i)
			}
			l1 := c.Len - 1
			var h []byte
			if c.Form == 0 {
				buf[0] = byte(l1) << 2
				h = buf[:1]
			} else {
				buf[0] = byte(59+c.Form) << 2
				for k := 0; k < int(c.Form); k++ {
					buf[1+k] = byte(l1 >> (8 * k))
				}
				h = buf[:1+c.Form]
			}
			if _, err := w.Write(h); err != nil {
				return err
			}
			if _, err := w.Write(child[pos:end]); err != nil {
				return err
			}
		case repSNCopy1, repSNCopy2, repSNCopy4:
			if err := ma97OriginalcheckCopyForm(c); err != nil {
				return err
			}
			if c.Off == 0 || uint64(c.Off) > uint64(pos) {
				return fmt.Errorf("%w: command %d offset %d at %d", repSNErrMismatch, i, c.Off, pos)
			}
			for k := pos; k < end; k++ {
				if child[k] != child[k-int(c.Off)] {
					return fmt.Errorf("%w: command %d copy differs from the child at %d", repSNErrMismatch, i, k)
				}
			}
			var h []byte
			switch c.Kind {
			case repSNCopy1:
				buf[0] = byte(c.Off>>8)<<5 | byte(c.Len-4)<<2 | 1
				buf[1] = byte(c.Off)
				h = buf[:2]
			case repSNCopy2:
				buf[0] = byte(c.Len-1)<<2 | 2
				binary.LittleEndian.PutUint16(buf[1:], uint16(c.Off))
				h = buf[:3]
			default:
				buf[0] = byte(c.Len-1)<<2 | 3
				binary.LittleEndian.PutUint32(buf[1:], c.Off)
				h = buf[:5]
			}
			if _, err := w.Write(h); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%w: command %d kind %d", repSNErrRecipe, i, c.Kind)
		}
		pos = end
	}
	if pos != len(child) {
		return fmt.Errorf("%w: commands cover %d of %d bytes", repSNErrMismatch, pos, len(child))
	}
	return nil
}
