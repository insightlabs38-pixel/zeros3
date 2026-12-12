"""Test exact duplicate suppression on the qualified four-chain sketch."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func authSketchFourChains(")
b=s.index("// authSrcCalls/authSrcBytes",a)
v=s[a:b]
assert v.count("authSketchAddBelowCutoff(")==9,(v.count("authSketchAddBelowCutoff("),v)
m=v.replace("func authSketchFourChains(buf []byte, sk *authSketch) uint64 {","func ma1918CachedChains(buf []byte, sk *authSketch, memo *ma1918Memo) uint64 {").replace("authSketchAddBelowCutoff(sk, ","memo.add(sk, ")
line=v.index("\n")
v=v[:line]+"""
 if ma1918Mode!=0 && len(buf)>=4096+xdWindow {
  h:=xdWindowHash(buf)
  for i:=0;i<256;i++{
   h=authSketchRoll(h,buf[i],buf[i+xdWindow])
   authSketchAddBelowCutoff(sk,xdMix(h))
  }
  if ma1918Mode==3 && len(sk.out)<sk.k {
   mid:=len(buf)/2
   sample:=xdWindowHash(buf[mid:])
   authSketchAddBelowCutoff(sk,xdMix(sample))
   for i:=mid;i<mid+192 && len(sk.out)<sk.k;i++{
    sample=authSketchRoll(sample,buf[i],buf[i+xdWindow])
    authSketchAddBelowCutoff(sk,xdMix(sample))
   }
  }
  if ma1918Mode==1 || len(sk.out)<sk.k {
   var cache ma1918Memo
   return ma1918CachedChains(buf[256:],sk,&cache)
  }
  buf=buf[256:]
 }
"""+v[line:]
prefix="""
var ma1918Mode int
type ma1918Memo struct{
 valid uint64
 hashes [64]uint64
}
func (c *ma1918Memo) alreadySaw(v uint64)bool{
 idx:=v&63
 bit:=uint64(1)<<idx
 if c.valid&bit!=0 && c.hashes[idx]==v{return true}
 c.valid|=bit
 c.hashes[idx]=v
 return false
}
func (c *ma1918Memo) add(sk *authSketch,v uint64){
 if len(sk.out)==sk.k && v>=sk.out[len(sk.out)-1]{return}
 if !c.alreadySaw(v){sk.add(v)}
}

"""
p.write_text(s[:a]+prefix+v+m+s[b:])
