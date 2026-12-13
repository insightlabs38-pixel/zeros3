package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "sync"
 "testing"
 "time"
)

func TestMA2859IdentityWorkers(t *testing.T) {
 if os.Getenv("MA2777_ARCHIVES")==""{t.Skip("release corpus absent")}
 useLooseLayout(t,"seed physical V2 identity audit")
 raw:=ma2777SourceCorpus(t,os.Getenv("MA2777_ARCHIVES"))
 dst:=t.TempDir()
 st,e:=OpenStore(dst);mustOK(t,e);mustOK(t,st.ensureFeature(packHeaderV2Feature))
 dir:=tierPackDir(dst,tierHot);mustOK(t,os.MkdirAll(dir,0755))
 for i:=range 4096{
  p:=raw[64*i:64*(i+1)]
  b,e:=st.newPackBuilder(tierHot,nil,1);mustOK(t,e);b.Add(sha256.Sum256(p),p)
  f,_,e:=b.Finish();mustOK(t,e)
  mustOK(t,os.Rename(f,filepath.Join(dir,fmt.Sprintf("%x",b.sum)+packFileSuffix)))
 }
 mustOK(t,st.Close())
 files,e:=listPackInventory(dst,storeFormatVersionTiers-1);mustOK(t,e)
 if len(files)!=4096{t.Fatal("wrong native file count",len(files))}
 rs:=newLocRunSet(t.TempDir(),"ma2856",false);defer rs.close()
 want:=make([]packIndexIdentity,len(files));sizes:=make([]int64,len(files))
 for i,f:=range files{
  want[i],sizes[i],e=rs.identity(f.t,strings.TrimSuffix(f.name,packFileSuffix),f.path);mustOK(t,e)
 }
 type result struct{v packIndexIdentity; size int64; e error}
 for _,mode:=range []string{"warm","fresh-identity"}{
  for pair:=range 7 {
   for order:=range 4{
    arm:=(pair+order)%4
    runtime.GC()
    var a,z runtime.MemStats;runtime.ReadMemStats(&a)
    c,w:=df72CPU(),time.Now()
    var results []result
    if arm>0{results=make([]result,len(files))}
    for rep:=range 3{
     if mode=="fresh-identity"{rs.ident=make(map[locPackKey]packIndexIdentity)}
     if arm==0{
      for i,f:=range files{
       v,sz,err:=rs.identity(f.t,strings.TrimSuffix(f.name,packFileSuffix),f.path)
       if err!=nil||v!=want[i]||sz!=sizes[i]{t.Fatalf("stock identity differs rep=%d i=%d %v",rep,i,err)}
      }
      continue
     }
     workers:=[]int{0,1,2,4}[arm]
     work:=func(lo,hi int){
      for i:=lo;i<hi;i++{
       f:=files[i];id:=strings.TrimSuffix(f.name,packFileSuffix)
       v,sz,e:=ma2859Observe(f.t,id,f.path,rs.ident)
       results[i]=result{v,sz,e}
      }
     }
     if workers==1{work(0,len(files))}else{
      var wg sync.WaitGroup
      for worker:=range workers{
       lo,hi:=len(files)*worker/workers,len(files)*(worker+1)/workers
       wg.Go(func(){work(lo,hi)})
      }
      wg.Wait()
     }
     for i,r:=range results{
      if r.e!=nil||r.v!=want[i]||r.size!=sizes[i]{t.Fatalf("staged identity differs rep=%d i=%d %v",rep,i,r.e)}
      if mode=="fresh-identity"{
       f:=files[i];rs.ident[locPackKey{f.t,strings.TrimSuffix(f.name,packFileSuffix)}]=r.v
      }
     }
    }
    cpu,wall:=df72CPU()-c,time.Since(w);runtime.ReadMemStats(&z)
    t.Logf("MA2859 mode=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d",mode,pair,[]string{"stock","stage1","stage2","stage4"}[arm],cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
   }
  }
 }
}
