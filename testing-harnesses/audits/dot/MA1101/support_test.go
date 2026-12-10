package main

import (
 "sync/atomic"
 "syscall"
)

var ma1099Mode,ma1099Hits,ma1099Misses,ma1099Uncached,ma1099Rejects atomic.Int64
type ma1099Derived struct{r *repPQRecipe; charge int64}
func ma1099Typed(c *repCall)(*repPQRecipe,error){
 bc:=c.env.Cache
 if bc==nil{
  ma1099Uncached.Add(1)
  _,p,e:=repSCparseParquetRecipe(c);return p,e
 }
 if ma1099Mode.Load()==0{_,p,e:=repSCparseParquetRecipe(c);return p,e}
 if hit,ok:=bc.getDerived(c.ID).(*ma1099Derived);ok {
  ma1099Hits.Add(1);return hit.r,nil
 }
 ma1099Misses.Add(1)
 mode:=ma1099Mode.Load()
 raw,r,e:=ma1099ParseNative(c,mode==3)
 if e!=nil{return nil,e}
 if mode==3{
  charge:=ma1099StaticCharge(r,raw)+4096
  if charge>bc.max/4{ma1099Rejects.Add(1);return r,nil}
  bc.putDerived(c.ID,&ma1099Derived{r:r,charge:charge},charge)
  return r,nil
 }
 charge:=ma1099StaticCharge(r,raw)+4096
 if mode==2{
  if v,e:=ma1099View(r);e==nil{
   // Use the candidate's smaller retained charge, not the temporary parent.
   charge=ma1099StaticCharge(v,raw)+4096
   if charge>bc.max/4{ma1099Rejects.Add(1);return r,nil}
   bc.putDerived(c.ID,&ma1099Derived{r:v,charge:charge},charge)
   return r,nil // the expensive miss need not inflate its newly cached copy
  }
 }
 if charge>bc.max/4{ma1099Rejects.Add(1);return r,nil}
 bc.putDerived(c.ID,&ma1099Derived{r:r,charge:charge},charge)
 return r,nil
}
func ma1099CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
