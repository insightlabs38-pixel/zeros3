from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func (rc *sqliteRecipe) page(");j=s.index("func entryIDs(",i);a=s[i:j]
sig="func (rc *sqliteRecipe) page(c *repCall, e sqliteEntry, idx int64) ([]byte, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return rc.ma904Page(c,e,idx,nil)
}
var ma904Mode atomic.Bool
var ma904Reuse atomic.Int64
func (rc *sqliteRecipe) ma904Page(c *repCall,e sqliteEntry,idx int64,scratch *[]byte)([]byte,error) {
""",1)
old='''	out := make([]byte, 0, rc.pageSize)
	out = binary.BigEndian.AppendUint32(out, uint32(head))
	return append(out, body...), nil'''
assert a.count(old)==1
a=a.replace(old,'''var out []byte
 if scratch!=nil{out=(*scratch)[:0]}
 if cap(out)<rc.pageSize{out=make([]byte,0,rc.pageSize)}else{ma904Reuse.Add(1)}
 out=binary.BigEndian.AppendUint32(out,uint32(head))
 out=append(out,body...)
 if scratch!=nil{*scratch=out}
 return out,nil''',1)
s=s[:i]+a+s[j:]
i=s.index("func (repSQLiteDecoder) Decode(");j=s.index("func (repSQLiteDecoder) Expand(",i);a=s[i:j]
a=a.replace("for k := int64(0);","""var buf []byte
 var scratch *[]byte
 if ma904Mode.Load() && rc.pageSize>=16<<10 && rc.pages>=2{scratch=&buf}
 for k:=int64(0);""",1)
a=a.replace("rc.page(c, e, k*int64(rc.fanout)+int64(j))","rc.ma904Page(c,e,k*int64(rc.fanout)+int64(j),scratch)")
assert "ma904Page" in a
s=s[:i]+a+s[j:]
i=s.index("func sqliteReadRange(");j=s.index("// encodeSQLite",i);a=s[i:j]
a=a.replace("for pos := off;","""var buf []byte
 var scratch *[]byte
 if ma904Mode.Load() && rc.pageSize>=16<<10 && n>=512<<10{scratch=&buf}
 for pos:=off;""",1)
a=a.replace("rc.page(c, ents[pg-k*int64(rc.fanout)], pg)","rc.ma904Page(c,ents[pg-k*int64(rc.fanout)],pg,scratch)")
assert "ma904Page" in a
s=s[:i]+a+s[j:]
Path("ma904/src/zeros3.go").write_text(s)
