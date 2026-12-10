package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
)
var ma1119Split atomic.Bool
var ma1119Keep *repPQRecipe
func ma1119CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1119SplitRecipe(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var data [][]byte
 for i,name:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma1095/fixture/v2-brotli.parquet"}{
  d,e:=os.ReadFile("../../"+name);mustOK(t,e)
  key:=fmt.Sprintf("s%d.parquet",i);l.put(key,d)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("fixture not represented",name)}
  joined,base,e:=repSCparseParquetLayout(c,true);mustOK(t,e)
  split,e:=repSCParquetHeadPlan(c);mustOK(t,e)
  if !reflect.DeepEqual(base.Digests,split.Digests)||!reflect.DeepEqual(base.Cols,split.Cols)||base.segmentCount()!=split.segmentCount(){t.Fatal("recipe plan changed",name)}
  for j:=0;j<base.segmentCount();j++{
   if !reflect.DeepEqual(base.segmentAt(j),split.segmentAt(j)){t.Fatal("replay row changed",i,j)}
  }
  if len(c.Rep.Members)>0{
   if _,e:=repPQParseRecipeParts(c.Rep.Recipe,repStructuredParquetLimits(),true,c.Rep.Members[:len(c.Rep.Members)-1],true);e==nil{t.Fatal("short member table accepted")}
  }
  if _,e:=repPQParseRecipeParts(joined,repStructuredParquetLimits(),true,c.Rep.Members,true);e==nil&&len(c.Rep.Members)>0{t.Fatal("duplicate table accepted")}
  t.Logf("i=%d head=%d joined=%d before_charge=%d after_charge=%d",i,len(c.Rep.Recipe),len(joined),repPQProjectedCharge(base),repPQProjectedCharge(split))
  for r,order:=range [][]bool{{false,true,false},{true,false,true},{false,true,false}}{
   for _,mode:=range order{
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=ma1119CPU()
    for j:=0;j<12;j++{
     if mode{ma1119Keep,e=repSCParquetHeadPlan(c)}else{_,ma1119Keep,e=repSCparseParquetLayout(c,true)}
     mustOK(t,e)
    }
    cpu:=ma1119CPU()-start
    runtime.ReadMemStats(&b)
    t.Logf("i=%d r=%d split=%v alloc=%d cpu=%d",i,r,mode,b.TotalAlloc-a.TotalAlloc,cpu)
   }
  }
  ma1119Keep=nil
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,d)
 }
 l.reclaim();reader:=gf2SignedReader(t,l);cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=2<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock();ma1119Split.Store(false)}()
 for _,mode:=range []bool{false,true}{
  cache.purge();ma1119Split.Store(mode)
  for j:=0;j<36;j++{
   i:=j%len(data);d:=data[i];off:=(j*14177+17)%(len(d)-4096)
   if b:=reader(fmt.Sprintf("s%d.parquet",i),off,4096);!bytes.Equal(b,d[off:off+4096]){t.Fatal("signed split projection differs",i,j)}
  }
  cache.mu.Lock();cost:=cache.cost;n:=len(cache.derived);cache.mu.Unlock()
  if cost>2<<20||n!=3{t.Fatal("signed residency",mode,cost,n)}
  t.Logf("signed=36 split=%v cost=%d resident=%d",mode,cost,n)
 }
 h:=cache.hits.Load();l.verifyOK("split head and member projection")
 if h!=cache.hits.Load(){t.Fatal("Verify used the serving cache")}
 l.close()
}
