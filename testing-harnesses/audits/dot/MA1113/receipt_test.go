package main
import(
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
var ma1113Mode atomic.Int64
func ma1113CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1113TwoStructuredKinds(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 cases:=[]struct{f,ext string;kind repKind}{
  {"ma863/data/wide_plain.parquet","parquet",repKindParquet},
  {"ma866/data/wide_plain.sst","sst",repKindSST},
  {"ma863/data/wide_snappy.parquet","parquet",repKindParquet},
  {"ma866/data/wide_snappy.sst","sst",repKindSST},
  {"ma1095/fixture/v2-brotli.parquet","parquet",repKindParquet},
  {"ma866/data/rocksdb_lz4hc_small.sst","sst",repKindSST},
 }
 var data [][]byte
 for i,q:=range cases{
  b,e:=os.ReadFile("../../"+q.f);mustOK(t,e)
  key:=fmt.Sprintf("x%d.%s",i,q.ext)
  l.put(key,b)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=q.kind{t.Fatalf("fixture %d did not get expected %v",i,q.kind)}
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,b)
 }
 l.reclaim()
 read:=gf2SignedReader(t,l)
 cache:=l.s.repCache();cache.mu.Lock();prior:=cache.max;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 for _,budget:=range []int64{4<<20,8<<20,12<<20}{
  for r,order:=range [][]int64{{0,1,2,3,0},{3,0,2,0,1},{0,3,2,1,0}}{
   for _,m:=range order{
    cache.purge();cache.mu.Lock();cache.max=budget;cache.mu.Unlock()
    ma1113Mode.Store(m);runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);now:=time.Now();cc:=ma1113CPU()
    for j:=0;j<48;j++{
     i:=j%len(cases);d:=data[i];at:=(17+j*93811+r*11)%(len(d)-4096)
     if b:=read(fmt.Sprintf("x%d.%s",i,cases[i].ext),at,4096);!bytes.Equal(b,d[at:at+4096]){t.Fatal("mixed signed reconstruction differs",i,j,m)}
    }
    cpu,ns:=ma1113CPU()-cc,time.Since(now).Nanoseconds();runtime.ReadMemStats(&b)
    cache.mu.Lock();np,nsst:=0,0;var cp,cs int64
    for _,e:=range cache.derived{
     switch e.v.(type){case *repPQRecipe:np++;cp+=e.cost;case *repSSRecipe:nsst++;cs+=e.cost}
    }
    total:=cache.cost;cache.mu.Unlock()
    if total>budget||cp+cs>total{t.Fatal("cache budget exceeded")}
    t.Logf("cap=%d r=%d m=%d pq=%d sst=%d pq_charge=%d sst_charge=%d total=%d cpu=%d ns=%d alloc=%d",budget,r,m,np,nsst,cp,cs,total,cpu,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 l.verifyOK("parquet and SST tissue")
 l.close()
}
