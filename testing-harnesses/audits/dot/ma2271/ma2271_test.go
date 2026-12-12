//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2271CPU() int64{
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
type ma2271Artifact struct { catalog [32]byte; runs [][32]byte; objects uint32 }
func TestMA2271ActualSimilarityIndexBuild(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2248Direct.Store(false)
 defer ma2257Enabled.Store(false)
 defer ma2265Tile.Store(0)
 defer ma2266Adaptive.Store(false)
 for _,lane:=range []string{"sqlite_1k_interleaved","sqlite_16k_populated"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("release"))
   source,e:=filepath.Glob(filepath.Join(os.Getenv("MA2271_CORPUS"),lane+"-*.db"));mustOK(t,e)
   slices.Sort(source);if len(source)!=3{t.Fatal("pinned corpus list differs",source)}
   var pinned [32]byte
   var logical int64
   for _,p:=range source{
    body,e:=os.ReadFile(p);mustOK(t,e)
    _,e=s.PutObject("release","tree",body,"application/x-sqlite3",nil);mustOK(t,e)
    pinned=sha256.Sum256(body);logical+=int64(len(body))
   }
   mustOK(t,s.Close())
   // Force steady-state store readers through native packed bytes.
   cr,e:=compactStore(dir,authCompactOpts());mustOK(t,e)
   t.Logf("MA2271 pack lane=%s receipt=%+v",lane,cr)
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   var base ma2271Artifact
   reps:=16
   for rep:=range reps{
    for arm:=range 4{
     mode:=(rep+arm)%4
     tile:=[]int32{0,256,256,0}[mode]
     ma2266Adaptive.Store(mode==2);ma2266ReadsProbed.Store(0);ma2266ReadsSelected.Store(0);ma2271GateTime.Store(0);ma2271KernelTime.Store(0)
     ma2248Direct.Store(true);ma2257Enabled.Store(tile!=0);ma2265Tile.Store(tile);ma2257Elided.Store(0)
     ma2262Reads.Store(0);ma2262Bytes.Store(0);ma2262ReadNanos.Store(0)
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     start:=ma2271CPU();wall:=time.Now()
     report,snapshots,e:=s.authSimilarityFence();mustOK(t,e)
     // Normal stage paths fill this with UnixNano. Pin only that field for
     // exact artifact comparison (state fencing and root walk still actual).
     report.Generation=22620000
     roots,e:=s.authSimilarityRoots(snapshots);mustOK(t,e)
     report,e=s.writeAuthSimilarityStage(report,roots,nil,nil,false);mustOK(t,e)
     elapsed,cpu:=time.Since(wall),ma2271CPU()-start
     runtime.ReadMemStats(&after)
     if ma2262Reads.Load()==0||ma2262Bytes.Load()!=logical{t.Fatal("source byte/request budget differs",ma2262Reads.Load(),ma2262Bytes.Load(),logical)}
     catalog,e:=os.ReadFile(filepath.Join(report.Directory,"catalog.zsc"));mustOK(t,e)
     got:=ma2271Artifact{catalog:sha256.Sum256(catalog),objects:report.Objects}
     for _,r:=range report.Runs{d,e:=os.ReadFile(filepath.Join(report.Directory,r.Name));mustOK(t,e);got.runs=append(got.runs,sha256.Sum256(d))}
     if got.objects!=3||len(got.runs)==0{t.Fatal("did not index exact current plus two histories",got.objects,len(got.runs))}
     if rep==0&&arm==0{base=got}
     if base.catalog!=got.catalog||base.objects!=got.objects||!slices.Equal(base.runs,got.runs){t.Fatal("native index bytes changed",lane,rep,mode)}
     if !bytes.Equal(catalog[:4],[]byte("ZSC1")){t.Fatal("not a native index")}
     t.Logf("MA2271 row lane=%s rep=%d mode=%d tile=%d logical=%d objects=%d runs=%d cpu=%d wall=%d alloc=%d gc=%d reads=%d source_nanos=%d elided=%d probed=%d selected=%d gate_nanos=%d kernel_nanos=%d catalog=%x",lane,rep,mode,tile,logical,got.objects,len(got.runs),cpu,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,after.NumGC-before.NumGC,ma2262Reads.Load(),ma2262ReadNanos.Load(),ma2257Elided.Load(),ma2266ReadsProbed.Load(),ma2266ReadsSelected.Load(),ma2271GateTime.Load(),ma2271KernelTime.Load(),got.catalog)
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
