"""Compare cursor and bitmap membership for an exact similarity catalog reuse."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func reuseAuthSimilarityCatalog(")
j=s.index("var errAuthSimilarityStale",i)
v=s[i:j]
a="var row [44]byte"
assert v.count(a)==1
v=v.replace(a,"""var membership []uint64
 if ma1910Mode==2 && len(prior.retired)>=int(prior.Objects)/32 && len(prior.retired)>=32 && prior.Objects<=1<<24{
  membership=make([]uint64,(int(prior.Objects)+63)/64)
  for _,id:=range prior.retired{
   if id>0&&id<=prior.Objects{c:=id-1; membership[c>>6]|=uint64(1)<<(c&63)}
  }
 }
 cursor:=0
 var row [44]byte""")
a="_, wasRetired := slices.BinarySearch(prior.retired, i+1)"
assert v.count(a)==1
v=v.replace(a,"""var wasRetired bool
  switch {
  case membership!=nil:
   wasRetired=membership[i>>6]&(uint64(1)<<(i&63))!=0
  case ma1910Mode==1:
   for cursor<len(prior.retired)&&prior.retired[cursor]<i+1{cursor++}
   wasRetired=cursor<len(prior.retired)&&prior.retired[cursor]==i+1
  default:
   _,wasRetired=slices.BinarySearch(prior.retired,i+1)
  }""")
p.write_text(s[:i]+"var ma1910Mode int\n\n"+v+s[j:])
