"""New research alternative: encode short-lived model links relative to each request."""
from pathlib import Path
import sys
from range_variants import change
s=Path(sys.argv[1]).read_text()
insert='''type repZSpos24 [3]byte

func (p repZSpos24) load() uint32 {
	return uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16
}

func repZSput24(v uint32) repZSpos24 {
	return repZSpos24{byte(v), byte(v>>8), byte(v>>16)}
}

'''
s=change(s,'type repZSmatchModel struct {',insert+'''type repZSmatchModel struct {
	head24, prev24 []repZSpos24 // range-only request-relative links
	origin int64''')
s=change(s,'return repZSnewMatchModelSpan(window, 0)','return repZSnewMatchModelSpan(window, 0, 0)')
s=change(s,'func repZSnewMatchModelSpan(window, span int64)', 'func repZSnewMatchModelSpan(window, span, origin int64)')
a='return &repZSmatchModel{window: window, hbits: hb, head: make([]uint32, 1<<hb), prev: make([]uint32, size), mask: size - 1, lo: math.MaxInt64}'
s=change(s,a,'''if span > 0 && span < 1<<24 && origin >= 0 && origin+span < 1<<32 {
		return &repZSmatchModel{window: window, hbits: hb, head24: make([]repZSpos24, 1<<hb), prev24: make([]repZSpos24, size), origin: origin, mask: size - 1, lo: math.MaxInt64}
	}
	'''+a)
s=change(s,'''for ; m.ins < limit; m.ins++ {
		i := m.ins - v.base''','''if m.head24 != nil {
		for ; m.ins < limit; m.ins++ {
			i := m.ins-v.base
			h := m.hash(v.buf[i:])
			m.prev24[uint32(m.ins)&m.mask] = m.head24[h]
			m.head24[h] = repZSput24(uint32(m.ins-m.origin)+1)
		}
		return
	}
	for ; m.ins < limit; m.ins++ {
		i := m.ins - v.base''')
a='''cur := v.buf[q-v.base : v.end-v.base]
	p := m.head[m.hash(cur)]'''
s=change(s,a,'''cur := v.buf[q-v.base : v.end-v.base]
	h := m.hash(cur)
	if m.head24 != nil {
		last := q
		for p, steps := m.head24[h].load(), 0; p != 0 && steps < repZSchainSteps; steps++ {
			src := m.origin+int64(p-1)
			if src >= last || q-src > m.window || src < v.base {
				return
			}
			if binary.LittleEndian.Uint32(v.buf[src-v.base:]) == binary.LittleEndian.Uint32(cur) && fn(src) {
				return
			}
			last = src
			p = m.prev24[uint32(src)&m.mask].load()
		}
		return
	}
	p := m.head[h]''')
s=change(s,'repZSnewMatchModelSpan(fh.window, end-lo)','repZSnewMatchModelSpan(fh.window, end-lo, lo-fplain)')
Path(sys.argv[2]).write_text(s)
