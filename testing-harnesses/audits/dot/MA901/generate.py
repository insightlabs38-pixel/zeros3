from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func (rc *sqliteRecipe) page(");j=s.index("func entryIDs(",i);a=s[i:j]
sig="func (rc *sqliteRecipe) page(c *repCall, e sqliteEntry, idx int64) ([]byte, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return rc.ma901Page(c,e,idx,nil)
}

var ma901Mode atomic.Bool
var ma901Reuse atomic.Int64

func (rc *sqliteRecipe) ma901Page(c *repCall,e sqliteEntry,idx int64,buf []byte)([]byte,error) {
""",1)
old="out := make([]byte, 0, rc.pageSize)"
assert a.count(old)==1
a=a.replace(old,"""out:=buf[:0]
 if cap(out)<rc.pageSize {out=make([]byte,0,rc.pageSize)}else{ma901Reuse.Add(1)}""",1)
a+="""
func (rc *sqliteRecipe) ma901ReadPage(c *repCall,e sqliteEntry,idx int64,scratch *[]byte)([]byte,error){
 if !ma901Mode.Load() || !e.split {return rc.page(c,e,idx)}
 p,err:=rc.ma901Page(c,e,idx,*scratch)
 if err==nil{*scratch=p}
 return p,err
}

"""
s=s[:i]+a+s[j:]
i=s.index("func (repSQLiteDecoder) Decode(");j=s.index("func (repSQLiteDecoder) Expand(",i);a=s[i:j]
old="for k := int64(0);"
assert a.count(old)==1
a=a.replace(old,"var scratch []byte\n "+old,1)
a=a.replace("rc.page(c, e, k*int64(rc.fanout)+int64(j))","rc.ma901ReadPage(c,e,k*int64(rc.fanout)+int64(j),&scratch)")
assert "ma901ReadPage" in a
s=s[:i]+a+s[j:]
i=s.index("func sqliteReadRange(");j=s.index("// encodeSQLite",i);a=s[i:j]
a=a.replace("for pos := off;","var scratch []byte\n for pos:=off;",1)
a=a.replace("rc.page(c, ents[pg-k*int64(rc.fanout)], pg)","rc.ma901ReadPage(c,ents[pg-k*int64(rc.fanout)],pg,&scratch)")
assert "ma901ReadPage" in a
s=s[:i]+a+s[j:]
Path("ma901/src/zeros3.go").write_text(s)
