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
s=p.read_text()
a=s.index("type xdProgCache struct {");b=s.index("// xdProgCacheStats",a)
q=s[a:b]
def x(o,n,count=1):
 global q
 assert q.count(o)==count,(o,q.count(o))
 q=q.replace(o,n)
x('gq         []xdProgKey','gq         []xdProgKey\n ghostBlock []*[64]xdProgKey')
x('nq   [][32]byte','nq   [][32]byte\n scanBlock []*[32][32]byte')
x('if !ok && ma2102Mode.Load() == 2','if !ok && ma2102Mode.Load() == 2') if False else None
x('if !ok && ma2102Mode.Load()==2', '''if !ok && ma2102Mode.Load()==3 {
        if c.scanBlock==nil {c.scanBlock=make([]*[32][32]byte,xdProgScanKeys/32)}
        block:=c.scanBlock[c.ni/32]
        if block==nil {
            block=new([32][32]byte)
            c.scanBlock[c.ni/32]=block
        }
        if old:=block[c.ni%32];old!=([32]byte{}) {delete(c.next,old)}
        block[c.ni%32]=sha
        c.ni=(c.ni+1)%xdProgScanKeys
    } else if !ok && ma2102Mode.Load()==2''')
x('if ma2102Mode.Load()==2 {c.gq=c.gq[:0]} else {clear(c.gq)}','''if ma2102Mode.Load()==3 {
       for _,block:=range c.ghostBlock {if block!=nil {clear(block[:])}}
    } else if ma2102Mode.Load()==2 {c.gq=c.gq[:0]} else {clear(c.gq)}''',2)
x('if ma2102Mode.Load()==2 {c.nq=c.nq[:0]} else {clear(c.nq)}','''if ma2102Mode.Load()==3 {
       for _,block:=range c.scanBlock {if block!=nil {clear(block[:])}}
    } else if ma2102Mode.Load()==2 {c.nq=c.nq[:0]} else {clear(c.nq)}''',2)
x('if ma2102Mode.Load()==2 && len(c.gq)<xdProgGhostKeys', '''if ma2102Mode.Load()==3 {
        if c.ghostBlock==nil {c.ghostBlock=make([]*[64]xdProgKey,xdProgGhostKeys/64)}
        block:=c.ghostBlock[c.gi/64]
        if block==nil {
            block=new([64]xdProgKey)
            c.ghostBlock[c.gi/64]=block
        }
        if old:=block[c.gi%64];old!=(xdProgKey{}) {delete(c.ghost,old)}
        block[c.gi%64]=k
        c.gi=(c.gi+1)%xdProgGhostKeys
        c.ghost[k]=struct{}{}
        return
    }
    if ma2102Mode.Load()==2 && len(c.gq)<xdProgGhostKeys''')
p.write_text(s[:a]+q+s[b:])
