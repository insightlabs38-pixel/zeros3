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

func ma2178CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
type ma2178Proof struct {
 CDC,Current,Local,Plan OptimizeState
 Changes []OptimizeChange
 Options,Components,Nodes int
}
func ma2178Project(r OptimizeReport)ma2178Proof{return ma2178Proof{r.CDCOnly,r.Current,r.Local,r.Planned,r.Changes,r.Options,r.Components,r.Nodes}}

func TestMA2178ReuseFreshCDCPrices(t *testing.T) {
 defer ma2178Mode.Store(0)
 b9Grouped(t,256<<10)
 for _,family:=range []string{"curl","zstd"} {
  t.Run(family,func(t *testing.T){
   files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),family+"-*.tar.gz"))
   if e!=nil||len(files)<3{t.Fatal("pinned release source",e)}
   corpus:=lr651Tar(t,files[len(files)-1])
   var names []string
   for k,v:=range corpus {if len(v)>=128<<10 {names=append(names,k)}};slices.Sort(names)
   if len(names)<4 {t.Fatal("wide released source files",len(names))}
   l:=newAuthLab(t)
   for slot:=range 2 {
    for ver:=range 3 {
     body:=bytes.Clone(corpus[names[slot]][:128<<10])
     copy(body[3000+128*ver:3000+128*(ver+1)],corpus[names[slot+2]][4096+ver*128:4096+(ver+1)*128])
     key:=fmt.Sprintf("subject-%d/v%d",slot,ver)
     l.put(key,body)
     r:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin,Gen:1}
     for j:=0;j<len(body);j+=4096 {
      p:=body[j:min(len(body),j+4096)]
      h,e:=l.s.casWrite(p);mustOK(t,e);r.Pieces=append(r.Pieces,authPiece{h,int64(len(p))})
     }
     mustOK(t,l.s.authPublish(r))
    }
   }
   l.reclaim()
   missing:=0
   for key,body:=range l.want {
     _,out,e:=l.s.GetObject("b",key);if e!=nil||!bytes.Equal(out,body){t.Fatal("body-only exact",key,e)}
     cs,e:=chunkPieces(l.man(key));mustOK(t,e)
     for _,c:=range cs{if n,e:=l.s.casStat(c.SHA);e!=nil||n!=c.Len{missing++}}
   }
   if missing<4{t.Fatal("must actually price missing CDC records",missing)}
   l.close()
   pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,Workers:1,Candidates:2,MaxBases:1,Bucket:"b",PriceCurrentStorage:family=="curl"},Algorithm:"global",Profile:"archive",MaxTargets:8,MaxEvals:1000}
   ctx,cancel:=context.WithTimeout(context.Background(),135*time.Second);defer cancel()
   for _,warm:=range []bool{false,true} {
    var want ma2178Proof
    for rep:=range 7 {
     for j:=range 2 {
      mode:=(rep+j)%2
      d,e:=os.MkdirTemp(os.Getenv("TMPDIR"),"cdc-plan-");mustOK(t,e)
      mustOK(t,os.CopyFS(d,os.DirFS(l.dir)))
      s,e:=OpenStore(d);mustOK(t,e)
      ma2178Mode.Store(0)
      if warm {pre,e:=s.AuthorityOptimize(ctx,pol);mustOK(t,e);if pre.Reuse==nil{t.Fatal("needed persisted feature cache")}}
      ma2178Mode.Store(int32(mode))
      ma2178Direct.Store(0);ma2178Feature.Store(0);ma2178Reused.Store(0)
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      ts,c0:=time.Now(),ma2178CPU(t)
      got,e:=s.AuthorityOptimize(ctx,pol);mustOK(t,e)
      wall,cpu:=time.Since(ts).Nanoseconds(),ma2178CPU(t)-c0
      runtime.ReadMemStats(&b)
      if got.Reuse==nil || got.Nodes<6 {t.Fatal("native cache and complete planner graph")}
      proj:=ma2178Project(got)
      if rep==0&&mode==0{want=proj}
      if !reflect.DeepEqual(proj,want){t.Fatal("identical complete plan",family,warm,rep,mode)}
      fc,dc,reuse:=ma2178Feature.Load(),ma2178Direct.Load(),ma2178Reused.Load()
      if !warm && ((mode==0 && (dc==0||fc==0)) || (mode==1&&(dc!=0||reuse==0))) {t.Fatal("must exercise exact fresh fallback",mode,fc,dc,reuse)}
      s.Close();mustOK(t,os.RemoveAll(d))
      t.Logf("MA2178 row family=%s warm=%t rep=%d mode=%d missing=%d feature=%d direct=%d reused=%d changes=%d alloc=%d cpu=%d wall=%d",family,warm,rep,mode,missing,fc,dc,reuse,len(got.Changes),b.TotalAlloc-a.TotalAlloc,cpu,wall)
     }
    }
   }
  })
 }
}
