from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma997/src/zeros3.go').read_text()
a=s.index('func exeLoad(');b=s.index('type repExeDecoder',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('tb, err := readTable(c, int(nt), 16<<20)','ma999Decoded.Add(1)\n\ttb, err := readTable(c, int(nt), 16<<20)')
edit('mode == 1 || mode == 2','mode == 1 || mode == 2 || mode == 3')
edit('t.compact = ma997Build(ub, mode)','t.compact = ma997Build(ub, min(1,mode))')
edit('c.env.Cache.putDerived(c.ID, t, units*48+int64(len(t.except))*40+int64(len(tb))+1024)','''rowCharge:=units*48
 if ma997Mode.Load()==3&&t.compact!=nil{
  rowCharge=int64(cap(t.compact.rows))*8+128
 }
 c.env.Cache.putDerived(c.ID,t,rowCharge+int64(len(t.except))*40+int64(len(tb))+1024)''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
