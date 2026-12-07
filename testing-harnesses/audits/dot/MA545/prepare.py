#!/usr/bin/env python3
"""Allocation-neutral field passing on MA540's candidate layout."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
once('''		lay := s.Lay.expand()
		levels, ok1 = repPQencodeLevels(pg, cs.spec, pc.defs, lay)
		values, ok2 = repPQencodeValues(pg, cs.spec, dd, &pc, lay)''','''		levels, ok1 = s.Lay.encodeLevels(pg, cs.spec, pc.defs)
		values, ok2 = s.Lay.encodeValues(pg, cs.spec, dd, &pc)''')
once('''func repPQencodeLevels(pg *repPQPage, c repPQcolSpec, defs []uint8, lay repPQlayout) ([]byte, bool) {
	if c.MaxDef == 0''','''func repPQencodeLevels(pg *repPQPage, c repPQcolSpec, defs []uint8, lay repPQlayout) ([]byte, bool) {
	return repPQencodeLevelFields(pg, c, defs, lay.LvlExpl, lay.LvlHdrs, lay.LvlPad)
}

func (l repPQsegLayout) encodeLevels(pg *repPQPage, c repPQcolSpec, defs []uint8) ([]byte, bool) {
	var hdr []uint64
	var pad []uint32
	if l.extra != nil {
		hdr, pad = l.extra.LvlHdrs, l.extra.LvlPad
	}
	return repPQencodeLevelFields(pg, c, defs, l.LvlExpl, hdr, pad)
}

func repPQencodeLevelFields(pg *repPQPage, c repPQcolSpec, defs []uint8, expl bool, hdr []uint64, pad []uint32) ([]byte, bool) {
	if c.MaxDef == 0''')
once('repPQdefsToU32(defs), c.levelBW(), lay.LvlExpl, lay.LvlHdrs, lay.LvlPad','repPQdefsToU32(defs), c.levelBW(), expl, hdr, pad')
a=s.index('func repPQencodeValues('); b=s.index('\n// Port source:',a+1)
v=s[a:b]
first='func repPQencodeValues(pg *repPQPage, c repPQcolSpec, d *repPQdict, pc *repPQpageContent, lay repPQlayout) ([]byte, bool) {'
assert v.startswith(first)
w=v[len(first):]
for k,new in [('Delta','delta'),('ValHdrs','hdr'),('ValPad','pad'),('ValExpl','expl'),('ValWidth','width'),('ValBW','bits')]:
    w=w.replace('lay.'+k,new)
s=s[:a]+first+'''
	return repPQencodeValueFields(pg, c, d, pc, lay.ValExpl, lay.ValWidth, lay.ValBW, lay.Delta, lay.ValHdrs, lay.ValPad)
}

func (l repPQsegLayout) encodeValues(pg *repPQPage, c repPQcolSpec, d *repPQdict, pc *repPQpageContent) ([]byte, bool) {
	var delta []byte
	var hdr []uint64
	var pad []uint32
	if l.extra != nil {
		delta, hdr, pad = l.extra.Delta, l.extra.ValHdrs, l.extra.ValPad
	}
	return repPQencodeValueFields(pg, c, d, pc, l.ValExpl, l.ValWidth, l.ValBW, delta, hdr, pad)
}

func repPQencodeValueFields(pg *repPQPage, c repPQcolSpec, d *repPQdict, pc *repPQpageContent, expl, width bool, bits int, delta []byte, hdr []uint64, pad []uint32) ([]byte, bool) {'''+w+s[b:]
p.write_text(s)
