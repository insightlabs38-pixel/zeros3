from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
if '\n\t"unsafe"\n' not in s:s=s.replace('\nimport (','\nimport (\n "unsafe"',1)
a=s.index('func zipParse(');b=s.index('// zipWrite writes',a)
r=s[a:b]
old='bad := func(what string) error'
assert r.count(old)==1
r=r.replace(old,'exactCost:=int64(cap(t))\n '+old)
old='cost += int64(len(s.raw)+len(s.skel)) + 64'
assert r.count(old)==1
r=r.replace(old,old+'\n exactCost+=int64(cap(s.units))*int64(unsafe.Sizeof([]byte(nil)))')
old='c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)'
assert r.count(old)==1
r=r.replace(old,'''exactCost+=int64(cap(segs))*int64(unsafe.Sizeof(zipSeg{}))
 ma951Owned.Store(c.ID,exactCost)
 charge:=cost+int64(cap(segs))*120
 if ma951Exact.Load(){charge=exactCost}
 c.env.Cache.putDerived(c.ID,segs,charge)''')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
