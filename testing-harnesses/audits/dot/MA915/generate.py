from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma907/source/zeros3.go').read_text()
n='int64(len(binary.AppendUvarint(nil, uint64(cl+r.length))))'
assert s.count(n)==1
s=s.replace(n,'int64((bits.Len64(uint64(cl+r.length)|1)+6)/7)')
a=s.index('func carOf(');b=s.index('// encodeCAR',a)
r=s[a:b]
def f(old,new):
 global r
 assert r.count(old)==1,(old,r.count(old))
 r=r.replace(old,new,1)
f('if cache := c.env.Cache; cache != nil {','if cache := c.env.Cache; cache != nil && !ma915Cold.Load() {')
i=r.index('func carReadRange(');r0,r=r[:i],r[i:]
f('var pre []byte','var pre []byte\n bodyEnd:=int64(-1)')
f('pre = append(append(append(pre, carV2Pragma...), hdr[:]...), rep.padBefore...)','''pre = append(append(append(pre, carV2Pragma...), hdr[:]...), rep.padBefore...)
 if ma915Mode.Load()!=0 && rep.hdrExact==nil {
   bodyEnd=int64(len(pre))+int64(binary.LittleEndian.Uint64(hdr[24:]))
 }''')
f('var buf []byte\n\tfor i := range rep.refs {','''var buf []byte
 start:=0
 if bodyEnd>=pos && off>=bodyEnd {start=len(rep.refs);pos=bodyEnd;ma915Jumps.Add(1)}
 walked:=int64(0);defer func(){ma915Walks.Add(walked)}()
 for i:=start;i<len(rep.refs);i++{walked++''')
(p/'src/zeros3.go').write_text(s[:a]+r0+r+s[b:])
