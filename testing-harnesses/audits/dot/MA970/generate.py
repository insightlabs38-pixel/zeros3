from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func (rc *sqliteRecipe) page(');b=s.index('// encodeSQLite analyses',a);r=s[a:b]
old='''		for ; pg <= last && pos < end; pg++ {
			data, err := rc.page(c, ents[pg-k*int64(rc.fanout)], pg)'''
assert r.count(old)==1
r=r.replace(old,'''		for ; pg <= last && pos < end; pg++ {
    e:=ents[pg-k*int64(rc.fanout)]
    lo,hi:=pos-pg*ps,min(ps,end-pg*ps)
    if ma970Mode.Load()&&e.split&&lo>=4 {
     body,err:=c.getAny(e.id)
     if err!=nil{return err}
     if pg==0||len(body)!=rc.pageSize-4 {return repCorrupt("SQLite split page component %d bytes",len(body))}
     head:=pg+2+e.delta
     if head<0||head>1<<32-1{return repCorrupt("SQLite page %d head %d out of range",pg,head)}
     if _,err:=w.Write(body[lo-4:hi-4]);err!=nil{return err}
     pos=pg*ps+hi
     continue
    }
    data, err := rc.page(c,e, pg)''')
# Preserve a single incumbent calculation and a single incumbent writer call.
old='''			lo := pos - pg*ps
			hi := min(ps, end-pg*ps)
'''
assert r.count(old)==1
r=r.replace(old,'')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
q=(p.parent/'ma967/src/ma967_test.go').read_text().replace('MA967','MA970').replace('ma967','ma970')
q=q.replace('ma970Mode atomic.Int64','ma970Mode atomic.Bool').replace('modes := []int64{0, 1, 2, 4, 7}','modes := []bool{false,true}').replace('arm=%d','arm=%v').replace('mode=%d','mode=%v').replace('ma970Mode.Store(0)','ma970Mode.Store(false)').replace('../data/','../../ma967/data/')
a='''			for _, lane := range []struct {'''
assert q.count(a)==1
b='''var split,full int
 for i:=1;i<len(data)/f.ps;i++{
  if data[i*f.ps]==0&&split==0{split=i}
  if data[i*f.ps]!=0&&full==0{full=i}
  if split!=0&&full!=0{break}
 }
 if split==0||full==0{t.Fatal("need split and whole page fixtures")}
 t.Logf("MA970 fixture=%s split=%d full=%d",f.name,split,full)
'''+a
q=q.replace(a,b)
a=q.index('{"one-page",');b=q.index('\n\t\t\t} {',a)
q=q[:a]+'''{"split-body",split*f.ps+49,197},
    {"split-cross-head",split*f.ps+2,177},
    {"split-tail",split*f.ps+f.ps-111,110},
    {"full-control",full*f.ps+37,198},
    {"wide-control",f.ps*713+39,64<<10},'''+q[b:]
(p/'src'/'ma970_test.go').write_text(q)
