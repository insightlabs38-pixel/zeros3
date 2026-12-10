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

var ma1097Mode,ma1097Hits,ma1097Misses,ma1097Uncached,ma1097Rejects atomic.Int64
type ma1097Derived struct{r *repPQRecipe; charge int64}
func ma1097Typed(c *repCall)(*repPQRecipe,error){
 bc:=c.env.Cache
 if bc==nil{
  ma1097Uncached.Add(1)
  _,p,e:=repSCparseParquetRecipe(c);return p,e
 }
 if ma1097Mode.Load()==0{_,p,e:=repSCparseParquetRecipe(c);return p,e}
 if hit,ok:=bc.getDerived(c.ID).(*ma1097Derived);ok {
  ma1097Hits.Add(1);return hit.r,nil
 }
 ma1097Misses.Add(1)
 raw,r,e:=repSCparseParquetRecipe(c)
 if e!=nil{return nil,e}
 charge:=ma1097StaticCharge(r,raw)+4096 // visible backing, index/allocator cushion
 if charge>bc.max/4{ma1097Rejects.Add(1);return r,nil}
 bc.putDerived(c.ID,&ma1097Derived{r:r,charge:charge},charge)
 return r,nil
}
func ma1097CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1097SignedSharedCache(t *testing.T){
 l:=newAuthLab(t)
 var want [][]byte
 for i,f:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma863/data/pa_rg500.parquet","ma1089/fixtures/wide-v2-snappy.parquet"}{
  b,e:=os.ReadFile("../../"+f);mustOK(t,e)
  want=append(want,b);k:=fmt.Sprintf("x%d.parquet",i);l.put(k,b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
 }
 l.reclaim()
 // Verify the typed-size arithmetic against alias-aware backing intervals.
 for i:=range want{
  k:=fmt.Sprintf("x%d.parquet",i)
  ar,e:=l.s.authLoad(sha256.Sum256(want[i]));mustOK(t,e)
  src:=l.s.newRepSource(ar.Root.Descs,nil)
  call,e:=(&repEnv{Src:src, Limits:repProdLimits}).open(ar.Root.Rep);mustOK(t,e)
  if call.Rep.Kind!=repKindParquet{t.Fatal("not a Parquet root",k)}
  raw,r,e:=repSCparseParquetRecipe(call);mustOK(t,e)
  exact,approx:=ma1097Charge(r,raw),ma1097StaticCharge(r,raw)
  if approx<exact||approx>exact+2048{t.Fatal("nonconservative or excessive charging",k,approx,exact)}
  t.Logf("root=%s alias=%d arithmetic=%d wire=%d",k,exact,approx,len(raw))
  src.close()
 }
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
    ma1097Mode.Store(mode);ma1097Hits.Store(0);ma1097Misses.Store(0);ma1097Uncached.Store(0);ma1097Rejects.Store(0)
    runtime.GC();var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=ma1097CPU()
    for j:=0;j<32;j++{
     i:=0;if mix{i=j%len(want)}
     f:=want[i];at:=(j*198671+round*17)%(len(f)-4096)
     got:=signed(fmt.Sprintf("x%d.parquet",i),at,4096)
     if !bytes.Equal(got,f[at:at+4096]){t.Fatal("signed bytes differ",i,j,round,mode)}
    }
    elapsed,ct:=time.Since(start).Nanoseconds(),ma1097CPU()-cpu
    runtime.ReadMemStats(&b)
    rc.mu.Lock()
    n:=0;var charges int64
    for _,v:=range rc.derived{if t,ok:=v.v.(*ma1097Derived);ok{n++;charges+=t.charge}}
    cost:=rc.cost
    rc.mu.Unlock()
    if cost>rc.max||charges>cost{t.Fatal("cache obeys neither charge nor total limit")}
    t.Logf("mix=%v r=%d m=%d budget=%d typed=%d charge=%d total=%d hit=%d miss=%d no_read_cache=%d per_entry_reject=%d cpu=%d wall=%d alloc=%d",mix,round,mode,rc.max,n,charges,cost,ma1097Hits.Load(),ma1097Misses.Load(),ma1097Uncached.Load(),ma1097Rejects.Load(),ct,elapsed,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 ma1097Mode.Store(1)
 // Deep Verify must bypass the optional serving cache as before.
 before:=ma1097Hits.Load();l.verifyOK("MA1096 typed serving");if ma1097Hits.Load()!=before{t.Fatal("Verify borrowed a serving cache entry")}
 l.close()
}
