package main

import (
	"bytes"
	"math/bits"
	"unsafe"
)

func lr66CompileFlatDirect(f xdFrame, ops []xdOp, lite bool) lr65Plan {
	dense := func() lr65Plan { return lr65CompilePacked(f, ops) }
	total := 0
	for _, o := range ops {
		total += len(o.res)
	}
	if total < 256 || f.span <= 0 || f.span > xdMaxObject {
		return dense()
	}
	nz, nr := 0, 0
	last := int64(-2)
	for _, o := range ops {
		if lite {
			nz += len(o.res) - bytes.Count(o.res, []byte{0})
			continue
		}
		for j, v := range o.res {
			if v == 0 {
				continue
			}
			pos := o.tpos - f.tpos + int64(j)
			nz++
			if pos != last+1 {
				nr++
			}
			last = pos
		}
	}
	words := int((f.span + 63) >> 6)
	sz := 5
	if f.span <= 65536 {
		sz = 3
	}
	costs := [3]int{sz * nz, 12*words + nz, 12*nr + nz}
	best := total - int(unsafe.Sizeof(lr65Flat{})) - 48
	picked := 0
	for k, n := range costs {
		if n < best && (!lite || k+1 != lr65Runs) {
			best, picked = n, k+1
		}
	}
	if picked == 0 {
		return dense()
	}
	p := &lr65Flat{r: lr65Resid{start: f.tpos, n: int(f.span), values: make([]byte, 0, nz)}}
	switch picked {
	case lr65List:
		if sz == 3 {
			p.short = make([]uint16, 0, nz)
		} else {
			p.r.indexes = make([]uint32, 0, nz)
		}
	case lr65Bitmap:
		p.r.words = make([]uint64, words)
		p.r.rank = make([]uint32, words)
	case lr65Runs:
		p.r.runs = make([]lr65Run, 0, nr)
	}
	short := append([]xdOp(nil), ops...)
	last = -2
	for i, o := range ops {
		short[i].res = nil
		for j, v := range o.res {
			if v == 0 {
				continue
			}
			pos := o.tpos - f.tpos + int64(j)
			switch picked {
			case lr65List:
				if sz == 3 {
					p.short = append(p.short, uint16(pos))
				} else {
					p.r.indexes = append(p.r.indexes, uint32(pos))
				}
			case lr65Bitmap:
				p.r.words[pos>>6] |= uint64(1) << (uint(pos) & 63)
			case lr65Runs:
				if pos == last+1 {
					p.r.runs[len(p.r.runs)-1].n++
				} else {
					p.r.runs = append(p.r.runs, lr65Run{uint32(pos), 1, uint32(len(p.r.values))})
				}
			}
			p.r.values = append(p.r.values, v)
			last = pos
		}
	}
	if picked == lr65Bitmap {
		var n uint32
		for i, w := range p.r.words {
			p.r.rank[i] = n
			n += uint32(bits.OnesCount64(w))
		}
	}
	switch v := lr65CompilePacked(f, short).(type) {
	case *lr65Packed:
		p.packed = v
	case *lr65Prog:
		p.inner = v.inner
	}
	return p
}
