"""Group exact context windows before parallel coverage marking; test only."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("type ctxCover struct {")
z=s.index("// complete reports whether every context byte",a)
v=s[a:z]
def sub(old,new,n=1):
 global v
 assert v.count(old)==n,(n,v.count(old),old)
 v=v.replace(old,new)
sub("seen []atomic.Uint64","seen []atomic.Uint64\n exact map[[ctxCoverWindow]byte][]int32")
sub("c.pow = 1",'''if ma1836CoverMode==3{
  c.pos=nil
  c.exact=make(map[[ctxCoverWindow]byte][]int32)
 }
 c.pow = 1''')
sub("c.pos[h] = append(c.pos[h], int32(i-w+1))",'''if ma1836CoverMode==3{
    var key [ctxCoverWindow]byte
    copy(key[:],ctx[i-w+1:i+1])
    c.exact[key]=append(c.exact[key],int32(i-w+1))
   }else{
    c.pos[h]=append(c.pos[h],int32(i-w+1))
   }''')
old="for _, p := range c.pos[h] {"
assert v.count(old)==2
a,z=v.split(old,1)
a+='''if ma1836CoverMode==3{
   var key [ctxCoverWindow]byte
   copy(key[:],data[i-w+1:i+1])
   group:=c.exact[key]
   if len(group)>0{
    lead:=group[0]
    mark:=uint64(1)<<uint(lead&63)
    word:=&c.seen[lead>>6]
    if word.Load()&mark==0 && word.Or(mark)&mark==0{
     found=append(found,group...)
    }
   }
   continue
  }
  '''+old
z=z.replace(old,'''if ma1836CoverMode==3{
   var key [ctxCoverWindow]byte
   copy(key[:],data[i-w+1:i+1])
   if len(c.exact[key])!=0{return true}
   continue
  }
  '''+old)
orig=p.read_text()
b=orig.index("type ctxCover struct {")
e=orig.index("// complete reports whether every context byte",b)
p.write_text(orig[:b]+a+z+orig[e:])
