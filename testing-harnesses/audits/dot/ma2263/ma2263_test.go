//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2263CPU() int64{
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
type ma2263Artifact struct { catalog [32]byte; runs [][32]byte; objects uint32 }
func TestMA2263ActualSimilarityIndexBuild(t *testing.T){
 g1CDCSpecific(t,"layout")
 ma2248Direct.Store(true)
 defer ma2248Direct.Store(false)
 defer ma2263Mode.Store(0)
 for _,lane:=range []string{"curl","nginx"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("release"))
   source,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
   slices.Sort(source);if len(source)!=4{t.Fatal("pinned corpus list differs",source)}
   var pinned [32]byte
   var logical int64
   for _,p:=range source{
    f,e:=os.Open(p);mustOK(t,e)
    g,e:=gzip.NewReader(f);mustOK(t,e)
    body,e:=io.ReadAll(g);mustOK(t,e);mustOK(t,g.Close());mustOK(t,f.Close())
    _,e=s.PutObject("release","tree",body,"application/x-tar",nil);mustOK(t,e)
    pinned=sha256.Sum256(body);logical+=int64(len(body))
   }
   mustOK(t,s.Close())
   // Force steady-state store readers through native packed bytes.
   cr,e:=compactStore(dir,authCompactOpts());mustOK(t,e)
   t.Logf("MA2263 pack lane=%s receipt=%+v",lane,cr)
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   var base ma2263Artifact
   reps:=8
   if lane=="nginx"{reps=4}
   for rep:=range reps{
    for arm:=range 4{
     mode:=(rep+arm)%4;ma2263Mode.Store(int32(mode));ma2263StreamOpen.Store(0)
     ma2258Reads.Store(0);ma2258Bytes.Store(0);ma2258ReadNanos.Store(0)
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     start:=ma2263CPU();wall:=time.Now()
     report,snapshots,e:=s.authSimilarityFence();mustOK(t,e)
     // Normal stage paths fill this with UnixNano. Pin only that field for
     // exact artifact comparison (state fencing and root walk still actual).
     report.Generation=22580000
     roots,e:=s.authSimilarityRoots(snapshots);mustOK(t,e)
     report,e=s.writeAuthSimilarityStage(report,roots,nil,nil,false);mustOK(t,e)
     elapsed,cpu:=time.Since(wall),ma2263CPU()-start
     runtime.ReadMemStats(&after)
     if ma2258Reads.Load()==0||ma2258Bytes.Load()!=logical{t.Fatal("source byte/request budget differs",ma2258Reads.Load(),ma2258Bytes.Load(),logical)}
     catalog,e:=os.ReadFile(filepath.Join(report.Directory,"catalog.zsc"));mustOK(t,e)
     got:=ma2263Artifact{catalog:sha256.Sum256(catalog),objects:report.Objects}
     for _,r:=range report.Runs{d,e:=os.ReadFile(filepath.Join(report.Directory,r.Name));mustOK(t,e);got.runs=append(got.runs,sha256.Sum256(d))}
     if got.objects!=4||len(got.runs)==0{t.Fatal("did not index exact current plus three histories",got.objects,len(got.runs))}
     if rep==0&&arm==0{base=got}
     if base.catalog!=got.catalog||base.objects!=got.objects||!slices.Equal(base.runs,got.runs){t.Fatal("native index bytes changed",lane,rep,mode)}
     if !bytes.Equal(catalog[:4],[]byte("ZSC1")){t.Fatal("not a native index")}
     t.Logf("MA2263 row lane=%s rep=%d mode=%d logical=%d objects=%d runs=%d cpu=%d wall=%d alloc=%d gc=%d reads=%d opens=%d source_nanos=%d catalog=%x",lane,rep,mode,logical,got.objects,len(got.runs),cpu,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,after.NumGC-before.NumGC,ma2258Reads.Load(),ma2263StreamOpen.Load(),ma2258ReadNanos.Load(),got.catalog)
     if rep==reps-1&&arm==3{
      name:=filepath.Base(report.Directory)
      mustOK(t,s.publishAuthSimilarityStage(name))
      active,e:=s.readAuthSimilarityCurrent();mustOK(t,e)
      if active.Directory!=report.Directory{t.Fatal("native metadata activation changed")}
      _,restored,e:=s.GetObject("release","tree");mustOK(t,e)
      if sha256.Sum256(restored)!=pinned{t.Fatal("native current body changed")}
     }else{mustOK(t,os.RemoveAll(report.Directory))}
    }
   }
  })
 }
}
