package main

import (
	"math/bits"
	"sort"
	"unsafe"
)

type lr65Plan interface {
	exec(x *authExecState, bases []authBody, out []byte, off int64) (int, error)
	resident() int64
	ready() bool
}

func (p *lr65Prog) ready() bool { return p.inner != nil }

type lr65Flat struct {
	inner  *xdProg
	packed *lr65Packed
	r      lr65Resid
	short  []uint16
}

func (p *lr65Flat) ready() bool { return p.inner != nil || p.packed != nil }
func (p *lr65Flat) resident() int64 {
	r := p.r
	n := int64(0)
	if p.packed != nil {
		n = p.packed.resident()
	} else {
		n = p.inner.size()
	}
	return n + int64(unsafe.Sizeof(lr65Flat{})) + int64(2*cap(p.short)+4*cap(r.indexes)+8*cap(r.words)+4*cap(r.rank)+cap(r.values)+12*cap(r.runs))
}
func (p *lr65Flat) exec(x *authExecState, bases []authBody, out []byte, off int64) (n int, e error) {
	if p.packed != nil {
		n, e = p.packed.exec(x, bases, out, off)
	} else {
		n, e = xdExecShared(x, p.inner, bases, out, off)
	}
	if n <= 0 {
		return
	}
	if len(p.short) > 0 {
		lo, hi := off-p.r.start, off+int64(n)-p.r.start
		j := sort.Search(len(p.short), func(i int) bool { return int64(p.short[i]) >= lo })
		for ; j < len(p.short) && int64(p.short[j]) < hi; j++ {
			out[int64(p.short[j])-lo] += p.r.values[j]
		}
	} else {
		p.r.apply(out[:n], off)
	}
	return
}
func lr65CompileFlat(f xdFrame, ops []xdOp, mode int) lr65Plan {
	dense := func() lr65Plan { return &lr65Prog{inner: xdCompile(f, ops)} }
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
		if n < best && (mode == lr65Adaptive || mode == k+1) {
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
	p.inner = xdCompile(f, short)
	return p
}
