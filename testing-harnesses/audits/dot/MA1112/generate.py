from pathlib import Path
import re
from subprocess import run
p=Path(__file__).resolve().parent
r=p.parent
f=p/'src'/'zeros3.go'
f.write_bytes((r/'df6566/pristine/zeros3.go').read_bytes())
h=re.split(r'(?m)(?=^@@ )',(r/'ma866/df63-sst-range-parse-once.patch').read_text())
assert len(h)==5 and 'rgProducerSource' in h[1]
run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=h[0]+''.join(h[2:]),text=True,check=True)
s=f.read_text()
a=s.index('func repSCReadSSTRange(')
b=s.index('// Structured policy bounds',a)
q=s[a:b]
o='_, parsed, err := repSCparseSSTRecipe(c)'
assert q.count(o)==1
q=q.replace(o,'parsed,err:=repSCSSTReadPlan(c)',1)
q+='''
var repSSTChargeSizes=struct{recipe,block,explicit int64}{
 int64(reflect.TypeOf(repSSRecipe{}).Size()),
 int64(reflect.TypeOf(repSSBlockRec{}).Size()),
 int64(reflect.TypeOf(repSSExplicit{}).Size()),
}
func repSSTRetainedCharge(r *repSSRecipe,raw []byte)int64 {
 sizes:=repSSTChargeSizes
 // Codec recipe fragments alias raw. Account for its allocation once.
 n:=sizes.recipe+int64(cap(raw))+int64(cap(r.Blocks))*sizes.block
 n+=4*int64(cap(r.Groups))+8*int64(cap(r.Trailers))+32*int64(cap(r.Digests))
 for i:=range r.Blocks {
  if e:=r.Blocks[i].Explicit;e!=nil{
   n+=sizes.explicit+4*int64(cap(e.Restarts)+cap(e.Shared))
  }
 }
 return n+4096
}
func repSCSSTReadPlan(c *repCall)(*repSSRecipe,error){
 if cache:=c.env.Cache;cache!=nil && !c.env.noVerify{
  if r,ok:=cache.getDerived(c.ID).(*repSSRecipe);ok{return r,nil}
  raw,r,e:=repSCparseSSTRecipe(c)
  if e!=nil{return nil,e}
  cache.putDerived(c.ID,r,repSSTRetainedCharge(r,raw))
  return r,nil
 }
 _,r,e:=repSCparseSSTRecipe(c)
 return r,e
}

'''
f.write_text(s[:a]+q+s[b:])
