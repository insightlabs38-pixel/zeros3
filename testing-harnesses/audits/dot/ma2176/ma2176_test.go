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

func ma2176CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
type ma2176Proof struct {
 CDC,Current,Local,Plan OptimizeState
 Changes []OptimizeChange
 Options,Components,Nodes,Live int
}
func ma2176Project(r OptimizeReport)ma2176Proof {
 return ma2176Proof{r.CDCOnly,r.Current,r.Local,r.Planned,r.Changes,r.Options,r.Components,r.Nodes,r.Live}
}

func TestMA2176PartialReportProbeReuse(t *testing.T) {
 b9Grouped(t,256<<10)
 for _,flavor:=range []string{"curl","zstd"} {
   t.Run(flavor,func(t *testing.T){
    files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),flavor+"-*.tar.gz"))
    if e!=nil||len(files)<3{t.Fatal("pinned release sources",e)}
    data:=lr651Tar(t,files[len(files)-1])
    var names []string
    for k,v:=range data{if len(v)>=48<<10{names=append(names,k)}};slices.Sort(names)
    l:=newAuthLab(t)
    pc:=4;if flavor=="zstd"{pc=128}
    for k:=range 2 {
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
    // Controls have no close match in the published-source file histories.
    for i:=range 4 {
       body:=genRandomBytes(int64(90931+i*177),48<<10)
       l.put(fmt.Sprintf("isolated/%d",i),body)
       _,e:=g1Pin(l.s,body);mustOK(t,e)
    }
    l.close();l.open()
    ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
    for _,warm:=range []bool{false,true}{
     ma2172Mode.Store(0);ma2176Mode.Store(0)
     pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,MaxDepth:2,MaxBases:1,Candidates:2,Workers:1,PriceCurrentStorage:flavor=="curl",Bucket:"b"},Profile:"archive",Algorithm:"global",MaxTargets:8,MaxEvals:1000,noPlanCache:!warm}
      ref,e:=l.s.AuthorityOptimize(ctx,pol);mustOK(t,e)
     if ref.Nodes<6||ref.Components<6||ref.Options<6||ref.Live<6 {t.Fatal("material full graph",ref.Nodes,ref.Components,ref.Options,ref.Live)}
     want:=ma2176Project(ref)
     for rep:=range 3{
      for arm:=range 4{
       mode:=(rep+arm)%4
       ma2172Mode.Store(int32(mode&1))
       ma2176Mode.Store(int32(mode&2))
       ma2172Hits.Store(0)
       ma2176Hits.Store(0)
       runtime.GC()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a)
       start,c0:=time.Now(),ma2176CPU(t)
       got,e:=l.s.AuthorityOptimize(ctx,pol);mustOK(t,e)
       ns,cpu:=time.Since(start).Nanoseconds(),ma2176CPU(t)-c0
       runtime.ReadMemStats(&b)
       if !reflect.DeepEqual(ma2176Project(got),want){t.Fatal("full plan identity",flavor,warm,rep,arm)}
       t.Logf("MA2176 row family=%s pieces=%d cache=%t rep=%d mode=%d nodes=%d changes=%d alloc=%d cpu=%d wall=%d full_hits=%d probe_hits=%d",flavor,pc,warm,rep,mode,got.Nodes,len(got.Changes),b.TotalAlloc-a.TotalAlloc,cpu,ns,ma2172Hits.Load(),ma2176Hits.Load())
      }
     }
    }
   })
 }
}
