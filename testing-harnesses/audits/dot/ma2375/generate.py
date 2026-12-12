from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (p *remotePlan) flush() {'
b='''var ma2375Mode atomic.Uint32
var ma2375Merged atomic.Uint64

func (p *remotePlan) flush() {
 if ma2375Mode.Load()==1 && len(p.ranges)>1{
  type object struct{root,key,sum string;size int64}
  type spans struct{ bodies []*remoteBody; ranges [][2]int64; lo,hi int64 }
  groups:=map[object]*spans{}
  for body,rs:=range p.ranges{
   key:=object{body.root,body.side.Key,body.side.ObjectSHA256,body.side.ObjectSize}
   g:=groups[key]
   if g==nil{g=&spans{lo:key.size};groups[key]=g}
   g.bodies=append(g.bodies,body)
   for _,r:=range rs{
    g.lo=min(g.lo,r[0]);g.hi=max(g.hi,r[1])
    g.ranges=append(g.ranges,r)
   }
  }
  for key,g:=range groups{
   if len(g.bodies)<2||g.lo<0||g.hi<=g.lo||g.hi>key.size{continue}
   pages:=(g.hi-1)/remotePageBytes-g.lo/remotePageBytes+1
   // Don't replace independent small calls with an oversized request that
   // the existing half-cache prefetch guard would reject unconditionally.
   if pages>remoteCacheBytes/(4*remotePageBytes){continue}
   if st,err:=remoteStoreFor(key.root);err==nil{
    st.noteObject(g.bodies[0].side)
    st.prefetch(key.key,key.size,g.ranges)
    ma2375Merged.Add(1)
    for _,b:=range g.bodies{delete(p.ranges,b)}
   }
  }
 }'''
assert s.count(a)==1
p.write_text(s.replace(a,b))
