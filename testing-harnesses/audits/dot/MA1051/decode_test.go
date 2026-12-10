package main

import("crypto/sha256";"slices";"sync/atomic")

type ma1051Copy struct { off int64; start,n int32; res []byte }
var ma1051Mode,ma1051Frames,ma1051Logical,ma1051PackCalls,ma1051PackBytes,ma1051Sorts atomic.Int64
func ma1051Decode(w *dwDcoreWRecord,i int,base *dwDcore_pageView,out []byte,mode int64)error {
 ts:=w.tstart[i]
 queue:=base.ma1051Queue[:0]
 const capCopies=4096
 var pmin,pmax,prev int64
 backwards:=0
 // Borrowed program residuals live until this batch has finished. Clear
 // them before the per-reader scratch is reused.
 defer func(){clear(queue);base.ma1051Queue=queue[:0]}()
 flush:=func()error {
  gate:=len(queue)>=64&&backwards>=16&&pmax-pmin>=int64(2*base.cap)
  if len(queue)>1&&(mode==1||gate){
   slices.SortFunc(queue,func(a,b ma1051Copy)int{if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})
   ma1051Sorts.Add(1)
  }
  for _,c:=range queue {
   dst:=out[c.start:c.start+c.n]
   if e:=base.copyTo(c.off,dst);e!=nil{return e}
   for j,r:=range c.res {dst[j]+=r}
  }
  clear(queue);queue=queue[:0];backwards=0
  return nil
 }
 if e:=w.frameOps(i,func(o xdOp)error{
  lo:=o.tpos-ts
  if o.base<0 {copy(out[lo:lo+o.n],o.lit);return nil}
  p:=o.off/base.psz
  q:=(o.off+o.n-1)/base.psz
  if len(queue)==0 {pmin,pmax=p,q}else{
   if p<prev{backwards++}
   pmin,pmax=min(pmin,p),max(pmax,q)
  }
  prev=p
  queue=append(queue,ma1051Copy{o.off,int32(lo),int32(o.n),o.res})
  if len(queue)==capCopies{return flush()};return nil
 });e!=nil{return e}
 if e:=flush();e!=nil{return e}
 if sha256.Sum256(out)!=w.frames[i].sum{return dwDcoreErrWindowAuth}
 return nil
}
