package main

import (
	"sort"
	"unsafe"
)

type lr65Packed struct {
	start, span int64
	rel         []uint16
	wide        []uint32
	src, dataAt []uint32
	base        []int8
	data        []byte
}

func lr65CompilePacked(f xdFrame, ops []xdOp) lr65Plan {
	if len(ops) == 0 || f.span <= 0 || f.span > xdMaxObject || ops[0].tpos != f.tpos {
		return &lr65Prog{inner: xdCompile(f, ops)}
	}
	var dn int
	for _, o := range ops {
		if o.base >= 0 && (o.off < 0 || o.off > int64(^uint32(0))) {
			return &lr65Prog{inner: xdCompile(f, ops)}
		}
		dn += len(o.lit) + len(o.res)
	}
	p := &lr65Packed{start: f.tpos, span: f.span, src: make([]uint32, len(ops)), dataAt: make([]uint32, len(ops)), base: make([]int8, len(ops)), data: make([]byte, 0, dn)}
	if f.span <= 65536 {
		p.rel = make([]uint16, len(ops))
	} else {
		p.wide = make([]uint32, len(ops))
	}
	at := f.tpos
	for i, o := range ops {
		if o.tpos != at || o.n <= 0 || o.base >= xdMaxBases || o.base < -1 {
			return &lr65Prog{inner: xdCompile(f, ops)}
		}
		if len(p.rel) > 0 {
			p.rel[i] = uint16(at - f.tpos)
		} else {
			p.wide[i] = uint32(at - f.tpos)
		}
		p.src[i], p.dataAt[i], p.base[i] = uint32(o.off), xdNoData, int8(o.base)
		if o.base < 0 || o.res != nil {
			v := o.lit
			if o.base >= 0 {
				v = o.res
			}
			if int64(len(v)) != o.n {
				return &lr65Prog{inner: xdCompile(f, ops)}
			}
			p.dataAt[i] = uint32(len(p.data))
			p.data = append(p.data, v...)
		}
		at += o.n
	}
	if at != f.tpos+f.span {
		return &lr65Prog{inner: xdCompile(f, ops)}
	}
	return p
}
func (p *lr65Packed) ready() bool { return len(p.base) > 0 }
func (p *lr65Packed) resident() int64 {
	return int64(2*cap(p.rel)+4*cap(p.wide)+4*cap(p.src)+4*cap(p.dataAt)+cap(p.base)+cap(p.data)) + int64(unsafe.Sizeof(lr65Packed{}))
}
func (p *lr65Packed) position(i int) int64 {
	if len(p.rel) > 0 {
		return p.start + int64(p.rel[i])
	}
	return p.start + int64(p.wide[i])
}
func (p *lr65Packed) exec(x *authExecState, bases []authBody, q []byte, off int64) (int, error) {
	sc := xdOpScratch.Get().(*[]xdOp)
	defer xdOpScratch.Put(sc)
	start := sort.Search(len(p.base), func(i int) bool { return p.position(i) > off }) - 1
	wrote := 0
	end := off + int64(len(q))
	at := start
	for wrote < len(q) {
		ops := (*sc)[:0]
		for ; at < len(p.base) && p.position(at) < end && len(ops) < xdMatOps; at++ {
			pos, z := p.position(at), p.start+p.span
			if at+1 < len(p.base) {
				z = p.position(at + 1)
			}
			n := z - pos
			o := xdOp{tpos: pos, n: n, base: int(p.base[at]), off: int64(p.src[at])}
			if j := p.dataAt[at]; j != xdNoData {
				v := p.data[j : int64(j)+n : int64(j)+n]
				if o.base < 0 {
					o.lit = v
				} else {
					o.res = v
				}
			}
			ops = append(ops, o)
		}
		n, e := x.exec(ops, bases, q[wrote:], off+int64(wrote))
		clear(ops)
		*sc = ops[:0]
		wrote += n
		if e != nil {
			return wrote, e
		}
		if n == 0 {
			return wrote, errDelta
		}
	}
	return wrote, nil
}
