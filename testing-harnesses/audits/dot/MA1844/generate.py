"""Test-only size scan buffers from structurally validated pack entries."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func verifyPackFileSeed(")
z=s.index("// verifyPackExact gates",a)
v=s[a:z]
old="payload := make([]byte, maxPackedChunkBytes)\n\tvar decoded []byte"
assert v.count(old)==1
v=v.replace(old,'''storedCap, decodedCap := maxPackedChunkBytes, maxPackedChunkBytes
 if ma1844Sized{
  storedCap,decodedCap=0,0
  for _,e:=range entries{
   storedCap=max(storedCap,int(e.stored))
   if e.codec!=packCodecRaw&&!isPackDict(e.codec){
    decodedCap=max(decodedCap,int(e.logical))
   }
  }
 }
 payload:=make([]byte,storedCap)
 var decoded []byte''')
# Native/preset dictionaries return their own decoded slice, or the raw
# stored view. They do not require initializing the ordinary decode scratch.
old="if e.codec != packCodecRaw && decoded == nil {\n\t\t\tdecoded = make([]byte, maxPackedChunkBytes)\n\t\t}"
assert v.count(old)==1
v=v.replace(old,'''if e.codec!=packCodecRaw && (!ma1844Sized || !isPackDict(e.codec)) && decoded==nil{
   decoded=make([]byte,decodedCap)
  }''')
p.write_text(s[:a]+"var ma1844Sized bool\n\n"+v+s[z:])
