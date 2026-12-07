#!/usr/bin/env python3
"""Prepare the scope-only segment layout candidate on the pinned predecessor."""
import difflib
import pathlib
import sys

src=pathlib.Path(sys.argv[1]).read_text()
s=src
def one(old,new):
    global s
    assert s.count(old)==1, (s.count(old),old)
    s=s.replace(old,new)

one("""// Port source: zeros3-z3/parquetz3/recipe.go
// Seg is one segment of the recipe.
type repPQSeg struct {""","""// Ordinary, width-only and nondata segments carry no slice backing
// descriptors. Explicit run headers, padding and DELTA prefixes use an
// operation-local immutable extra after construction.
type repPQsegLayout struct {
	LvlExpl, ValExpl, ValWidth bool
	ValBW                      int
	extra                      *repPQsegLayoutExtra
}

type repPQsegLayoutExtra struct {
	Delta            []byte
	LvlHdrs, ValHdrs []uint64
	LvlPad, ValPad   []uint32
}

func (l *repPQsegLayout) ensureExtra() *repPQsegLayoutExtra {
	if l.extra == nil {
		l.extra = new(repPQsegLayoutExtra)
	}
	return l.extra
}

func repPQcompactSegLayout(l repPQlayout) repPQsegLayout {
	s := repPQsegLayout{LvlExpl: l.LvlExpl, ValExpl: l.ValExpl, ValWidth: l.ValWidth, ValBW: l.ValBW}
	if l.Delta != nil || l.LvlHdrs != nil || l.LvlPad != nil || l.ValHdrs != nil || l.ValPad != nil {
		s.extra = &repPQsegLayoutExtra{l.Delta, l.LvlHdrs, l.ValHdrs, l.LvlPad, l.ValPad}
	}
	return s
}

func (l repPQsegLayout) expand() repPQlayout {
	p := repPQlayout{LvlExpl: l.LvlExpl, ValExpl: l.ValExpl, ValWidth: l.ValWidth, ValBW: l.ValBW}
	if e := l.extra; e != nil {
		p.Delta, p.LvlHdrs, p.ValHdrs, p.LvlPad, p.ValPad = e.Delta, e.LvlHdrs, e.ValHdrs, e.LvlPad, e.ValPad
	}
	return p
}

// Port source: zeros3-z3/parquetz3/recipe.go
// Seg is one segment of the recipe.
type repPQSeg struct {""")
a=s.index('type repPQSeg struct {'); b=s.index('\n}',a)
s=s[:a]+s[a:b].replace('repPQlayout','repPQsegLayout')+s[b:]
one('Lay: pi.Lay.retained(), Present: pi.Present', 'Lay: repPQcompactSegLayout(pi.Lay.retained()), Present: pi.Present')
one('''		levels, ok1 = repPQencodeLevels(pg, cs.spec, pc.defs, s.Lay)
		values, ok2 = repPQencodeValues(pg, cs.spec, dd, &pc, s.Lay)''','''		lay := s.Lay.expand()
		levels, ok1 = repPQencodeLevels(pg, cs.spec, pc.defs, lay)
		values, ok2 = repPQencodeValues(pg, cs.spec, dd, &pc, lay)''')
a=s.index('col := &r.Cols[s.Col]',s.index('func (r *repPQRecipe) Marshal'))
b=s.index('\n\t\t\t\t}',s.index('repPQappendExplicit(b, s.Lay.ValHdrs',a))
s=s[:a]+'lay := s.Lay.expand()\n\t\t\t\t'+s[a:b].replace('s.Lay.', 'lay.')+s[b:]
one('s.Lay.LvlHdrs, s.Lay.LvlPad = r.explicit(bits.Len(uint(col.MaxDef)), 1<<22)', 'extra := s.Lay.ensureExtra()\n\t\t\t\t\textra.LvlHdrs, extra.LvlPad = r.explicit(bits.Len(uint(col.MaxDef)), 1<<22)')
one('s.Lay.Delta = r.take(r.uv(uint64(lim.MaxPage)))', '''delta := r.take(r.uv(uint64(lim.MaxPage)))
				if delta != nil {
					s.Lay.ensureExtra().Delta = delta
				}''')
one('s.Lay.ValHdrs, s.Lay.ValPad = r.explicit(s.Lay.ValBW, 1<<22)', 'extra := s.Lay.ensureExtra()\n\t\t\t\textra.ValHdrs, extra.ValPad = r.explicit(s.Lay.ValBW, 1<<22)')
print(''.join(difflib.unified_diff(src.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')),end='')
