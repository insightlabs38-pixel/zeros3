package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)

var ma1107Mode,ma1107Hits,ma1107Misses,ma1107Uncached,ma1107Rejects atomic.Int64

var ma1107Fallbacks atomic.Int64
type ma1107Derived struct{r *repPQRecipe;charge int64}
func ma1107Typed(c *repCall)(*repPQRecipe,error){
 cache:=c.env.Cache
 mode:=ma1107Mode.Load()
 if cache==nil||mode==0{
  if cache==nil{ma1107Uncached.Add(1)}
  _,r,e:=repSCparseParquetRecipe(c);return r,e
 }
 if hit,ok:=cache.getDerived(c.ID).(*ma1107Derived);ok{
  ma1107Hits.Add(1);return hit.r,nil
 }
 ma1107Misses.Add(1)
 if mode==1{
  raw,r,e:=repSCparseParquetLayout(c,true);if e!=nil{return nil,e}
  charge:=repPQRetainedCharge(r,raw)+4096
  if charge>cache.max/4{ma1107Rejects.Add(1);return r,nil}
  cache.putDerived(c.ID,&ma1107Derived{r,charge},charge);return r,nil
 }
 raw,r,e:=repSCparseParquetRecipe(c);if e!=nil{return nil,e}
 z,_,e:=ma1107Slim(r,raw)
 if e!=nil{ma1107Fallbacks.Add(1);return r,nil}
 p:=&repPQRecipe{Size:z.size,Cols:z.cols,Digests:z.digs,Ver:z.version,ma1107Rows:z.segs,ma1107Raw:z.raw}
 charge:=ma1107Charge(p,raw)+4096
 if charge>cache.max/4{ma1107Rejects.Add(1);return p,nil}
 cache.putDerived(c.ID,&ma1107Derived{p,charge},charge)
 return p,nil
}
func ma1107CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1107SignedSharedCache(t *testing.T){
 l:=newAuthLab(t)
 var want [][]byte
 for i,f:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma863/data/pa_rg500.parquet","ma1089/fixtures/wide-v2-snappy.parquet"}{
  b,e:=os.ReadFile("../../"+f);mustOK(t,e)
  want=append(want,b);k:=fmt.Sprintf("x%d.parquet",i);l.put(k,b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 }
 l.reclaim()
 signed:=gf2SignedReader(t,l)
 _=signed("x0.parquet",0,16)
 rc:=l.s.repCache()
 bc:=rc.max
 defer func(){rc.purge();rc.mu.Lock();rc.max=bc;rc.mu.Unlock()}()
 for round,modes:=range [][]int64{{0,1,2,0},{2,0,0,1},{0,2,1,0}}{
  for _,mode:=range modes{
   for _,mix:=range []int{1,2,4}{
    rc.purge()
    rc.mu.Lock()
    rc.max=2<<20
    rc.mu.Unlock()
    ma1107Mode.Store(mode);ma1107Hits.Store(0);ma1107Misses.Store(0);ma1107Uncached.Store(0);ma1107Rejects.Store(0);ma1107Fallbacks.Store(0)
    runtime.GC();var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=ma1107CPU()
    for j:=0;j<32;j++{
     i:=j%mix
     f:=want[i];at:=(j*198671+round*17)%(len(f)-4096)
     got:=signed(fmt.Sprintf("x%d.parquet",i),at,4096)
     if !bytes.Equal(got,f[at:at+4096]){t.Fatal("signed bytes differ",i,j,round,mode)}
    }
    elapsed,ct:=time.Since(start).Nanoseconds(),ma1107CPU()-cpu
    runtime.ReadMemStats(&b)
    rc.mu.Lock()
    n:=0;var charges int64
    for _,v:=range rc.derived{if t,ok:=v.v.(*ma1107Derived);ok{n++;charges+=t.charge}}
    cost:=rc.cost
    rc.mu.Unlock()
    if cost>rc.max||charges>cost{t.Fatal("cache obeys neither charge nor total limit")}
    t.Logf("keys=%d r=%d m=%d budget=%d typed=%d charge=%d total=%d hit=%d miss=%d no_read_cache=%d per_entry_reject=%d fallback=%d cpu=%d wall=%d alloc=%d",mix,round,mode,rc.max,n,charges,cost,ma1107Hits.Load(),ma1107Misses.Load(),ma1107Uncached.Load(),ma1107Rejects.Load(),ma1107Fallbacks.Load(),ct,elapsed,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 ma1107Mode.Store(1)
 // Deep Verify must bypass the optional serving cache as before.
 before:=ma1107Hits.Load();l.verifyOK("MA1096 typed serving");if ma1107Hits.Load()!=before{t.Fatal("Verify borrowed a serving cache entry")}
 l.close()
}

