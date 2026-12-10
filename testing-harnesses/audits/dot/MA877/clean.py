from pathlib import Path
s=Path("ma866/source/zeros3.go").read_text()
i=s.index("func repSSParseRecipe(");j=s.index("// Port source:",i);a=s[i:j]
p="func repSSParseRecipe(b []byte, lim repSSLimits) (*repSSRecipe, error) {"
assert a.count(p)==1
a=a.replace(p,p+"""
 return repSSParseRecipeParts(b,nil,lim)
}

// A stored native object already holds the digest roster separately. When
// members is non-nil, parse only the immutable head, while charging the same
// wire byte limit and checking the same roster count.
func repSSParseRecipeParts(b []byte,members []repMember,lim repSSLimits)(*repSSRecipe,error) {
 wireLen:=len(b)+32*len(members)
""",1).replace("if int64(len(b)) > lim.MaxRecipe {","if int64(wireLen) > lim.MaxRecipe {",1)
a=a.replace("n := r.uv(uint64(len(b)) + 3)","n := r.uv(uint64(wireLen) + 3)",1)
old="\tn := rec.members()"
assert a.count(old)==1
a=a.replace(old,old+"""
 if members!=nil {
  if r.pos!=len(b) || len(members)!=n {return nil,repSSErrLimit}
  rec.Digests=make([]repSSID,n)
  for i:=range members {rec.Digests[i]=members[i].SHA}
  return rec,nil
 }""",1)
s=s[:i]+a+s[j:]
i=s.index("func repSCReadSSTRange(");j=s.index("// Structured policy",i);a=s[i:j]
old="_, parsed, err := repSCparseSSTRecipe(c)"
assert a.count(old)==1
a=a.replace(old,"parsed, err := repSCparseSSTRangeRecipe(c)",1)
s=s[:i]+a+"""
func repSCparseSSTRangeRecipe(c *repCall)(*repSSRecipe,error) {
 head,members:=c.Rep.Recipe,c.Rep.Members
 if len(members)>0 && len(members)<=1<<18 && len(head)<=16<<20 {
  stored:=true
  for i:=range members {
   if members[i].Role!=repStored {stored=false;break}
  }
  if stored {
   parsed,err:=repSSParseRecipeParts(head,members,repStructuredSSTLimits())
   if err==nil && parsed.Size==c.Rep.Size {return parsed,nil}
  }
 }
 // Preserve the serialized parser's exact compatibility and failures for
 // any input not eligible for the split representation.
 _,parsed,err:=repSCparseSSTRecipe(c)
 return parsed,err
}

"""+s[j:]
Path("ma877/source/zeros3.go").write_text(s)
