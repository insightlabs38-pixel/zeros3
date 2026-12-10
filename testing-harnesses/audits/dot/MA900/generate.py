from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func parseSQLiteRecipe(");j=s.index("func (rc *sqliteRecipe) pagesIn",i);a=s[i:j]
sig="func parseSQLiteRecipe(head []byte, nodes [][32]byte) (*sqliteRecipe, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma900Geometry(head,nodes,len(nodes))
}
func ma900Geometry(head []byte,nodes [][32]byte,count int)(*sqliteRecipe,error){
""",1).replace("int64(len(nodes)) != want","int64(count) != want").replace('len(nodes), want','count, want')
s=s[:i]+a+s[j:]
i=s.index("func sqliteReadRange(");j=s.index("// encodeSQLite",i);a=s[i:j]
old="rc, err := sqliteOf(c)"
assert a.count(old)==1
a=a.replace(old,"""direct:=ma900Mode.Load()
 var rc *sqliteRecipe
 var err error
 if direct {
  for i:=range c.Rep.Members {
   if c.Rep.Members[i].Role!=repStored{return nilOrErrMA900(i)}
  }
  rc,err=ma900Geometry(c.Rep.Recipe,nil,len(c.Rep.Members))
  ma900Roster.Add(1)
 }else{
  rc,err=sqliteOf(c)
 }""",1)
a=a.replace("return nilOrErrMA900(i)",'return repCorrupt("SQLite member %d is not a stored node",i)')
old="ents, err := rc.loadNode(c, k)"
assert a.count(old)==1
a=a.replace(old,"""var ents []sqliteEntry
 if direct {
  raw,e:=c.get(c.Rep.Members[k].SHA)
  if e!=nil{return e}
  ents,err=parseSQLiteNode(raw,rc.pagesIn(k))
 }else{
  ents,err=rc.loadNode(c,k)
 }""",1)
s=s[:i]+"var ma900Mode atomic.Bool\nvar ma900Roster atomic.Int64\n\n"+a+s[j:]
Path("ma900/src/zeros3.go").write_text(s)
