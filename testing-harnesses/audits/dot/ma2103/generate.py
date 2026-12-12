from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();a=s.index('func newXDProgCache(');b=s.index('// xdProgCacheStats',a)
q=s[a:b]
def x(old,new,n=1):
 global q
 assert q.count(old)==n,(old,q.count(old))
 q=q.replace(old,new)
x('ghost: map[xdProgKey]struct{}{}, gq: make([]xdProgKey, xdProgGhostKeys),\n\t\tnext: map[[32]byte]int64{}, nq: make([][32]byte, xdProgScanKeys)}','''ghost: map[xdProgKey]struct{}{},
        next: map[[32]byte]int64{}}
    if ma2102Mode.Load()==0 {
        c.gq=make([]xdProgKey,xdProgGhostKeys)
        c.nq=make([][32]byte,xdProgScanKeys)
    }
    return c''')
x('return &xdProgCache{','c := &xdProgCache{')
x('if !ok {\n\t\tif old := c.nq[c.ni];','''if !ok && ma2102Mode.Load()==2 && len(c.nq)<xdProgScanKeys {
        c.nq=append(c.nq,sha)
    } else if !ok {
        if c.nq==nil {c.nq=make([][32]byte,xdProgScanKeys)}
        if old := c.nq[c.ni];''')
x('clear(c.gq)','''if ma2102Mode.Load()==2 {c.gq=c.gq[:0]} else {clear(c.gq)}''',2)
x('clear(c.nq)','''if ma2102Mode.Load()==2 {c.nq=c.nq[:0]} else {clear(c.nq)}''',2)
x('if old := c.gq[c.gi];','''if ma2102Mode.Load()==2 && len(c.gq)<xdProgGhostKeys {
        c.gq=append(c.gq,k)
        c.ghost[k]=struct{}{}
        return
    }
    if c.gq==nil {c.gq=make([]xdProgKey,xdProgGhostKeys)}
    if old := c.gq[c.gi];''')
p.write_text(s[:a]+'var ma2102Mode atomic.Int32\n\n'+q+s[b:])
