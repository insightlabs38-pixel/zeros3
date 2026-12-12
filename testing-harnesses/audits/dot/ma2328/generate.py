from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
a=s.index('type remoteReadIndex struct {')
z=s.index('// remoteReadIndexes caches parsed read indexes',a)
q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('type remoteReadIndex struct {','''var ma2328Layout atomic.Uint32

type remoteReadIndex struct {
 raw []byte
 starts []int
 offsets []uint64''')
repl('func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {','''func (ri *remoteReadIndex) find(off uint64) (remoteReadEntry, bool) {
 if ri.raw!=nil {
  n:=len(ri.starts)-1
  var i int
  var found bool
  if ri.offsets!=nil {
   i,found=slices.BinarySearch(ri.offsets,off)
  }else{
   lo,hi:=0,n
   for lo<hi{
    mid:=int(uint(lo+hi)>>1)
    at:=remoteReadIndexHeader+mid*remoteReadIndexEntry
    if binary.LittleEndian.Uint64(ri.raw[at:])<off{lo=mid+1}else{hi=mid}
   }
   i=lo
   found=i<n && binary.LittleEndian.Uint64(ri.raw[remoteReadIndexHeader+i*remoteReadIndexEntry:])==off
  }
  if !found{return remoteReadEntry{},false}
  start,end:=ri.starts[i],ri.starts[i+1]
  return remoteReadEntry{off:off,kind:ri.raw[remoteReadIndexHeader+i*remoteReadIndexEntry+8],data:ri.raw[start:end:end]},true
 }''')
repl('ri.entries = make([]remoteReadEntry, count)\n\tfor i := range ri.entries {','''mode:=ma2328Layout.Load()
 if mode==1||mode==3 {
  ri.raw=b
  ri.starts=make([]int,int(count)+1)
  if mode==3{ri.offsets=make([]uint64,int(count))}
 }else{
  ri.entries=make([]remoteReadEntry,int(count))
 }
 var last uint64
 for i:=range int(count){''')
repl('i > 0 && off <= ri.entries[i-1].off','i > 0 && off <= last')
repl('ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}','''if ri.raw==nil{
   ri.entries[i] = remoteReadEntry{off: off, kind: kind, data: b[at : at+n : at+n]}
  }else{
   ri.starts[i]=at
   if ri.offsets!=nil{ri.offsets[i]=off}
  }
  last=off''')
repl('\treturn ri, nil\n}', ''' if ri.raw!=nil{ri.starts[len(ri.starts)-1]=at}
 return ri, nil
}''')
p.write_text(s[:a]+q+s[z:])
