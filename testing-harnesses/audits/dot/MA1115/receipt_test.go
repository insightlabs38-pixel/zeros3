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

var ma1115Mode,ma1115Hits,ma1115Misses,ma1115Uncached,ma1115Rejects atomic.Int64

var ma1115Fallbacks atomic.Int64
type ma1115Derived struct{r *repPQRecipe;charge int64}
func ma1115Typed(c *repCall)(*repPQRecipe,error){
 cache:=c.env.Cache
 mode:=ma1115Mode.Load()
 if cache==nil||mode==0{
  if cache==nil{ma1115Uncached.Add(1)}
  _,r,e:=repSCparseParquetRecipe(c);return r,e
 }
 if hit,ok:=cache.getDerived(c.ID).(*ma1115Derived);ok{
  ma1115Hits.Add(1);return hit.r,nil
 }
 ma1115Misses.Add(1)
 if mode==1{
  raw,r,e:=repSCparseParquetLayout(c,true);if e!=nil{return nil,e}
  charge:=repPQRetainedCharge(r,raw)+4096
  if charge>cache.max/4{ma1115Rejects.Add(1);return r,nil}
  cache.putDerived(c.ID,&ma1115Derived{r,charge},charge);return r,nil
 }
 if mode==3{
  raw,p,e:=ma1115ParseNative(c,2);if e!=nil{return nil,e}
  charge:=ma1115Charge(p,raw)+4096
  if charge>cache.max/4{ma1115Rejects.Add(1);return p,nil}
  cache.putDerived(c.ID,&ma1115Derived{p,charge},charge)
  return p,nil
 }
 raw,r,e:=repSCparseParquetRecipe(c);if e!=nil{return nil,e}
 z,_,e:=ma1115Slim(r,raw)
 if e!=nil{ma1115Fallbacks.Add(1);return r,nil}
 p:=&repPQRecipe{Size:z.size,Cols:z.cols,Digests:z.digs,Ver:z.version,ma1115Rows:z.segs,ma1115Raw:z.raw}
 charge:=ma1115Charge(p,raw)+4096
 if charge>cache.max/4{ma1115Rejects.Add(1);return p,nil}
 cache.putDerived(c.ID,&ma1115Derived{p,charge},charge)
 return p,nil
}
func ma1115CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1115SignedSharedCache(t *testing.T){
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
 for round,modes:=range [][]int64{{0,2,3,0},{3,0,0,2},{0,3,2,0}}{
  for _,mode:=range modes{
   for _,mix:=range []int{1,2,4}{
    rc.purge()
    rc.mu.Lock()
    rc.max=2<<20
    rc.mu.Unlock()
    ma1115Mode.Store(mode);ma1115Hits.Store(0);ma1115Misses.Store(0);ma1115Uncached.Store(0);ma1115Rejects.Store(0);ma1115Fallbacks.Store(0)
    runtime.GC();var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=ma1115CPU()
    for j:=0;j<32;j++{
     i:=j%mix
     f:=want[i];at:=(j*198671+round*17)%(len(f)-4096)
     got:=signed(fmt.Sprintf("x%d.parquet",i),at,4096)
     if !bytes.Equal(got,f[at:at+4096]){t.Fatal("signed bytes differ",i,j,round,mode)}
    }
    elapsed,ct:=time.Since(start).Nanoseconds(),ma1115CPU()-cpu
    runtime.ReadMemStats(&b)
    rc.mu.Lock()
    n:=0;var charges int64
    for _,v:=range rc.derived{if t,ok:=v.v.(*ma1115Derived);ok{n++;charges+=t.charge}}
    cost:=rc.cost
    rc.mu.Unlock()
    if cost>rc.max||charges>cost{t.Fatal("cache obeys neither charge nor total limit")}
    t.Logf("keys=%d r=%d m=%d budget=%d typed=%d charge=%d total=%d hit=%d miss=%d no_read_cache=%d per_entry_reject=%d fallback=%d cpu=%d wall=%d alloc=%d",mix,round,mode,rc.max,n,charges,cost,ma1115Hits.Load(),ma1115Misses.Load(),ma1115Uncached.Load(),ma1115Rejects.Load(),ma1115Fallbacks.Load(),ct,elapsed,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 ma1115Mode.Store(1)
 // Deep Verify must bypass the optional serving cache as before.
 before:=ma1115Hits.Load();l.verifyOK("MA1096 typed serving");if ma1115Hits.Load()!=before{t.Fatal("Verify borrowed a serving cache entry")}
 l.close()
}


func TestMA1115ColdProjected(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 for j,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma1095/fixture/v2-brotli.parquet"}{
  b,e:=os.ReadFile("../../"+name);mustOK(t,e)
  k:=fmt.Sprintf("w%d.parquet",j);l.put(k,b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("non-native fixture")}
  _,direct,e:=ma1115ParseNative(c,2);mustOK(t,e)
  if len(direct.Segs)!=0||len(direct.compactSegs)!=0{t.Fatal("extra typed arrays")}
  h:=sha256.New();_,e=repPQdecodeRange(h,direct,c.structuredGet,0,int64(len(b)),repStructuredParquetLimits());mustOK(t,e)
  want:=sha256.Sum256(b)
  if !bytes.Equal(h.Sum(nil),want[:]){t.Fatal("direct projected whole differs")}
  for r,order:=range [][]int{{0,1,2,0},{2,0,1,0},{0,2,1,0}}{
   for _,m:=range order{
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now();cpu:=ma1115CPU()
    for i:=0;i<31;i++{
     _,q,e:=ma1115ParseNative(c,m);mustOK(t,e)
     if q.Size!=direct.Size||q.segmentCount()!=direct.segmentCount(){t.Fatal("mode geometry changed")}
    }
    du,ct:=time.Since(st).Nanoseconds(),ma1115CPU()-cpu;runtime.ReadMemStats(&b)
    t.Logf("parse file=%s r=%d mode=%d cpu=%d ns=%d alloc=%d",name,r,m,ct,du,b.TotalAlloc-a.TotalAlloc)
   }
  }
  src.close()
 }
 l.close()
}
