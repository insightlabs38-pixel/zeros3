"""Test-only borrows bounded decode scratch for verified DEFLATE transport."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
old="carry *coldCarry\n}"
assert s.count(old)==1
s=s.replace(old,"carry *coldCarry\n shadowDecode []byte\n}")
a=s.index("func (cc *coldCarry) transportPlain(")
b=s.index("\nfunc ",a+1)
v=s[a:b]
old="if _, err := cc.decodeCarried(r, payload, packDictValue{}); err != nil {\n\t\treturn nil, 0, 0, false\n\t}"
assert v.count(old)==1
v=v.replace(old,'''if ma1835Reuse && r.e.codec==packCodecDeflate && n>=16<<10 && n<=256<<10 {
  if cap(comp.shadowDecode)<n {
   // Size classes reduce reallocation on small changes of the logical length.
   capacity:=min(256<<10,(n+(32<<10)-1)&^((32<<10)-1))
   comp.shadowDecode=make([]byte,capacity)
   ma1835Scratch.Add(int64(capacity))
  }
  if _,err:=decodePackPayloadD(r.e.codec,payload,r.e.logical,r.e.sha,comp.shadowDecode,nil,true);err!=nil{
   return nil,0,0,false
  }
  ma1835Decoded.Add(int64(n))
 }else if _,err:=cc.decodeCarried(r,payload,packDictValue{});err!=nil{
  return nil,0,0,false
 }''')
s=s[:a]+"var ma1835Reuse bool\n\n"+v+s[b:]
p.write_text(s)
