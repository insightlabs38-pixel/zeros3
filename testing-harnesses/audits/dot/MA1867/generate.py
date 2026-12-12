"""Test only: measure local header read coalescing without changing proofs."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func checkPackRecords(")
z=s.index("\nconst (",a)
v=s[a:z]
def sub(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
sub("const window = 256 << 10","""window,gap:=256<<10,128<<10
 if f.body==nil{
  switch ma1867Mode{
  case 1: gap=32<<10
  case 2: window,gap=64<<10,32<<10
  case 3: window,gap=64<<10,16<<10
  }
 }""")
sub("readAt := f.ReadAt","""readAt:=f.ReadAt
 if f.body==nil{
  readAt=func(p []byte,off int64)(int,error){
   n,e:=f.ReadAt(p,off)
   ma1867ReadBytes.Add(int64(n))
   ma1867ReadCalls.Add(1)
   return n,e
  }
 }""")
sub("next-hdr < window/2","next-hdr < int64(gap)")
p.write_text(s[:a]+"var ma1867Mode int\n\n"+v+s[z:])
