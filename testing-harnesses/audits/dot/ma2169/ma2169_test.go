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

func ma2169CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
type ma2169Proof struct {
 CDC,Current,Local,Plan OptimizeState
 Changes []OptimizeChange
 Options,Components,Nodes,Live int
}
func ma2169Project(r OptimizeReport)ma2169Proof {
 return ma2169Proof{r.CDCOnly,r.Current,r.Local,r.Planned,r.Changes,r.Options,r.Components,r.Nodes,r.Live}
}

func TestMA2169OptimizeReportCosts(t *testing.T) {
 defer func(){ma2169States=nil}()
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
    l.close();l.open()
    ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
    for _,warm:=range []bool{false,true}{
     pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,MaxDepth:2,MaxBases:1,Candidates:2,Workers:1,PriceCurrentStorage:flavor=="curl",Bucket:"b"},Profile:"archive",Algorithm:"global",MaxTargets:8,MaxEvals:1000,noPlanCache:!warm}
     ma2169States=nil
     ref,e:=l.s.AuthorityOptimize(ctx,pol);mustOK(t,e)
     if ref.Nodes<6||ref.Components<6||ref.Options<6||ref.Live<6 {t.Fatal("material full graph",ref.Nodes,ref.Components,ref.Options,ref.Live)}
     want:=ma2169Project(ref)
     for rep:=range 5{
      for arm:=range 2{
       if arm==0 {ma2169States=nil} else {ma2169States=map[string]int64{}}
       ma2169Comparable=0
       runtime.GC()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a)
       start,c0:=time.Now(),ma2169CPU(t)
       got,e:=l.s.AuthorityOptimize(ctx,pol);mustOK(t,e)
       ns,cpu:=time.Since(start).Nanoseconds(),ma2169CPU(t)-c0
       runtime.ReadMemStats(&b)
       if !reflect.DeepEqual(ma2169Project(got),want){t.Fatal("full plan identity",flavor,warm,rep,arm)}
       t.Logf("MA2169 row family=%s pieces=%d cache=%t rep=%d mode=%d nodes=%d changes=%d alloc=%d cpu=%d wall=%d state_cdc=%d state_current=%d state_local=%d state_global=%d gc_wall=%d candidate_wall=%d search_wall=%d equal=%d",flavor,pc,warm,rep,arm,got.Nodes,len(got.Changes),b.TotalAlloc-a.TotalAlloc,cpu,ns,ma2169States["cdc"],ma2169States["current"],ma2169States["local"],ma2169States["global"],ma2169States["gc"],int64(got.CandidateSeconds*1e9),int64(got.SearchSeconds*1e9),ma2169Comparable)
      }
     }
    }
   })
 }
}
