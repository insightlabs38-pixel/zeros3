from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma994/source/zeros3.go').read_text()
a=s.index('type exeTables struct {')
b=s.index('// 16e6. Verified decoded-window cache',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('type exeTables struct {','type exeTables struct {\n compact *ma997Units')
edit('if va, ok := t.units[uint32(w)]; ok {','if va, ok := t.ma997Find(uint32(w)); ok {')
edit('va, unit := t.units[v]','va, unit := t.ma997Find(v)')
edit('''	if _, t.units, err = exeParseUnitsMode(ub, false); err != nil {
		return nil, nil, repCorrupt("executable unit table")
	}
	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID, t, int64(len(t.units))*48+int64(len(t.except))*40+int64(len(tb))+1024)
	}''','''
        if mode:=ma997Mode.Load();mode==1||mode==2{t.compact=ma997Build(ub,mode)}
        var units int64
        if t.compact==nil{
         if _,t.units,err=exeParseUnitsMode(ub,false);err!=nil{return nil,nil,repCorrupt("executable unit table")}
         units=int64(len(t.units))
        }else{units=int64(t.compact.n)}
        if c.env.Cache!=nil{c.env.Cache.putDerived(c.ID,t,units*48+int64(len(t.except))*40+int64(len(tb))+1024)}
''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
