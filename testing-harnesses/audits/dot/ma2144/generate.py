import sys
from pathlib import Path
p=Path(sys.argv[1]);s=p.read_text()
o='x.older[e.sha] = append(x.older[e.sha], prev.seq)'
assert s.count(o)==1
s=s.replace(o,'''older := x.older[e.sha]
            if ma2144Mode.Load()&1==0 || len(older)==0 || older[len(older)-1]!=prev.seq {
                x.older[e.sha] = append(older, prev.seq)
            }''')
o='outside := slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })'
assert s.count(o)==1
s=s.replace(o,'''var outside bool
            if ma2144Mode.Load()&2==0 || (w==e.loc && e.loc.kind==agTombFrame) {
                outside = slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })
            }''')
s=s.replace('func (x *agLog) apply(', 'func (x *agLog) apply(',1)
p.write_text(s+'\nvar ma2144Mode atomic.Int32\n')
