from pathlib import Path
s=Path("ma887/source/zeros3.go").read_text()
i=s.index("func parseSQLiteNode(");j=s.index("type repSQLiteDecoder",i);a=s[i:j]
sig="func parseSQLiteNode(nb []byte, want int64) ([]sqliteEntry, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma897Node(nb,want,0,want)
}
var ma897Mode atomic.Int32
var ma897Nodes atomic.Int64
var ma897Bodies atomic.Int64

func ma897Node(nb []byte,want,first,end int64)([]sqliteEntry,error) {
""",1)
a=a.replace("make([]sqliteEntry, 0, want)","make([]sqliteEntry, 0, end-first)",1)
a=a.replace("for int64(len(out)) < want {","for row:=int64(0);row<want;row++ {",1)
a=a.replace("len(out), want","row, want",1)
old="\t\tcopy(e.id[:], nb[pos:])\n\t\tpos += 32\n\t\tout = append(out, e)"
assert a.count(old)==1
a=a.replace(old,"""if row>=first && row<end {
   copy(e.id[:],nb[pos:])
   out=append(out,e)
  }
  pos+=32""",1)
s=s[:i]+a+s[j:]
i=s.index("func sqliteReadRange(");j=s.index("// encodeSQLite",i);a=s[i:j]
old='''		ents, err := rc.loadNode(c, k)
		if err != nil {
			return err
		}
		last := min((end-1)/ps, rc.pages-1, (k+1)*int64(rc.fanout)-1)
		c.prefetch(entryIDs(ents[pg-k*int64(rc.fanout) : last-k*int64(rc.fanout)+1]))
		for ; pg <= last && pos < end; pg++ {
			data, err := rc.page(c, ents[pg-k*int64(rc.fanout)], pg)
			if err != nil {
				return err
			}
			lo := pos - pg*ps
			hi := min(ps, end-pg*ps)
			if _, err := w.Write(data[lo:hi]); err != nil {'''
assert a.count(old)==1
a=a.replace(old,'''last:=min((end-1)/ps,rc.pages-1,(k+1)*int64(rc.fanout)-1)
 base:=k*int64(rc.fanout)
 mode:=ma897Mode.Load()
 var ents []sqliteEntry
 if mode&1!=0 {
  nb,e:=c.get(rc.nodes[k]);if e!=nil{return e}
  ma897Nodes.Add(1)
  ents,err=ma897Node(nb,rc.pagesIn(k),pg-base,last-base+1)
  base=pg
 }else{ents,err=rc.loadNode(c,k)}
 if err!=nil{return err}
 c.prefetch(entryIDs(ents[pg-base:last-base+1]))
 for ;pg<=last && pos<end;pg++{
  lo:=pos-pg*ps
  hi:=min(ps,end-pg*ps)
  ent:=ents[pg-base]
  var piece []byte
  if mode&2!=0 && ent.split && lo>=4{
   piece,err=ma897BodySide(c,rc,ent,pg,lo,hi)
  }else{
   var full []byte
   full,err=rc.page(c,ent,pg)
   if err==nil{piece=full[lo:hi]}
  }
  if err!=nil{return err}
  if _,err:=w.Write(piece);err!=nil{''',1)
a+="""
func ma897BodySide(c *repCall,rc *sqliteRecipe,e sqliteEntry,idx,lo,hi int64)([]byte,error){
 body,err:=c.getAny(e.id)
 if err!=nil{return nil,err}
 if idx==0 || len(body)!=rc.pageSize-4 {return nil,repCorrupt("SQLite split page component %d bytes",len(body))}
 head:=idx+2+e.delta
 if head<0 || head>1<<32-1 {return nil,repCorrupt("SQLite page %d head %d out of range",idx,head)}
 ma897Bodies.Add(1)
 return body[lo-4:hi-4],nil
}

"""
s=s[:i]+a+s[j:]
Path("ma897/src/zeros3.go").write_text(s)
