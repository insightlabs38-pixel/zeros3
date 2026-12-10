from pathlib import Path
s=Path("ma866/source/zeros3.go").read_text()
p='"unicode/utf8"'
assert s.count(p)==1
s=s.replace(p,p+'\n"unsafe"',1)
i=s.index("func repSCReadSSTRange(");j=s.index("// Structured policy",i);a=s[i:j]
old="_, parsed, err := repSCparseSSTRecipe(c)"
assert a.count(old)==1
a=a.replace(old,"parsed, err := ma871Plan(c)",1)
s=s[:i]+a+"""
var ma871Enabled atomic.Bool
var ma871Hits atomic.Int64
var ma871Misses atomic.Int64

func ma871Plan(c *repCall)(*repSSRecipe,error) {
 cache:=c.env.Cache
 use:=ma871Enabled.Load() && cache!=nil
 if use {
  if q,ok:=cache.getDerived(c.ID).(*repSSRecipe);ok {
   ma871Hits.Add(1)
   return q,nil
  }
  ma871Misses.Add(1)
 }
 raw,q,err:=repSCparseSSTRecipe(c)
 if err!=nil || !use {return q,err}
 // Retained aliases may point into raw. Charge the whole array even when no block aliases it.
 word:=func(n int,size uintptr)int64{return int64(n)*int64(size)}
 cost:=int64(cap(raw))+int64(unsafe.Sizeof(*q))+256+
  word(cap(q.Blocks),unsafe.Sizeof(repSSBlockRec{}))+
  word(cap(q.Groups),4)+word(cap(q.Trailers),8)+word(cap(q.Digests),32)
 for i:=range q.Blocks {
  if e:=q.Blocks[i].Explicit;e!=nil {
   cost+=int64(unsafe.Sizeof(*e))+word(cap(e.Restarts),4)+word(cap(e.Shared),4)
  }
 }
 if cost<=2<<20 {cache.putDerived(c.ID,q,cost)}
 return q,nil
}

"""+s[j:]
Path("ma871/src/zeros3.go").write_text(s)
