package main

import (
 "sync/atomic"
 "sync"
 "syscall"
)

var ma1102Mode,ma1102Hits,ma1102Misses,ma1102Uncached,ma1102Rejects atomic.Int64
type ma1102Derived struct{r *repPQRecipe; charge int64}
func ma1102Typed(c *repCall)(*repPQRecipe,error){
 bc:=c.env.Cache
 if bc==nil{
  ma1102Uncached.Add(1)
  _,p,e:=repSCparseParquetRecipe(c);return p,e
 }
 if ma1102Mode.Load()==0{_,p,e:=repSCparseParquetRecipe(c);return p,e}
 if hit,ok:=bc.getDerived(c.ID).(*ma1102Derived);ok {
  ma1102Hits.Add(1);return hit.r,nil
 }
 ma1102Misses.Add(1)
 mode:=ma1102Mode.Load()
 raw,r,e:=ma1102ParseNative(c,mode==3||mode==4)
 if e!=nil{return nil,e}
 if mode==3||mode==4{
  charge:=ma1102StaticCharge(r,raw)+4096
  if charge>bc.max/4{ma1102Rejects.Add(1);return r,nil}
  if mode==4&&!ma1102Seen(bc,c.ID){
   ma1102Deferred.Add(1)
   return r,nil
  }
  ma1102Admitted.Add(1)
  bc.putDerived(c.ID,&ma1102Derived{r:r,charge:charge},charge)
  return r,nil
 }
 charge:=ma1102StaticCharge(r,raw)+4096
 if mode==2{
  if v,e:=ma1102View(r);e==nil{
   // Use the candidate's smaller retained charge, not the temporary parent.
   charge=ma1102StaticCharge(v,raw)+4096
   if charge>bc.max/4{ma1102Rejects.Add(1);return r,nil}
   bc.putDerived(c.ID,&ma1102Derived{r:v,charge:charge},charge)
   return r,nil // the expensive miss need not inflate its newly cached copy
  }
 }
 if charge>bc.max/4{ma1102Rejects.Add(1);return r,nil}
 bc.putDerived(c.ID,&ma1102Derived{r:r,charge:charge},charge)
 return r,nil
}
func ma1102CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}

// Lab-only bounded observation ring. Full digest and cache identity are kept so
// a collision merely forgets a candidate rather than matching an unrelated root.
type ma1102Observation struct{cache *repReadCache; id [32]byte; stamp uint64}
var ma1102Ghost struct{sync.Mutex; stamp uint64; slots [128]ma1102Observation}
var ma1102Admitted,ma1102Deferred atomic.Int64
func ma1102Seen(cache *repReadCache,id [32]byte) bool{
 ma1102Ghost.Lock();defer ma1102Ghost.Unlock()
 ma1102Ghost.stamp++
 q:=&ma1102Ghost.slots[id[0]&127]
 repeated:=q.cache==cache&&q.id==id&&ma1102Ghost.stamp-q.stamp<=48
 *q=ma1102Observation{cache,id,ma1102Ghost.stamp}
 return repeated
}
func ma1102ResetObs(){
 ma1102Ghost.Lock();defer ma1102Ghost.Unlock()
 clear(ma1102Ghost.slots[:]);ma1102Ghost.stamp=0
}
