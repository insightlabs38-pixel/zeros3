from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (p *remotePlan) flush()');z=s.index('// ---- offload, recall',a);q=s[a:z]
sig='func (p *remotePlan) flush() {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
 if ma2207Merge.Load() && len(p.ranges)>1 {
  type object struct{root,key,sha string; size int64}
  type group struct{body *remoteBody; ranges [][2]int64}
  seen:=make(map[object]group,len(p.ranges))
  for b,ranges:=range p.ranges{
   k:=object{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
   g,ok:=seen[k]
   if !ok {g=group{b,ranges}} else {g.ranges=append(g.ranges,ranges...);ma2207Joins.Add(1)}
   seen[k]=g
   delete(p.ranges,b)
  }
  for _,g:=range seen {
   b:=g.body
   if st,err:=remoteStoreFor(b.root);err==nil {
    st.noteObject(b.side)
    st.prefetch(b.side.Key,b.side.ObjectSize,g.ranges)
   }
  }
  return
 }''')
p.write_text(s[:a]+'''var ma2207Merge atomic.Bool
var ma2207Joins atomic.Int64

'''+q+s[z:])
