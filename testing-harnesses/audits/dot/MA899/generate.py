from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func sqliteReadRange(");j=s.index("// encodeSQLite",i);a=s[i:j]
old='''			data, err := rc.page(c, ents[pg-k*int64(rc.fanout)], pg)
			if err != nil {
				return err
			}
			lo := pos - pg*ps
			hi := min(ps, end-pg*ps)
			if _, err := w.Write(data[lo:hi]); err != nil {'''
assert a.count(old)==1
a=a.replace(old,'''lo:=pos-pg*ps
 hi:=min(ps,end-pg*ps)
 e:=ents[pg-k*int64(rc.fanout)]
 var piece []byte
 if ma899Mode.Load() && n<=4096 && e.split && lo>=4 {
  piece,err=ma899BodySide(c,rc,e,pg,lo,hi)
 }else{
  var full []byte
  full,err=rc.page(c,e,pg)
  if err==nil{piece=full[lo:hi]}
 }
 if err!=nil{return err}
 if _,err:=w.Write(piece);err!=nil{''',1)
v=Path("ma897/src/zeros3.go").read_text()
v=v[v.index("func ma897BodySide("):]
v=v[:v.index("// encodeSQLite")].replace("ma897","ma899")
s=s[:i]+"var ma899Mode atomic.Bool\nvar ma899Bodies atomic.Int64\n\n"+a+v+s[j:]
Path("ma899/src/zeros3.go").write_text(s)
