//go:build linux

package main

import(
 "compress/gzip"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2215OffloadBinaryDryPlan(t *testing.T){
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 defer ma2215Mode.Store(0)
 defer func(){ma2215Trace=nil}()
 for _,lane:=range []string{"versions","release"}{
  t.Run(lane,func(t *testing.T){
   r:=newDF22Remote(t)
   var dir string
   if lane=="versions" {dir,_=df22Store(t,36,1_350_000)} else {
    dir=t.TempDir()
    s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    files,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz"));mustOK(t,e)
    slices.Sort(files)
    if len(files)<4{t.Fatal("missing pinned releases")}
    for i,f:=range files{
     raw,e:=os.Open(f);mustOK(t,e);z,e:=gzip.NewReader(raw);mustOK(t,e)
     body,e:=io.ReadAll(z);mustOK(t,e);mustOK(t,z.Close());mustOK(t,raw.Close())
     for j:=range 4 {
      key:=fmt.Sprintf("tree/%02d",j)
      off:=j*4096+i*97
      _,e=s.PutObject("b",key,body[off:len(body)-off],"application/x-tar",nil);mustOK(t,e)
     }
    }
    mustOK(t,s.Close())
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   }
   mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
   s,e:=OpenStore(dir);mustOK(t,e)
   defer s.Close()
   opt:=DefaultRemoteOffloadOptions();opt.BundleBelow=8<<20;opt.BundleTarget=20<<20
   ma2215Trace=make([]string,0)
   stock,e:=s.remoteOffload(opt);mustOK(t,e)
   reference:=slices.Clone(ma2215Trace)
   if stock.Packs<4||len(reference)<2{t.Fatal("nontrivial dry offload",stock)}
   for rep:=range 7 {
    for arm:=range 4 {
     mode:=(rep+arm)%4
     ma2215Mode.Store(int32(mode))
     runtime.GC()
     ma2215Trace=make([]string,0)
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     now:=time.Now()
     got,e:=s.remoteOffload(opt);mustOK(t,e)
     wall:=time.Since(now)
     runtime.ReadMemStats(&after)
     if got!=stock||!slices.Equal(ma2215Trace,reference){t.Fatal("dry plan changed exact cohort membership or order",got,stock)}
     t.Logf("MA2215 row lane=%s rep=%d mode=%d packs=%d groups=%d alloc=%d wall=%d",lane,rep,mode,got.Packs,len(ma2215Trace),after.TotalAlloc-before.TotalAlloc,wall.Nanoseconds())
    }
   }
  })
 }
}
