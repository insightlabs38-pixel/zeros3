"""Extend the BJ diagnostic after shapeq.py. Fallback still denotes
rejection by BJ's first projection. Spliced counts the subset BR
reroutes. Copied and added refer to the joined pass only."""
from pathlib import Path
import sys
out=Path(sys.argv[1])
s=(out/'zeros3.go').read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
extra='spliced groups available scratch copied added'.split()
edit('var shapeQ struct {','var shapeQ struct { '+', '.join(extra)+' atomic.Int64\n')
edit('pending = append(pending, plan)','''shapeQ.spliced.Add(size);shapeQ.groups.Add(1)
for _,e:=range exts[plan.lo:plan.hi]{shapeQ.available.Add(int64(len(e.p)))}
pending = append(pending, plan)''')
edit('dest = make([]byte, end-start)','shapeQ.scratch.Add(end-start); dest = make([]byte, end-start)')
edit('addBytes(p[:n], b[:n])','shapeQ.added.Add(int64(n));addBytes(p[:n], b[:n])')
edit('''} else if &p[0] != &b[0] {
				copy(p[:n], b[:n])''','''} else if &p[0] != &b[0] {
                shapeQ.copied.Add(int64(n))
                copy(p[:n], b[:n])''')
(out/'zeros3.go').write_text(s)
p=out/'zeros3_astra_lab_test.go'
s=p.read_text()
edit('shapeQ.plainCopy.Load()', 'shapeQ.plainCopy.Load(),'+','.join('shapeQ.'+n+'.Load()' for n in extra))
edit(' xorCopy plainCopy"', ' xorCopy plainCopy '+' '.join(extra)+'"')
p.write_text(s)
