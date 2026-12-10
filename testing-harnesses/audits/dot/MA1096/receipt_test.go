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

var ma1096Mode,ma1096Hits,ma1096Misses,ma1096Uncached,ma1096Rejects atomic.Int64
type ma1096Derived struct{r *repPQRecipe; charge int64}
func ma1096Typed(c *repCall)(*repPQRecipe,error){
 bc:=c.env.Cache
 if bc==nil{
  ma1096Uncached.Add(1)
  _,p,e:=repSCparseParquetRecipe(c);return p,e
 }
 if ma1096Mode.Load()==0{_,p,e:=repSCparseParquetRecipe(c);return p,e}
 if hit,ok:=bc.getDerived(c.ID).(*ma1096Derived);ok {
  ma1096Hits.Add(1);return hit.r,nil
 }
 ma1096Misses.Add(1)
 raw,r,e:=repSCparseParquetRecipe(c)
 if e!=nil{return nil,e}
 charge:=ma1096Charge(r,raw)+4096 // visible backing, index/allocator cushion
 if charge>bc.max/4{ma1096Rejects.Add(1);return r,nil}
 bc.putDerived(c.ID,&ma1096Derived{r:r,charge:charge},charge)
 return r,nil
}
func ma1096CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1096SignedSharedCache(t *testing.T){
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
   for _,mix:=range []bool{false,true}{
    rc.purge()
    rc.mu.Lock()
    rc.max=8<<20
    if mode==2{rc.max=2<<20}
    rc.mu.Unlock()
    ma1096Mode.Store(mode);ma1096Hits.Store(0);ma1096Misses.Store(0);ma1096Uncached.Store(0);ma1096Rejects.Store(0)
    runtime.GC();var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=ma1096CPU()
    for j:=0;j<32;j++{
     i:=0;if mix{i=j%len(want)}
     f:=want[i];at:=(j*198671+round*17)%(len(f)-4096)
     got:=signed(fmt.Sprintf("x%d.parquet",i),at,4096)
     if !bytes.Equal(got,f[at:at+4096]){t.Fatal("signed bytes differ",i,j,round,mode)}
    }
    elapsed,ct:=time.Since(start).Nanoseconds(),ma1096CPU()-cpu
    runtime.ReadMemStats(&b)
    rc.mu.Lock()
    n:=0;var charges int64
    for _,v:=range rc.derived{if t,ok:=v.v.(*ma1096Derived);ok{n++;charges+=t.charge}}
    cost:=rc.cost
    rc.mu.Unlock()
    if cost>rc.max||charges>cost{t.Fatal("cache obeys neither charge nor total limit")}
    t.Logf("mix=%v r=%d m=%d budget=%d typed=%d charge=%d total=%d hit=%d miss=%d no_read_cache=%d per_entry_reject=%d cpu=%d wall=%d alloc=%d",mix,round,mode,rc.max,n,charges,cost,ma1096Hits.Load(),ma1096Misses.Load(),ma1096Uncached.Load(),ma1096Rejects.Load(),ct,elapsed,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 ma1096Mode.Store(1)
 // Deep Verify must bypass the optional serving cache as before.
 before:=ma1096Hits.Load();l.verifyOK("MA1096 typed serving");if ma1096Hits.Load()!=before{t.Fatal("Verify borrowed a serving cache entry")}
 l.close()
}
