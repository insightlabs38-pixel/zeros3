from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1117/src/zeros3.go').read_text()
a=s.index('func repPQParseRecipeLayout(')
b=s.index('// Port source: zeros3-z3/parquetz3/rle.go',a)
q=s[a:b]
i=q.index('{')
q=q[:i+1]+'''
 return repPQParseRecipeParts(b,lim,projected,nil,false)
}
func repPQParseRecipeParts(b []byte,lim repPQLimits,projected bool,members []repMember,split bool)(*repPQRecipe,error){
'''+q[i+1:]
o='if ndig*32 > uint64(len(b)) {'
assert q.count(o)==1
q=q.replace(o,'if (!split && ndig*32 > uint64(len(b))) || (split && ndig != uint64(len(members))) {',1)
a0=q.index('rest := b[r.pos:]')
b0=q.index('check := func(',a0)
q=q[:a0]+'''rest := b[r.pos:]
 expected:=ndig*32
 if split{expected=0}
 if uint64(len(rest))!=expected{return nil,repPQrecipeErr("%d bytes after the head, %d members declared",len(rest),ndig)}
 out.Digests=make([]repPQID,ndig)
 for i:=range out.Digests{
  if split {
   if members[i].Role!=repStored{return nil,fmt.Errorf("%w: Parquet member %d is not a stored component",errRepCorrupt,i)}
   out.Digests[i]=repPQID(members[i].SHA)
  }else{copy(out.Digests[i][:],rest[32*i:])}
 }
 '''+q[b0:]
s=s[:a]+q+s[b:]
a=s.index('func repSCParquetRangePlan(')
b=s.index('\n}',a)+2
q=s[a:b]
i=q.index('_, r, e := repSCparseParquetLayout(c, true)')
assert i>0
q=q.replace('_, r, e := repSCparseParquetLayout(c, true)',
'''var r *repPQRecipe
  var e error
  if ma1119Split.Load(){
   r,e=repSCParquetHeadPlan(c)
  }else{
   _,r,e=repSCparseParquetLayout(c,true)
  }''',1)
s=s[:a]+q+'''
// In serving only, project against the already parsed member table rather
// than copying the recipe head and serializing that table a second time.
func repSCParquetHeadPlan(c *repCall)(*repPQRecipe,error){
 if len(c.Rep.Members)>1<<18||len(c.Rep.Recipe)>16<<20{return nil,errRepLimit}
 p,e:=repPQParseRecipeParts(c.Rep.Recipe,repStructuredParquetLimits(),true,c.Rep.Members,true)
 if e!=nil{return nil,e}
 if p.Size!=c.Rep.Size{return nil,errRepCorrupt}
 return p,nil
}
'''+s[b:]
(p/'src/zeros3.go').write_text(s)
