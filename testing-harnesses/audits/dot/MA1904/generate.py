"""Separate MA47 contiguous windows from threshold sieving and four chains."""
from pathlib import Path
import sys
dst,patched=map(Path,sys.argv[1:3])
needle="func authSketchAt("
end="// authSrcCalls/authSrcBytes"
s=dst.read_text()
t=patched.read_text()
a=t.index(needle)
b=t.index(end,a)
v=t[a:b].replace(needle,"func ma1904Contiguous(")
old="""for i, c := range buf[head:m] {
				h = (h-(uint64(buf[i])+1)*xdPow)*xdP + uint64(c) + 1
				sk.add(xdMix(h))
			}"""
assert v.count(old)==1
v=v.replace(old,"""if ma1904Mode==3 && m-head>=4096 {
    h=ma1904Four(buf[:m],&sk)
   }else{
    for i,c:=range buf[head:m] {
     h=(h-(uint64(buf[i])+1)*xdPow)*xdP+uint64(c)+1
     if ma1904Mode==1 {sk.add(xdMix(h))} else {ma1904Sieve(&sk,xdMix(h))}
    }
   }""")
a=s.index(needle)
i=s.index("\n",a)
s=s[:i]+"""
 if ma1904Mode!=0 {return ma1904Contiguous(r,size,k)}
"""+s[i:]
helper="""
var ma1904Mode int

func ma1904Sieve(sk *authSketch,v uint64) {
 if len(sk.out)<sk.k || v<sk.out[len(sk.out)-1] {sk.add(v)}
}

func ma1904Advance(h uint64,out,in byte)uint64 {
 return (h-(uint64(out)+1)*xdPow)*xdP+uint64(in)+1
}

// Four independent contiguous chains expose more instruction-level
// parallelism while preserving the exact disjoint window set. The last
// chain's final hash is exactly the original phase's outgoing state.
func ma1904Four(buf []byte,sk *authSketch) uint64 {
 limit:=len(buf)-xdWindow
 width:=limit/4
 a,b,c,d:=1,1+width,1+2*width,1+3*width
 h0,h1,h2,h3:=xdWindowHash(buf[a:]),xdWindowHash(buf[b:]),xdWindowHash(buf[c:]),xdWindowHash(buf[d:])
 for step:=1;step<width;step++ {
  ma1904Sieve(sk,xdMix(h0));ma1904Sieve(sk,xdMix(h1))
  ma1904Sieve(sk,xdMix(h2));ma1904Sieve(sk,xdMix(h3))
  h0=ma1904Advance(h0,buf[a],buf[a+xdWindow])
  h1=ma1904Advance(h1,buf[b],buf[b+xdWindow])
  h2=ma1904Advance(h2,buf[c],buf[c+xdWindow])
  h3=ma1904Advance(h3,buf[d],buf[d+xdWindow])
  a++;b++;c++;d++
 }
 ma1904Sieve(sk,xdMix(h0));ma1904Sieve(sk,xdMix(h1))
 ma1904Sieve(sk,xdMix(h2));ma1904Sieve(sk,xdMix(h3))
 for d<limit {
  h3=ma1904Advance(h3,buf[d],buf[d+xdWindow])
  ma1904Sieve(sk,xdMix(h3))
  d++
 }
 return h3
}

"""
i=s.index(end)
dst.write_text(s[:i]+v+helper+s[i:])
