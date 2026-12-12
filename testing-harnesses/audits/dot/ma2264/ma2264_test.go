//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2264CPU() int64{
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
type ma2264Artifact struct { catalog [32]byte; runs [][32]byte; objects uint32 }
func TestMA2264ActualSimilarityIndexBuild(t *testing.T){
 g1CDCSpecific(t,"layout")
 ma2248Direct.Store(true)
 defer ma2248Direct.Store(false)
 for _,lane:=range []string{"stable-snapshots","no-snapshots"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("release"))
   var pinned [32]byte
   var logical int64
   for i:=range 256{
    body:=b4Body(2264000+i,4096+i%1024)
    key:=fmt.Sprintf("tree/%03d",i)
    _,e=s.PutObject("release",key,body,"application/octet-stream",nil);mustOK(t,e)
    if i==0{pinned=sha256.Sum256(body)}
    logical+=int64(len(body))
   }
   if lane=="stable-snapshots"{
    for i:=range 24{
     entries,e:=s.captureSnapshotEntries("release","tree");mustOK(t,e)
     if len(entries)!=256{t.Fatal("wrong native snapshot scope",i,len(entries))}
     snapshot:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"release",Entries:entries}
     mustOK(t,s.publishSnapshot(snapshot))
    }
   }
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   var base ma2264Artifact
   for rep:=range 5{
    for arm:=range 2{
     mode:=(rep+arm)%2
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     start:=ma2264CPU();wall:=time.Now()
     report,snapshots,e:=s.authSimilarityFence();mustOK(t,e)
     // Normal stage paths fill this with UnixNano. Pin only that field for
     // exact artifact comparison (state fencing and root walk still actual).
     report.Generation=22640000
     roots,e:=s.authSimilarityRoots(snapshots);mustOK(t,e)
     rootBefore:=roots.len()
     if mode==1{roots.ma2264CompactEqual()}
     rootAfter:=roots.len()
     if lane=="stable-snapshots"&&rootBefore!=6400{t.Fatal("missing repeated native roots",rootBefore)}
     if lane=="no-snapshots"&&rootBefore!=256{t.Fatal("expected exact distinct roots",rootBefore)}
     if mode==1&&rootAfter!=256{t.Fatal("root identity compaction did not preserve the 256 unique roots",rootAfter)}

     report,e=s.writeAuthSimilarityStage(report,roots,nil,nil,false);mustOK(t,e)
     elapsed,cpu:=time.Since(wall),ma2264CPU()-start
     runtime.ReadMemStats(&after)
     catalog,e:=os.ReadFile(filepath.Join(report.Directory,"catalog.zsc"));mustOK(t,e)
     got:=ma2264Artifact{catalog:sha256.Sum256(catalog),objects:report.Objects}
     for _,r:=range report.Runs{d,e:=os.ReadFile(filepath.Join(report.Directory,r.Name));mustOK(t,e);got.runs=append(got.runs,sha256.Sum256(d))}
     if got.objects!=256||len(got.runs)==0{t.Fatal("did not index every distinct live object",got.objects,len(got.runs))}
     if rep==0&&arm==0{base=got}
     if base.catalog!=got.catalog||base.objects!=got.objects||!slices.Equal(base.runs,got.runs){t.Fatal("native index bytes changed",lane,rep,mode)}
     if !bytes.Equal(catalog[:4],[]byte("ZSC1")){t.Fatal("not a native index")}
     t.Logf("MA2264 row lane=%s rep=%d mode=%d logical=%d objects=%d runs=%d cpu=%d wall=%d alloc=%d roots_before=%d roots_after=%d catalog=%x",lane,rep,mode,logical,got.objects,len(got.runs),cpu,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,rootBefore,rootAfter,got.catalog)
     if rep==4&&arm==1{
      name:=filepath.Base(report.Directory)
      mustOK(t,s.publishAuthSimilarityStage(name))
      active,e:=s.readAuthSimilarityCurrent();mustOK(t,e)
      if active.Directory!=report.Directory{t.Fatal("native metadata activation changed")}
      _,restored,e:=s.GetObject("release","tree/000");mustOK(t,e)
      if sha256.Sum256(restored)!=pinned{t.Fatal("native current body changed")}
     }else{mustOK(t,os.RemoveAll(report.Directory))}
    }
   }
  })
 }
}
