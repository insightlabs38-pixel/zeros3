from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func (t *exeTables) restorePtrs(')
b=s.index('func exeUnitTable(',a)
h=s[a:b]
for old,new in [('if va, ok := t.units[uint32(w)]; ok {','if va, ok := ma995TraceLookup(t.units,uint32(w),true); ok {'),
 ('va, unit := t.units[v]','va, unit := ma995TraceLookup(t.units,v,false)')]:
 assert h.count(old)==1
 h=h.replace(old,new)
(p/'src'/'zeros3.go').write_text(s[:a]+h+s[b:])
