package main

import (
	"sort"
	"unsafe"
)

const lr65TileSize = 128
const lr65DenseTile = uint32(1 << 31)

type lr65TileProg struct {
	inner       *xdProg
	packed      *lr65Packed
	start, span int64
	dir         []uint32
	data        []byte
}

func (p *lr65TileProg) ready() bool { return p.inner != nil || p.packed != nil }
func (p *lr65TileProg) resident() int64 {
	n := int64(0)
	if p.packed != nil {
		n = p.packed.resident()
	} else {
		n = p.inner.size()
	}
	return n + int64(4*cap(p.dir)+cap(p.data)) + int64(unsafe.Sizeof(lr65TileProg{}))
}
func lr65CompileTiles(f xdFrame, ops []xdOp) lr65Plan {
	dense := func() lr65Plan { return &lr65Prog{inner: xdCompile(f, ops)} }
	total := 0
	for _, o := range ops {
		total += len(o.res)
	}
	if total < 256 || f.span <= 0 || f.span > xdMaxObject {
		return dense()
	}
	tiles := int((f.span + lr65TileSize - 1) / lr65TileSize)
	if 4*(tiles+1)+int(unsafe.Sizeof(lr65TileProg{}))+48 >= total {
		return dense()
	}
	counts := make([]uint8, tiles)
	for _, o := range ops {
		for i, v := range o.res {
			if v != 0 {
				counts[(o.tpos-f.tpos+int64(i))/lr65TileSize]++
			}
		}
	}
	n := 0
	for j, c := range counts {
		if c >= 32 {
			n += min(lr65TileSize, int(f.span)-j*lr65TileSize)
		} else {
			n += 2 * int(c)
		}
	}
	if n+4*(tiles+1)+int(unsafe.Sizeof(lr65TileProg{}))+48 >= total {
		return dense()
	}
	p := &lr65TileProg{start: f.tpos, span: f.span, dir: make([]uint32, tiles+1), data: make([]byte, n)}
	pos := 0
	for j, c := range counts {
		p.dir[j] = uint32(pos)
		if c >= 32 {
			p.dir[j] |= lr65DenseTile
			pos += min(lr65TileSize, int(f.span)-j*lr65TileSize)
		} else {
			pos += 2 * int(c)
		}
	}
	p.dir[tiles] = uint32(pos)
	short := append([]xdOp(nil), ops...)
	cursors := make([]uint8, tiles)
	for j, o := range ops {
		short[j].res = nil
		for i, v := range o.res {
			if v == 0 {
				continue
			}
			off := int(o.tpos-f.tpos) + i
			k, r := off/lr65TileSize, off%lr65TileSize
			base := int(p.dir[k] &^ lr65DenseTile)
			if p.dir[k]&lr65DenseTile != 0 {
				p.data[base+r] = v
			} else {
				z := int(cursors[k])
				p.data[base+z] = byte(r)
				p.data[base+int(counts[k])+z] = v
				cursors[k]++
			}
		}
	}
	p.inner = xdCompile(f, short)
	return p
}
func (p *lr65TileProg) exec(x *authExecState, bases []authBody, out []byte, off int64) (int, error) {
	var n int
	var e error
	if p.packed != nil {
		n, e = p.packed.exec(x, bases, out, off)
	} else {
		n, e = xdExecShared(x, p.inner, bases, out, off)
	}
	if n <= 0 {
		return n, e
	}
	lo, hi := int(off-p.start), int(off-p.start)+n
	for j := lo / lr65TileSize; j <= (hi-1)/lr65TileSize; j++ {
		a, z := int(p.dir[j]&^lr65DenseTile), int(p.dir[j+1]&^lr65DenseTile)
		if a == z {
			continue
		}
		rel := j * lr65TileSize
		l, h := max(0, lo-rel), min(lr65TileSize, hi-rel)
		origin := rel - lo
		if p.dir[j]&lr65DenseTile != 0 {
			q, r := out[origin+l:origin+h], p.data[a+l:a+h]
			for v := range q {
				q[v] += r[v]
			}
		} else {
			k := (z - a) / 2
			loc, val := p.data[a:a+k], p.data[a+k:z]
			i := 0
			if l != 0 {
				i = sort.Search(len(loc), func(i int) bool { return int(loc[i]) >= l })
			}
			for ; i < len(loc) && int(loc[i]) < h; i++ {
				out[origin+int(loc[i])] += val[i]
			}
		}
	}
	return n, e
}
