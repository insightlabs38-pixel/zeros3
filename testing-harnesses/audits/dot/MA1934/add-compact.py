"""Test exact two-level offsets with whole-block overflow fallback."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old="type authSimilarityRun struct {"
assert s.count(old)==1
s=s.replace(old,old+"\n ma1934Directory *ma1934Dir",1)
i=s.index("func (r *authSimilarityRun) lookupNewest(")
j=s.index("func inspectAuthSimilarityRun(",i)
v=s[i:j]
old="if r.directory != nil {"
assert v.count(old)==1
v=v.replace(old,"""if r.ma1934Directory!=nil {
  start,end=r.ma1934Directory.at(bucket),r.ma1934Directory.at(bucket+1)
 } else if r.directory != nil {""")
helper="""
type ma1934Dir struct{
 base []uint32
 local []uint16
 overflow map[uint64][]uint32
}
func ma1934Compact(exact []uint32)*ma1934Dir{
 d:=&ma1934Dir{base:make([]uint32,(len(exact)+255)/256),local:make([]uint16,len(exact))}
 for block:=range d.base{
  lo,hi:=block*256,min((block+1)*256,len(exact))
  d.base[block]=exact[lo]
  if exact[hi-1]-exact[lo]>65535{
   if d.overflow==nil{d.overflow=map[uint64][]uint32{}}
   d.overflow[uint64(block)]=slices.Clone(exact[lo:hi])
  }else{
   for i:=lo;i<hi;i++{d.local[i]=uint16(exact[i]-exact[lo])}
  }
 }
 return d
}
func(d *ma1934Dir) at(i uint64)uint32 {
 block:=i>>8
 if d.overflow!=nil{
  if wide,ok:=d.overflow[block];ok{return wide[i&255]}
 }
 return d.base[block]+uint32(d.local[i])
}
func(d *ma1934Dir) payloadBytes()int{
 n:=4*len(d.base)+2*len(d.local)
 for _,v:=range d.overflow{n+=4*len(v)}
 return n
}
"""
p.write_text(s[:i]+helper+v+s[j:])
