from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
for name in ('repPQhybridPart','repPQhybridEncodeStd','repPQhybridEncodeRuns'):
 o=f'func {name}(vals []uint32,'
 assert s.count(o)==1
 s=s.replace(o,f'func {name}[T ~uint8 | ~uint32](vals []T,',1)
o='h, ok := repPQhybridPart(repPQdefsToU32(defs), c.levelBW(), lay.LvlExpl, lay.LvlHdrs, lay.LvlPad)'
assert s.count(o)==1
s=s.replace(o,'''var h []byte
    var ok bool
    if ma1084Mode.Load()==0 {
        h,ok=repPQhybridPart(repPQdefsToU32(defs),c.levelBW(),lay.LvlExpl,lay.LvlHdrs,lay.LvlPad)
    }else{
        h,ok=repPQhybridPart(defs,c.levelBW(),lay.LvlExpl,lay.LvlHdrs,lay.LvlPad)
    }''',1)
a=s.index('func repPQhybridEncodeStd')
b=s.index('// ID is the SHA-256',a)
q=s[a:b]
for o,n in [('e.put(v)','e.put(uint32(v))'),('v = vals[pos]','v = uint32(vals[pos])')]:
 assert q.count(o)==1
 q=q.replace(o,n,1)
(p/'src'/'zeros3.go').write_text(s[:a]+q+s[b:])
