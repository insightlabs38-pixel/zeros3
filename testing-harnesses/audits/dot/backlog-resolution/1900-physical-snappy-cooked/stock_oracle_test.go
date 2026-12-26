package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

func walkSN1900(b []byte, decodedLen int64, lim repSNLimits, visit func(repSNCmd) error) error {
	lim = lim.norm()
	if decodedLen < 0 || decodedLen > lim.MaxDecoded {
		return fmt.Errorf("%w: decoded length %d", repSNErrLimit, decodedLen)
	}
	count := 0
	var total int64
	for total < decodedLen {
		if count >= lim.MaxCommands {
			return fmt.Errorf("%w: commands", repSNErrLimit)
		}
		t, n := binary.Uvarint(b)
		if n <= 0 || n != repSNuvLen(t) {
			return fmt.Errorf("%w: command header", repSNErrRecipe)
		}
		b = b[n:]
		code, ln := uint8(t&7), t>>3
		if ln == 0 || ln > 1<<32-1 || int64(ln) > decodedLen-total {
			return fmt.Errorf("%w: command length %d", repSNErrRecipe, ln)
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
				return fmt.Errorf("%w: redundant literal form", repSNErrRecipe)
			}
			if c.Form < repSNminForm(c.Len) {
				return fmt.Errorf("%w: literal length %d does not fit %d extra bytes", repSNErrRecipe, c.Len, c.Form)
			}
		}
		if c.Kind != repSNLiteral {
			off, m := binary.Uvarint(b)
			if m <= 0 || m != repSNuvLen(off) || off == 0 || off > 1<<32-1 {
				return fmt.Errorf("%w: offset", repSNErrRecipe)
			}
			b = b[m:]
			c.Off = uint32(off)
			if err := repSNcheckCopyForm(c); err != nil {
				return err
			}
		}
		total += int64(c.Len)
		count++
		if err := visit(c); err != nil {
			return err
		}
	}
	if len(b) != 0 {
		return fmt.Errorf("%w: %d trailing bytes", repSNErrRecipe, len(b))
	}
	return nil
}

// Pass1 checks the complete original command grammar before any output or
// child-copy validation. It also computes exact wire bytes on checked values.
func replayCooked1900(recipe, child []byte, lim repSNLimits) ([]byte, error) {
	size := int64(repSNuvLen(uint64(len(child))))
	e := walkSN1900(recipe, int64(len(child)), lim, func(c repSNCmd) error {
		switch c.Kind {
		case repSNLiteral:
			size += int64(c.Len) + 1 + int64(c.Form)
		case repSNCopy1:
			size += 2
		case repSNCopy2:
			size += 3
		case repSNCopy4:
			size += 5
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if size > int64(int(^uint(0)>>1)) {
		return nil, repSNErrLimit
	}
	out := binary.AppendUvarint(make([]byte, 0, int(size)), uint64(len(child)))
	pos, i := 0, 0
	e = walkSN1900(recipe, int64(len(child)), lim, func(c repSNCmd) error {
		end := pos + int(c.Len)
		switch c.Kind {
		case repSNLiteral:
			n := c.Len - 1
			if c.Form == 0 {
				out = append(out, byte(n)<<2)
			} else {
				out = append(out, byte(59+c.Form)<<2)
				for k := 0; k < int(c.Form); k++ {
					out = append(out, byte(n>>(8*k)))
				}
			}
			out = append(out, child[pos:end]...)
		default:
			if c.Off == 0 || uint64(c.Off) > uint64(pos) {
				return fmt.Errorf("%w: command %d offset %d at %d", repSNErrMismatch, i, c.Off, pos)
			}
			if !bytes.Equal(child[pos:end], child[pos-int(c.Off):end-int(c.Off)]) {
				for k := pos; k < end; k++ {
					if child[k] != child[k-int(c.Off)] {
						return fmt.Errorf("%w: command %d copy differs from the child at %d", repSNErrMismatch, i, k)
					}
				}
			}
			switch c.Kind {
			case repSNCopy1:
				out = append(out, byte(c.Off>>8)<<5|byte(c.Len-4)<<2|1, byte(c.Off))
			case repSNCopy2:
				out = append(out, byte(c.Len-1)<<2|2)
				out = binary.LittleEndian.AppendUint16(out, uint16(c.Off))
			case repSNCopy4:
				out = append(out, byte(c.Len-1)<<2|3)
				out = binary.LittleEndian.AppendUint32(out, c.Off)
			}
		}
		pos = end
		i++
		return nil
	})
	if e != nil {
		return nil, e
	}
	if pos != len(child) || int64(len(out)) != size {
		return nil, repSNErrMismatch
	}
	return out, nil
}
