from pathlib import Path
s=Path("ma879/source/zeros3.go").read_text()
old='"unicode/utf8"'
assert s.count(old)==1
s=s.replace(old,old+'\n"unsafe"',1)
sig="type repReadCache struct {"
assert s.count(sig)==1
s=s.replace(sig,sig+"\n ma888Last [32]byte\n ma888Streak uint8",1)
i=s.index("func repSCparseSSTRangeRecipe(");j=s.index("// Structured policy bounds",i);a=s[i:j]
sig="func repSCparseSSTRangeRecipe(c *repCall) (*repSSRecipe, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 if !ma888Enabled.Load() || c.env.Cache==nil {
  p,_,err:=ma888Split(c)
  return p,err
 }
 cache:=c.env.Cache
 entry,swap:=ma888Lookup(cache,c.ID)
 if q,ok:=entry.(*repSSRecipe);ok {ma888Hits.Add(1);return q,nil}
 ma888Misses.Add(1)
 q,backing,err:=ma888Split(c)
 if err!=nil{return nil,err}
 word:=func(n int,size uintptr)int64{return int64(n)*int64(size)}
 cost:=backing+int64(unsafe.Sizeof(*q))+256+
  word(cap(q.Blocks),unsafe.Sizeof(repSSBlockRec{}))+word(cap(q.Groups),4)+word(cap(q.Trailers),8)+word(cap(q.Digests),32)
 for i:=range q.Blocks {
  if e:=q.Blocks[i].Explicit;e!=nil {
   cost+=int64(unsafe.Sizeof(*e))+word(cap(e.Restarts),4)+word(cap(e.Shared),4)
  }
 }
 if cost<=2<<20 {ma888SparePut(cache,c.ID,q,cost,swap)}
 return q,nil
}
var ma888Enabled atomic.Bool
var ma888Hits atomic.Int64
var ma888Misses atomic.Int64

// Charge the actual backing allocation, even when also retained by parsed
// object metadata. It is intentionally conservative after ordinary eviction.
func ma888Split(c *repCall)(*repSSRecipe,int64,error) {
""",1)
assert a.count("return parsed, nil")==1
a=a.replace("return parsed, nil","return parsed,int64(cap(head)),nil",1)
assert a.count("_, parsed, err := repSCparseSSTRecipe(c)")==1
a=a.replace("_, parsed, err := repSCparseSSTRecipe(c)","raw, parsed, err := repSCparseSSTRecipe(c)",1).replace("return parsed, err","return parsed,int64(cap(raw)),err",1)
p=Path("ma883/src/zeros3.go").read_text()
i2=p.index("var ma883Swaps atomic.Int64");j2=p.index("// Structured policy bounds",i2)
s=s[:i]+a+p[i2:j2].replace("ma883","ma888")+s[j:]
Path("ma888/src/zeros3.go").write_text(s)
