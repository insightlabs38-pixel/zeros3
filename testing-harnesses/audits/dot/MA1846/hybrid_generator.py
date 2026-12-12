"""Group only rolling-hash buckets proved to contain identical windows."""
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
sub("seen []atomic.Uint64","seen []atomic.Uint64\n mixed map[uint64]bool")
sub("var ma1836CoverMode int","""var ma1836CoverMode int
var ma1845SmallKeys bool
func ma1845Key(h uint64) uint64{
 if ma1845SmallKeys{return h&15}
 return h
}""")
sub("c.pos[h]=append(c.pos[h],int32(i-w+1))",'''key:=ma1845Key(h)
    k:=i-w+1
    group:=c.pos[key]
    if ma1836CoverMode==4 && len(group)>0 && !c.mixed[key]{
     first:=int(group[0])
     if !bytes.Equal(ctx[first:first+w],ctx[k:k+w]){
      if c.mixed==nil{c.mixed=make(map[uint64]bool)}
      c.mixed[key]=true
     }
    }
    c.pos[key]=append(group,int32(k))''')
old="for _, p := range c.pos[h] {"
assert v.count(old)==2
a2,z2=v.split(old,1)
a2+='''key:=ma1845Key(h)
  group:=c.pos[key]
  if ma1836CoverMode==4&&len(group)>1&&!c.mixed[key]{
   p:=group[0]
   mark:=uint64(1)<<uint(p&63)
   word:=&c.seen[p>>6]
   if word.Load()&mark==0 && bytes.Equal(c.ctx[p:int(p)+w],data[i-w+1:i+1]) && word.Or(mark)&mark==0{
    found=append(found,group...)
   }
   continue
  }
  for _,p:=range group{'''
z2=z2.replace(old,'''key:=ma1845Key(h)
  group:=c.pos[key]
  if ma1836CoverMode==4&&len(group)>1&&!c.mixed[key]{group=group[:1]}
  for _, p := range group {''')
p.write_text(s[:a]+a2+z2+s[z:])
