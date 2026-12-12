//go:build linux

package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2175CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
type ma2175Proof struct {
 CDC,Current,Local,Plan OptimizeState
 Changes []OptimizeChange
 Options,Components,Nodes,Live int
}
func ma2175Project(r OptimizeReport)ma2175Proof {
 return ma2175Proof{r.CDCOnly,r.Current,r.Local,r.Planned,r.Changes,r.Options,r.Components,r.Nodes,r.Live}
}

func TestMA2175MatchedPlannerReportReuse(t *testing.T) {
 defer ma2172Mode.Store(0)
 b9Grouped(t,256<<10)
 for _,flavor:=range []string{"nginx","curl","zstd"} {
   t.Run(flavor,func(t *testing.T){
    files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),flavor+"-*.tar.gz"))
    if e!=nil||len(files)<3{t.Fatal("pinned release sources",e)}
    data:=lr651Tar(t,files[1])
    var names []string
    for k,v:=range data{if len(v)>=48<<10{names=append(names,k)}};slices.Sort(names)
    l:=newAuthLab(t)
    pc:=8;if flavor=="zstd"{pc=192};if flavor=="nginx"{pc=96}
    for k:=range 3 {
      src:=data[names[k]][:48<<10]
      for ver:=range 3 {
       key:=fmt.Sprintf("family-%d/v%d",k,ver)
       body:=bytes.Clone(src)
       off:=4096+128*ver
       copy(body[off:off+128],data[names[k+2]][ver*128:(ver+1)*128])
       l.put(key,body)
       rec:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin,Gen:1}
       for i:=range pc{
        a,b:=i*len(body)/pc,(i+1)*len(body)/pc
        h,e:=l.s.casWrite(body[a:b]);mustOK(t,e)
        rec.Pieces=append(rec.Pieces,authPiece{h,int64(b-a)})
       }
       mustOK(t,l.s.authPublish(rec))
      }
    }
    l.close();l.open()
    ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
    for _,warm:=range []bool{false,true}{
     pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,MaxDepth:2,MaxBases:1,Candidates:2,Workers:1,PriceCurrentStorage:flavor=="curl",Bucket:"b"},Profile:"archive",Algorithm:"global",MaxTargets:8,MaxEvals:1000,noPlanCache:!warm}
     ma2172Mode.Store(0)
     ref,e:=l.s.AuthorityOptimize(ctx,pol);mustOK(t,e)
     if ref.Nodes<6||ref.Components<6||ref.Options<6||ref.Live<6 {t.Fatal("material full graph",ref.Nodes,ref.Components,ref.Options,ref.Live)}
     want:=ma2175Project(ref)
     l.close()
     for rep:=range 7{
      for arm:=range 2{
       mode:=(rep+arm)%2
       ma2172Mode.Store(int32(mode))
       ma2172Hits.Store(0)
       ma2172Checks.Store(0)
       replica,e:=os.MkdirTemp(os.Getenv("TMPDIR"),"plan-replica-");mustOK(t,e)
       mustOK(t,os.CopyFS(replica,os.DirFS(l.dir)))
       s,e:=OpenStore(replica);mustOK(t,e)
       runtime.GC()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a)
       start,c0:=time.Now(),ma2175CPU(t)
       got,e:=s.AuthorityOptimize(ctx,pol);mustOK(t,e)
       ns,cpu:=time.Since(start).Nanoseconds(),ma2175CPU(t)-c0
       runtime.ReadMemStats(&b)
       if !reflect.DeepEqual(ma2175Project(got),want){t.Fatal("full plan identity",flavor,warm,rep,mode)}
       if mode!=0 && ma2172Checks.Load()!=2 {t.Fatal("two guarded summary checks")}
       s.Close()
       mustOK(t,os.RemoveAll(replica))
       t.Logf("MA2175 row family=%s pieces=%d cache=%t rep=%d mode=%d nodes=%d changes=%d alloc=%d cpu=%d wall=%d hits=%d",flavor,pc,warm,rep,mode,got.Nodes,len(got.Changes),b.TotalAlloc-a.TotalAlloc,cpu,ns,ma2172Hits.Load())
      }
     }
     l.open()
    }
   })
 }
}
