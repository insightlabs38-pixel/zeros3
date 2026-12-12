from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type xdProg struct {');b=s.index('type xdProgKey struct {',a)
r=s[a:b]
def rep(x,y):
 global r
 assert r.count(x)==1,(x,r.count(x))
 r=r.replace(x,y,1)
rep('off        []int64  // base offset (COPY)','off        []uint32 // base offsets: one word each, or low/high pairs')
rep('var dn int','var dn int\n stride:=1\n if ma2090Wide.Load(){stride=2}')
rep('dn += len(o.lit) + len(o.res)','dn += len(o.lit) + len(o.res)\n if o.off<0||o.off>int64(^uint32(0)){stride=2}')
rep('off: make([]int64, len(ops))','off: make([]uint32, len(ops)*stride)')
rep('p.rel[i], p.off[i], p.base[i], p.dat[i] = uint32(o.tpos-f.tpos), o.off, int8(o.base), xdNoData','''p.rel[i], p.base[i], p.dat[i] = uint32(o.tpos-f.tpos), int8(o.base), xdNoData
  p.off[i*stride]=uint32(o.off)
  if stride==2{p.off[i*stride+1]=uint32(uint64(o.off)>>32)}''')
rep('int64(len(p.rel))*17 + int64(cap(p.data)) + 160','int64(len(p.rel))*9 + int64(cap(p.off))*4 + int64(cap(p.data)) + 160')
rep('lo := uint32(off - p.tpos)','''lo := uint32(off - p.tpos)
 stride:=1
 if len(p.off)!=len(p.rel){stride=2}''')
rep('o := xdOp{tpos: p.tpos + int64(p.rel[i]), n: n, base: int(p.base[i]), off: p.off[i]}','''oOff:=uint64(p.off[i*stride])
  if stride==2{oOff|=uint64(p.off[i*stride+1])<<32}
  o := xdOp{tpos: p.tpos + int64(p.rel[i]), n: n, base: int(p.base[i]), off:int64(oOff)}''')
s=s[:a]+'var ma2090Wide atomic.Bool\nvar ma2097Guard atomic.Bool\n\n'+r+s[b:]
a=s.index('func (c *xdProgCache) admit(');b=s.index('// xdProgCacheStats',a)
r=s[a:b];q='if n > c.budget/8 || c.m[k] != nil {'
assert r.count(q)==1
r=r.replace(q,"""eligibility:=n
 if ma2097Guard.Load()&&len(p.off)==len(p.rel){eligibility+=int64(len(p.rel))*4}
 if eligibility>c.budget/8||c.m[k]!=nil{""")
p.write_text(s[:a]+r+s[b:])

