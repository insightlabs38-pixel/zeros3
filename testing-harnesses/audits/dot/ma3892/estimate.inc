func (s *Store) ma3892Estimate(f *reconFamily,order [][32]byte)(now,planned float64){
 if len(f.probes)==0{return 0,0}
 st:=s.packSnap()
 type span struct{ pack,first,last int64 }
 type win struct{ pack,w int64 }
 cur:=make(map[[32]byte]span,len(f.pieces))
 plan:=make(map[[32]byte]span,len(order))
 limits:=func(pack,off,size int64)span{
   return span{pack,(off-packRecordHeaderSize)>>reconWindow,(off+size-1)>>reconWindow}
 }
 for sha:=range f.pieces{
   if loc,ok:=st.lookup(sha);ok{
      cur[sha]=limits(int64(loc.pack),int64(loc.off),int64(loc.stored))
   }
 }
 var vpack,voff,vlog int64=0,0,defaultPackTargetBytes
 for _,sha:=range order{
   loc,ok:=st.lookup(sha);if !ok{continue}
   if vlog>=defaultPackTargetBytes {vpack,voff,vlog=vpack-1,packHeaderSize,0}
   plan[sha]=limits(vpack,voff+packRecordHeaderSize,int64(loc.stored))
   voff+=packRecordHeaderSize+int64(loc.stored)
   vlog+=int64(loc.logical)+packRecordHeaderSize
 }
 var memo map[win]bool
 count:=func(where map[[32]byte]span,got [][32]byte)int{
   ws:=memo
   if ws==nil{ws=map[win]bool{}}else{clear(ws)}
   for _,sha:=range got{
     x,ok:=where[sha];if !ok{continue}
     for w:=x.first;w<=x.last;w++{ws[win{x.pack,w}]=true}
   }
   if ma3892Mode&2!=0&&len(ws)<=2048 {memo=ws}else{memo=nil}
   return len(ws)
 }
 var a,b int
 for _,got:=range f.probes{a+=count(cur,got);b+=count(plan,got)}
 return float64(a)/float64(len(f.probes)),float64(b)/float64(len(f.probes))
}
