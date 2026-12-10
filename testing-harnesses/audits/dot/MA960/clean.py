from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func zipParse(');b=s.index('// zipWrite writes',a)
r=s[a:b]
def change(a,b):
 global r
 assert r.count(a)==1,a
 r=r.replace(a,b)
change('bad := func(what string) error', '''// Raw, skeleton and unit slices point into the same allocated table.
 // Charge that backing allocation once, not the lengths of selected views.
 tableCap:=cap(t)
 bad := func(what string) error''')
change('var out, plain, cost int64','var out, plain, unitCap int64')
change('cost += int64(len(s.raw)+len(s.skel)) + 64','if c.env.Cache!=nil {unitCap+=int64(cap(s.units))}')
change('c.env.Cache.putDerived(c.ID, segs, cost+int64(cap(segs))*120)','''// 120 and 24 conservatively cover zipSeg and a []byte header on
  // supported architectures, excluding allocator and cache bookkeeping.
  c.env.Cache.putDerived(c.ID,segs,int64(tableCap)+int64(cap(segs))*120+unitCap*24)''')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
