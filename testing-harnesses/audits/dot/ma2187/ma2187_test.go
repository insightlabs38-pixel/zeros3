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

func ma2187CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
type ma2187Proof struct {
 CDC,Current,Local,Plan OptimizeState
 Changes []OptimizeChange
 Options,Components,Nodes int
}
func ma2187Project(r OptimizeReport)ma2187Proof{return ma2187Proof{r.CDCOnly,r.Current,r.Local,r.Planned,r.Changes,r.Options,r.Components,r.Nodes}}

func TestMA2187SeparatedPricingWholeColdPlans(t *testing.T) {
 defer ma2182Mode.Store(0)
 b9Grouped(t,256<<10)
 files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-*.tar.gz"))
 if e!=nil||len(files)<3{t.Fatal("pinned release inputs",e)}
 src:=lr651Tar(t,files[0])
 var names []string
 for k,v:=range src{if len(v)>=96<<10{names=append(names,k)}};slices.Sort(names)
 for _,shape:=range []string{"repeat","unique"} {
  t.Run(shape,func(t *testing.T){
   l:=newAuthLab(t)
   for k:=range 3 {
    var body []byte
    for j:=range 20 {body=append(body,src[names[j%5+k*2]][:96<<10]...)}
    if shape=="unique" {
      raw,e:=os.ReadFile(files[k]);mustOK(t,e)
      body=raw[:min(len(raw),len(body))]
    }
    key:=fmt.Sprintf("object-%d",k)
    l.put(key,body)
    r:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin,Gen:1}
    for i:=0;i<len(body);i+=16<<10{
      p:=body[i:min(i+(16<<10),len(body))]
      h,e:=l.s.casWrite(p);mustOK(t,e);r.Pieces=append(r.Pieces,authPiece{h,int64(len(p))})
    }
    mustOK(t,l.s.authPublish(r))
   }
   l.reclaim()
   for k,want:=range l.want{
     _,got,e:=l.s.GetObject("b",k)
     if e!=nil||!bytes.Equal(got,want) {t.Fatal("exact reclaimed input",k,e)}
   }
   l.close()
   pol:=OptimizePolicy{AuthPolicy:AuthPolicy{Bucket:"b",AllowDelta:true,Workers:1,Candidates:1,MaxBases:1},Profile:"archive",Algorithm:"global",MaxTargets:4,MaxEvals:800}
   ctx,cancel:=context.WithTimeout(context.Background(),135*time.Second);defer cancel()
   var want ma2187Proof
   for rep:=range 7 {
    for j:=range 2 {
     arm:=(rep+j)%2
     ma2182Mode.Store(int32(arm*3))
     ma2182Compressed.Store(0)
     ma2182Reused.Store(0)
     d,e:=os.MkdirTemp(os.Getenv("TMPDIR"),"repeat-pricing-");mustOK(t,e)
     mustOK(t,os.CopyFS(d,os.DirFS(l.dir)))
     s,e:=OpenStore(d);mustOK(t,e)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     ts,c0:=time.Now(),ma2187CPU(t)
     r,e:=s.AuthorityOptimize(ctx,pol);mustOK(t,e)
     wall,cpu:=time.Since(ts).Nanoseconds(),ma2187CPU(t)-c0
     runtime.ReadMemStats(&b)
     if r.Reuse==nil||r.Nodes<3{t.Fatal("actual cold feature cache plan")}
     got:=ma2187Project(r)
     if rep==0&&arm==0{want=got}
     if !reflect.DeepEqual(got,want){t.Fatal("exact cold whole plan",shape,rep,arm)}
     fc,rc:=ma2182Compressed.Load(),ma2182Reused.Load()
     if fc==0 || (shape=="repeat"&&arm==1&&rc==0) || (shape=="unique"&&rc!=0) {t.Fatal("required price shape",shape,fc,rc)}
     s.Close();mustOK(t,os.RemoveAll(d))
     t.Logf("MA2187 row shape=%s rep=%d mode=%d calls=%d reused=%d changes=%d alloc=%d cpu=%d wall=%d",shape,rep,arm,fc,rc,len(r.Changes),b.TotalAlloc-a.TotalAlloc,cpu,wall)
    }
   }
  })
 }
}
