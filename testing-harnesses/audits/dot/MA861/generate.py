from pathlib import Path
s=Path("ma859/source/zeros3.go").read_text()
i=s.index("func repPQParseRecipe(");j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("func repPQParseRecipe(b []byte, lim repPQLimits) (*repPQRecipe, error) {","""func repPQParseRecipe(b []byte, lim repPQLimits) (*repPQRecipe,error) {
 return ma861ParseMembers(b,lim,nil,false)
}
func ma861ParseMembers(b []byte,lim repPQLimits,members []repMember,separate bool)(*repPQRecipe,error){""",1)
a=a.replace("if ndig*32 > uint64(len(b)) {","""if separate {
  if ndig!=uint64(len(members)) {return nil,repPQrecipeErr("native member count %d, declared %d",len(members),ndig)}
 } else if ndig*32 > uint64(len(b)) {""",1)
a=a.replace("if uint64(len(rest)) != 32*ndig {","if separate&&len(rest)!=0 || !separate&&uint64(len(rest)) != 32*ndig {",1)
a=a.replace("copy(out.Digests[i][:], rest[32*i:])", """if separate { out.Digests[i]=repPQID(members[i].SHA) } else { copy(out.Digests[i][:],rest[32*i:]) }""",1)
assert a.count("ma861ParseMembers")==2 and a.count("32*ndig")==1
s=s[:i]+a+s[j:]
i=s.index("func repSCParquetRangeTo(");j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("_, parsed, err := repSCparseParquetRecipe(c)", """ma861Calls.Add(1)
 var parsed *repPQRecipe
 var err error
 if ma861Mode.Load()!=0 {
  if len(c.Rep.Members)>1<<18||len(c.Rep.Recipe)>16<<20{return repPQRangeStats{},errRepLimit}
  for i,m:=range c.Rep.Members{if m.Role!=repStored{return repPQRangeStats{},fmt.Errorf("%w: Parquet member %d is not a stored component",errRepCorrupt,i)}}
  parsed,err=ma861ParseMembers(c.Rep.Recipe,repStructuredParquetLimits(),c.Rep.Members,true)
  if err==nil&&parsed.Size!=c.Rep.Size {err=errRepCorrupt}
 } else {
  _, parsed,err=repSCparseParquetRecipe(c)
 }""",1)
assert "ma861Calls.Add(1)" in a
Path("ma861/src/zeros3.go").write_text(s[:i]+"var ma861Mode atomic.Int32\nvar ma861Calls atomic.Int64\n\n"+a+s[j:])
