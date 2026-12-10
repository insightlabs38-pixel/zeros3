package main

import (
 "sync/atomic"
 "sync"
 "syscall"
)

var ma1100Mode,ma1100Hits,ma1100Misses,ma1100Uncached,ma1100Rejects atomic.Int64
type ma1100Derived struct{r *repPQRecipe; charge int64}
func ma1100CoreTyped(c *repCall)(*repPQRecipe,error){
 bc:=c.env.Cache
 if bc==nil{
  ma1100Uncached.Add(1)
  _,p,e:=repSCparseParquetRecipe(c);return p,e
 }
 if ma1100Mode.Load()==0{_,p,e:=repSCparseParquetRecipe(c);return p,e}
 if hit,ok:=bc.getDerived(c.ID).(*ma1100Derived);ok {
  ma1100Hits.Add(1);return hit.r,nil
 }
 ma1100Misses.Add(1)
 mode:=ma1100Mode.Load()
 raw,r,e:=ma1100ParseNative(c,mode==3||mode==4)
 if e!=nil{return nil,e}
 if mode==3||mode==4{
  charge:=ma1100StaticCharge(r,raw)+4096
  if charge>bc.max/4{ma1100Rejects.Add(1);return r,nil}
  bc.putDerived(c.ID,&ma1100Derived{r:r,charge:charge},charge)
  return r,nil
 }
 charge:=ma1100StaticCharge(r,raw)+4096
 if mode==2{
  if v,e:=ma1100View(r);e==nil{
   // Use the candidate's smaller retained charge, not the temporary parent.
   charge=ma1100StaticCharge(v,raw)+4096
   if charge>bc.max/4{ma1100Rejects.Add(1);return r,nil}
   bc.putDerived(c.ID,&ma1100Derived{r:v,charge:charge},charge)
   return r,nil // the expensive miss need not inflate its newly cached copy
  }
 }
 if charge>bc.max/4{ma1100Rejects.Add(1);return r,nil}
 bc.putDerived(c.ID,&ma1100Derived{r:r,charge:charge},charge)
 return r,nil
}
func ma1100CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}

type ma1100Key struct{cache *repReadCache; id [32]byte}
type ma1100Fill struct{done chan struct{}; p *repPQRecipe; e error}
var ma1100Gate struct{
 sync.Mutex
 in map[ma1100Key]*ma1100Fill
}
var ma1100Waited,ma1100Leaders,ma1100Bypasses atomic.Int64

func ma1100Typed(c *repCall)(*repPQRecipe,error) {
 bc:=c.env.Cache
 if ma1100Mode.Load()!=4||bc==nil{return ma1100CoreTyped(c)}
 if v,ok:=bc.getDerived(c.ID).(*ma1100Derived);ok{
   ma1100Hits.Add(1);return v.r,nil
 }
 key:=ma1100Key{bc,c.ID}
 ma1100Gate.Lock()
 if f:=ma1100Gate.in[key];f!=nil {
  ma1100Gate.Unlock()
  ma1100Waited.Add(1)
  if ctx:=c.env.replayCtx;ctx!=nil{
   select{case <-ctx.Done():return nil,ctx.Err();case <-f.done:}
  }else{<-f.done}
  return f.p,f.e
 }
 if len(ma1100Gate.in)>=8{
  ma1100Gate.Unlock()
  ma1100Bypasses.Add(1)
  return ma1100CoreTyped(c)
 }
 if ma1100Gate.in==nil{ma1100Gate.in=make(map[ma1100Key]*ma1100Fill)}
 f:=&ma1100Fill{done:make(chan struct{})}
 ma1100Gate.in[key]=f
 ma1100Gate.Unlock()
 ma1100Leaders.Add(1)
 f.p,f.e=ma1100CoreTyped(c)
 ma1100Gate.Lock()
 delete(ma1100Gate.in,key);close(f.done)
 ma1100Gate.Unlock()
 return f.p,f.e
}
