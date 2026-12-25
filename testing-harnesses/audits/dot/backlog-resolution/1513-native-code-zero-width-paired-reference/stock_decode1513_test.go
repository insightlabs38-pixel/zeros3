package main

import (
	"encoding/binary"
	"slices"
)

func (d *mcDecoder) joinStock1513(out []byte, runs []int, at, end [16]uint32) bool {
	d.at, d.ops, d.rest = at, 0, d.col[mcRest]
	i := 0
	for k, e := range runs {
		if k&1 == 1 {
			if i = d.codeStock1513(out[:e], i); i < 0 {
				return false
			}
		}
		if len(d.rest) < e-i {
			return false
		}
		copy(out[i:e], d.rest)
		d.rest = d.rest[e-i:]
		i = e
	}
	return d.ops == len(d.col[mcOps])-mcMargin && d.at == end && len(d.rest) == 0
}

// code puts the instructions of out[i:] together, as far as the margin, and returns where it ends, or -1.
func (d *mcDecoder) codeStock1513(out []byte, i int) int {
	ops, rest, val, p := d.col[mcOps], d.rest, d.val, d.ops
	at := d.at
	for len(out)-i >= mcMargin {
		if len(ops)-p < mcMargin { // the padding of ops is that long
			return -1
		}
		o := (*[mcMargin]byte)(ops[p:])
		n := uint(0)
		small := false
		lead := mcLead[o[0]]
		for lead == 2 {
			small = small || o[n] == 0x66
			if n++; n == 4 {
				lead = mcLead[o[4]] & 1
				break
			}
			lead = mcLead[o[n]]
		}
		rex := o[n]
		n += uint(lead)
		op := uint(o[n])
		n++
		f := mcJoin[op&1023]
		if f == mcEscape {
			switch op {
			case 0x0f:
				op = 1<<8 | uint(o[n&15])
				n++
				if op&^2 == 0x138 {
					op = (2+op>>1&1)<<8 | uint(o[n&15])
					n++
				}
			case 0xc5:
				op = 1<<8 | uint(o[(n+1)&15])
				n += 2
			case 0xc4:
				op = uint(max(1, o[n&15]&3))<<8 | uint(o[(n+2)&15])
				n += 3
			default:
				op = uint(max(1, o[n&15]&3))<<8 | uint(o[(n+3)&15])
				n += 4
			}
			f = mcJoin[op&1023]
		}
		*(*[16]byte)(out[i:]) = *(*[16]byte)(o[:]) // n is at most 14, and what follows overwrites the rest
		if f&16 != 0 {
			r := o[n&15]
			n++
			if f&32 != 0 && r>>3&7 > 1 {
				f = 0
			}
			k := mcMem[r]
			if k&16 != 0 {
				if k&32 != 0 && o[n&15]&7 == 5 {
					k = mcVDisp32
				}
				n++
			}
			i += int(n)
			k &= 15
			c := at[k]
			if uint(c) >= uint(len(val)) {
				return -1
			}
			binary.LittleEndian.PutUint32(out[i:], val[c]-uint32(i+4)&mcVFrom[k])
			w := mcVSize[k]
			i += int(w)
			at[k] = c + uint32(w+3)>>2
		} else {
			i += int(n)
		}
		p += int(n)
		k := f & 15
		if f&64 != 0 && (small || lead&(rex>>3) != 0 && op&^7 == 0xb8) {
			w := 8
			if small {
				w = 2
			}
			if len(rest) < w {
				return -1
			}
			copy(out[i:i+w], rest)
			rest = rest[w:]
			i += w
			continue
		}
		c := at[k]
		if uint(c) >= uint(len(val)) {
			return -1
		}
		binary.LittleEndian.PutUint32(out[i:], val[c]-uint32(i+4)&mcVFrom[k])
		w := mcVSize[k]
		i += int(w)
		at[k] = c + uint32(w+3)>>2
	}
	d.at, d.ops, d.rest = at, p, rest
	return i
}

func mcDecodeStock1513(out, b []byte) bool {
	if len(b) == 0 || b[0] > mcX86 {
		return false
	}
	d := mcDecoders.Get().(*mcDecoder)
	defer mcDecoders.Put(d)
	form := b[0]
	b = b[1:]
	if form < mcX86 {
		if len(out) < 4 || !d.block(out, b, mcPar{3, 4 - int(form)}) {
			return false
		}
		mcWords(out, int(form), true)
		return true
	}
	k, w := binary.Uvarint(b)
	if w <= 0 || k > uint64(len(b)) {
		return false
	}
	b = b[w:]
	d.runs = d.runs[:0]
	last := 0
	for range k {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)-last) {
			return false
		}
		last += int(v)
		d.runs, b = append(d.runs, last), b[w:]
	}
	if last != len(out) {
		return false
	}
	var n [mcCols]int
	sum := 0
	for i := range n {
		v, w := binary.Uvarint(b)
		if w <= 0 || v > uint64(len(out)-sum) || i >= mcWide && i <= mcImm32 && v&3 != 0 {
			return false
		}
		n[i], b = int(v), b[w:]
		sum += int(v)
	}
	if sum != len(out) { // every byte is in one column
		return false
	}
	ok := true
	d.val = append(d.val[:0], 0) // of kind 0
	var at, end [16]uint32
	for i, k := range n {
		if i == mcOps {
			continue
		}
		a := slices.Grow(d.col[i][:0], k+scPad)[:k]
		d.col[i] = a
		wide, planes := i >= mcWide && i <= mcImm32, false
		if wide {
			if len(b) == 0 || b[0] > 1 {
				return false
			}
			planes, b = b[0] == 1, b[1:]
		}
		q := k / 4
		if planes {
			for j := range 4 {
				if b, ok = d.column(a[j*q:(j+1)*q], b); !ok {
					return false
				}
			}
		} else if b, ok = d.column(a, b); !ok {
			return false
		}
		if i == mcRest {
			break
		}
		if !wide {
			q = k
		}
		at[i] = uint32(len(d.val))
		d.val = slices.Grow(d.val, q)[:len(d.val)+q]
		end[i] = uint32(len(d.val))
		v := d.val[at[i]:]
		switch {
		case planes:
			a0, a1, a2, a3 := a[:q], a[q:2*q], a[2*q:3*q], a[3*q:]
			for j := range v {
				v[j] = uint32(a0[j])<<24 | uint32(a1[j])<<16 | uint32(a2[j])<<8 | uint32(a3[j])
			}
		case wide:
			for j := range v {
				v[j] = binary.BigEndian.Uint32(a[4*j:])
			}
		default:
			for j := range v {
				v[j] = uint32(a[j])
			}
		}
		if i == mcJump {
			for j, x := range v {
				v[j] = x>>1 ^ -(x & 1)
			}
		}
	}
	m := n[mcOps]
	d.col[mcOps] = slices.Grow(d.col[mcOps][:0], m+mcMargin)[:m+mcMargin]
	clear(d.col[mcOps][m:])
	return d.block(d.col[mcOps][:m], b, mcPar{}) && d.joinStock1513(out, d.runs, at, end)
}
