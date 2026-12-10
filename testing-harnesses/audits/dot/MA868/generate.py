from pathlib import Path
s=Path("ma866/source/zeros3.go").read_text()
i=s.index("func repSSParseRecipe("); j=s.index("// Port source:",i)
a=s[i:j]
p="func repSSParseRecipe(b []byte, lim repSSLimits) (*repSSRecipe, error) {"
assert a.count(p)==1
a=a.replace(p,p+"""
 return ma868ParseSST(b,nil,false,lim)
}
var ma868Mode atomic.Int32
var ma868Calls atomic.Int64
var ma868Heads atomic.Int64
func ma868ParseSST(b []byte,m []repMember,split bool,lim repSSLimits)(*repSSRecipe,error) {
 wireLen:=len(b)
 if split {wireLen+=32*len(m)}
""",1).replace("if int64(len(b)) > lim.MaxRecipe {","if int64(wireLen) > lim.MaxRecipe {",1).replace("n := r.uv(uint64(len(b)) + 3)","n := r.uv(uint64(wireLen) + 3)",1)
a=a.replace("n := rec.members()","""n := rec.members()
 if split {
  if r.pos!=len(b) || len(m)!=n {return nil,repSSErrLimit}
  rec.Digests=make([]repSSID,n)
  for i:=range m {rec.Digests[i]=m[i].SHA}
  return rec,nil
 }""",1)
assert "32*len(m)" in a
s=s[:i]+a+s[j:]
i=s.index("func repSSreadTrailers(");j=s.index("// Port source:",i);a=s[i:j]
sig="func repSSreadTrailers(r *repSSrd, n int) []uint64 {"
assert a.count(sig)==1
b=a.replace(sig,"func ma868ReadTrailers(r *repSSrd,n int)[]uint64 {")
b=b.replace("kinds := make([]byte, 0, n)","out := make([]uint64, n)\n used := 0").replace("kinds = append(kinds, k[0])","out[used]=uint64(k[0])\n used++")
b=b.replace("out := make([]uint64, 0, n)","used=0").replace("out = append(out, uint64(prev)<<8|uint64(kinds[i]))","out[i] |= uint64(prev)<<8\n used++").replace("return out","return out[:used]")
a=a.replace(sig,sig+"\n if ma868Mode.Load()&2!=0 {return ma868ReadTrailers(r,n)}",1)
s=s[:i]+a+b+s[j:]
i=s.index("func repSCReadSSTRange(");j=s.index("// Structured policy",i);a=s[i:j]
old="_, parsed, err := repSCparseSSTRecipe(c)"
assert a.count(old)==1
a=a.replace(old,"""ma868Calls.Add(1)
 parsed, err := ma868PrepareRange(c)""")
s=s[:i]+a+"""
func ma868PrepareRange(c *repCall)(*repSSRecipe,error) {
 m,h:=c.Rep.Members,c.Rep.Recipe
 if ma868Mode.Load()&1!=0 && len(m)<=1<<18 && len(h)<=16<<20 {
  stored:=true
  for i:=range m {if m[i].Role!=repStored {stored=false;break}}
  if stored {
   q,e:=ma868ParseSST(h,m,true,repStructuredSSTLimits())
   if e==nil && q.Size==c.Rep.Size {ma868Heads.Add(1);return q,nil}
  }
 }
 _,q,e:=repSCparseSSTRecipe(c)
 return q,e
}

"""+s[j:]
Path("ma868/src/zeros3.go").write_text(s)
