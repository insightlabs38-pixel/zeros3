"""Test exact duplicate suppression on the qualified four-chain sketch."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func authSketchFourChains(")
b=s.index("// authSrcCalls/authSrcBytes",a)
v=s[a:b]
assert v.count("authSketchAddBelowCutoff(")==9,(v.count("authSketchAddBelowCutoff("),v)
m=v.replace("func authSketchFourChains(buf []byte, sk *authSketch) uint64 {","func ma1923CachedChains(buf []byte, sk *authSketch, memo *ma1923Memo) uint64 {").replace("authSketchAddBelowCutoff(sk, ","memo.add(sk, ")
line=v.index("\n")
v=v[:line]+"""
 if ma1923Mode!=0 && len(buf)>=4096+xdWindow {
  h:=xdWindowHash(buf)
  for i:=0;i<256;i++{
   h=authSketchRoll(h,buf[i],buf[i+xdWindow])
   authSketchAddBelowCutoff(sk,xdMix(h))
  }
  if ma1923Mode==3 && len(sk.out)<sk.k {
   mid:=len(buf)/2
   sample:=xdWindowHash(buf[mid:])
   authSketchAddBelowCutoff(sk,xdMix(sample))
   for i:=mid;i<mid+192 && len(sk.out)<sk.k;i++{
    sample=authSketchRoll(sample,buf[i],buf[i+xdWindow])
    authSketchAddBelowCutoff(sk,xdMix(sample))
   }
  }
  if ma1923Mode==1 || len(sk.out)<sk.k {
   var cache ma1923Memo
   return ma1923CachedChains(buf[256:],sk,&cache)
  }
  buf=buf[256:]
 }
"""+v[line:]
prefix="""
var ma1923Mode int
type ma1923Memo struct{
 valid uint64
 hashes [64]uint64
}
func (c *ma1923Memo) alreadySaw(v uint64)bool{
 idx:=v&63
 bit:=uint64(1)<<idx
 if c.valid&bit!=0 && c.hashes[idx]==v{return true}
 c.valid|=bit
 c.hashes[idx]=v
 return false
}
func (c *ma1923Memo) add(sk *authSketch,v uint64){
 if len(sk.out)==sk.k && v>=sk.out[len(sk.out)-1]{return}
 if !c.alreadySaw(v){sk.add(v)}
}

"""
s=s[:a]+prefix+v+m+s[b:]
a=s.index("func authSketchAt(")
b=s.index("func authSketchAddBelowCutoff(",a)
v=s[a:b]
old="if m > head {"
assert v.count(old)==1
v=v.replace(old,"""if ma1923Mode==4 && m>head && m>=4096 && buf[0]==0 && buf[m/4]==0 &&
     buf[m/2]==0 && buf[(m*3)/4]==0 && buf[m-1]==0 && bytes.Count(buf[:m],[]byte{0})==m{
   // The head has already offered this all-zero window and proved
   // the exact crossing windows. Every remaining window has that
   // same hash; preserve the original last-window and ring state.
   n+=m-head
   clear(ring[:])
   off+=int64(m)
   continue
  }
  if m > head {""")
s=s[:a]+v+s[b:]
s=s.replace("if ma1923Mode!=0 && len(buf)>=4096+xdWindow", "if ma1923Mode!=0 && ma1923Mode!=4 && len(buf)>=4096+xdWindow")
p.write_text(s)
