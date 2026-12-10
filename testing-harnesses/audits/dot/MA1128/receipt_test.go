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
var ma1128Mode atomic.Int64
var ma1128PQHits,ma1128SSTHits,ma1128RootHits atomic.Uint64
func ma1128CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return (int64(r.Utime.Sec)+int64(r.Stime.Sec))*1e9+(int64(r.Utime.Usec)+int64(r.Stime.Usec))*1000
}
func TestMA1128SharedRootPressure(t *testing.T){
 useLooseLayout(t,"calibrate previously published manifest-backed aux roots")
 l:=newAuthLab(t)
 l.s.rep.hardCodecs.Store(true)
 type fixture struct{path,ext string;kind repKind}
 set:=[]fixture{
  {"ma863/data/wide_plain.parquet","parquet",repKindParquet},
  {"ma866/data/wide_plain.sst","sst",repKindSST},
  {"ma863/data/wide_snappy.parquet","parquet",repKindParquet},
  {"ma866/data/wide_snappy.sst","sst",repKindSST},
  {"ma1095/fixture/v2-brotli.parquet","parquet",repKindParquet},
  {"ma866/data/rocksdb_lz4hc_small.sst","sst",repKindSST},
 }
 var data [][]byte
 for i,f:=range set{
  d,e:=os.ReadFile("../../"+f.path);mustOK(t,e)
  k:=fmt.Sprintf("m%d.%s",i,f.ext);l.put(k,d)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=f.kind{t.Fatal("not exact structured rep",i)}
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,d)
 }
 l.reclaim()
 l.s.setRepMode(repModePrefer)
 aux:=ma1127PublishRoots(t,l.s,16,128)
 read:=gf2SignedReader(t,l)
 c:=l.s.repCache()
 c.mu.Lock();old:=c.max;c.max=4<<20;c.mu.Unlock()
 defer func(){c.purge();c.mu.Lock();c.max=old;c.mu.Unlock();ma1128Mode.Store(0)}()
 startFallbacks:=l.s.rep.fallbacks.Load()
 for _,n:=range []int{0,8,16}{
  for r,order:=range [][]int64{{0,1,2,3,0},{3,2,0,1,0},{0,3,1,2,0}}{
   for _,m:=range order{
    c.purge();ma1128Mode.Store(m);runtime.GC()
    qp,qs,qr:=ma1128PQHits.Load(),ma1128SSTHits.Load(),ma1128RootHits.Load()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,wall:=ma1128CPU(),time.Now()
    peakRoots:=int64(0)
    for pass:=0;pass<3;pass++{
     for i,x:=range aux[:n]{
      pos:=i*3181+pass*9139+5
      if y:=read(x.key,pos,4096);!bytes.Equal(y,x.source[pos:pos+4096]){t.Fatal("aux range changed",n,r,m,i)}
     }
     c.mu.Lock()
     var sums int64;for _,v:=range c.roots{sums+=v.cost}
     peakRoots=max(peakRoots,sums);c.mu.Unlock()
     for j:=0;j<18;j++{
      i:=j%len(set);want:=data[i];pos:=(19+(pass*18+j)*93811+r*11)%(len(want)-4096)
      if y:=read(fmt.Sprintf("m%d.%s",i,set[i].ext),pos,4096);!bytes.Equal(y,want[pos:pos+4096]){t.Fatal("structured range changed",n,r,m,i)}
     }
    }
    co,ns:=ma1128CPU()-cpu,time.Since(wall).Nanoseconds();runtime.ReadMemStats(&b)
    c.mu.Lock()
    var roots,wrappers,pq,ss int64
    var nq,nt int
    for _,v:=range c.roots{roots+=v.cost}
    for _,v:=range c.reps{wrappers+=v.cost}
    for _,v:=range c.derived{
     switch v.v.(type){case *repPQRecipe:nq++;pq+=v.cost;case *repSSRecipe:nt++;ss+=v.cost}
    }
    tot:=c.cost;c.mu.Unlock()
    if tot>4<<20||roots+wrappers+pq+ss!=tot||n>0&&peakRoots==0{t.Fatal("no actual root pressure or wrong accounting",n,m,peakRoots,tot)}
    t.Logf("aux=%d rotate=%d mode=%d signed=%d pq=%d sst=%d pq_charge=%d sst_charge=%d roots=%d peak_roots=%d pq_hits=%d sst_hits=%d root_hits=%d wrappers=%d total=%d cpu=%d wall=%d alloc=%d",n,r,m,3*(n+18),nq,nt,pq,ss,roots,peakRoots,ma1128PQHits.Load()-qp,ma1128SSTHits.Load()-qs,ma1128RootHits.Load()-qr,wrappers,tot,co,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 if l.s.rep.fallbacks.Load()!=startFallbacks {t.Fatal("mixed fallback changed route")}
 l.verifyOK("mixed structured and distinct manifest root traffic")
 l.close()
}
