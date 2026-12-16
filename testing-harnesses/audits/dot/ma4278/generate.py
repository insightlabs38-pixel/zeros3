#!/usr/bin/env python3
"""Constrain native MA4268 suffix reuse to an active top-level served range."""
from pathlib import Path
from sys import argv
p,q=map(Path,argv[1:])
s=p.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one('carryAt     int64\n\tcarry       ncNumcoreCarrySuffix','carryAt     int64\n\tcarryEnd    int64 // bound of this served range; zero outside an eligible request\n\tcarry       ncNumcoreCarrySuffix')
one('zn.directRange = true','zn.directRange = true\n\t\tif !bg {\n\t\t\tzn.carryEnd = rng.end + 1\n\t\t}')
one('func (r *authObjReader) close() { r.ctx.close() }','''func (r *authObjReader) close() {
	r.ctx.close()
	if b, ok := r.body.(*authZN7Body); ok && b.directRange && !b.c.probeOnly {
		b.mu.Lock()
		b.carry, b.carryAt, b.carryEnd = ncNumcoreCarrySuffix{}, 0, 0
		b.mu.Unlock()
	}
}''')
one('b.carry, b.carryAt = ncNumcoreCarrySuffix{}, 0\n\tadjacent :=', '''b.carry, b.carryAt = ncNumcoreCarrySuffix{}, 0
	if b.carryEnd == 0 || !b.directRange || b.c.topRec != b.rec || b.c.probeOnly {
		return b.obj.ReadRange(context.Background(), off, n, b.res, b.opt)
	}
	adjacent :=''')
one('if end >= b.obj.FileLen {','if end >= b.carryEnd || end >= b.obj.FileLen {')
one('// Caller holds the body mutex. The carry is one verified target window,\n// scoped to the adjacent internal read of this authority body only.',
    '// Caller holds the body mutex. Reuse one verified suffix only between\n// adjacent writes inside an active top-level served byte range.')
q.write_text(s)
