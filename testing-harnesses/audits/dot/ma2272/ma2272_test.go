//go:build linux

package main

import (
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

func ma2272CPU() int64 {
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
type ma2272Artifact struct{catalog [32]byte;runs [][32]byte;objects uint32}
func TestMA2272ActualSimilarityIndexBuild(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,lane:=range []string{"stable","rolling","same-body-distinct-manifests"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("release"))
   var pinned [32]byte
   var logical int64
   expected:=map[[32]byte]bool{}
   puts:=0
   write:=func(i,gen int){
    seed,size:=2272000+i+gen*128,4096+i%1024
    if lane=="same-body-distinct-manifests"{seed,size=2272000+i%16,4096+i%16}
    body:=b4Body(seed,size)
    _,e=s.PutObject("release",fmt.Sprintf("tree/%03d",i),body,"application/octet-stream",nil);mustOK(t,e)
    digest:=sha256.Sum256(body)
    if i==0{pinned=digest}
    expected[digest]=true
    logical+=int64(len(body));puts++
   }
   for i:=range 128{write(i,0)}
   if lane!="same-body-distinct-manifests"{
    for gen:=range 12{
     if lane=="rolling"{for i:=gen%4;i<128;i+=4{write(i,gen+1)}}
     entries,e:=s.captureSnapshotEntries("release","tree");mustOK(t,e)
     if len(entries)!=128{t.Fatal("wrong snapshot scope",gen,len(entries))}
     snapshot:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"release",Entries:entries}
     mustOK(t,s.publishSnapshot(snapshot))
    }
   }
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   var base ma2272Artifact
   for rep:=range 5{
    for arm:=range 2{
     mode:=(rep+arm)%2
     runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     start,wall:=ma2272CPU(),time.Now()
     report,snapshots,e:=s.authSimilarityFence();mustOK(t,e)
     report.Generation=22720000
     roots,e:=s.authSimilarityRoots(snapshots);mustOK(t,e)
     rootBefore:=roots.len()
     if mode==1{roots.compactExactManifestRoots()}
     rootAfter:=roots.len()
     if lane=="same-body-distinct-manifests"&&rootBefore!=128{t.Fatal("missing distinct manifest identities",rootBefore)}
     if lane!="same-body-distinct-manifests"&&rootBefore<=puts{t.Fatal("missing actual repeated snapshot roots",rootBefore,puts)}
     if mode==1&&rootAfter!=puts{t.Fatal("did not preserve all distinct manifest identities",rootAfter,puts)}
     report,e=s.writeAuthSimilarityStage(report,roots,nil,nil,false);mustOK(t,e)
     elapsed,cpu:=time.Since(wall),ma2272CPU()-start;runtime.ReadMemStats(&after)
     cat,e:=os.ReadFile(filepath.Join(report.Directory,"catalog.zsc"));mustOK(t,e)
     got:=ma2272Artifact{catalog:sha256.Sum256(cat),objects:report.Objects}
     for _,r:=range report.Runs{
      b,e:=os.ReadFile(filepath.Join(report.Directory,r.Name));mustOK(t,e)
      got.runs=append(got.runs,sha256.Sum256(b))
     }
     if int(got.objects)!=len(expected)||len(got.runs)==0{t.Fatal("missing distinct live or history content",got.objects,len(expected))}
     if rep==0&&arm==0{base=got}
     if got.catalog!=base.catalog||got.objects!=base.objects||!slices.Equal(got.runs,base.runs){t.Fatal("native catalog or run changed",lane,rep)}
     t.Logf("MA2272 row lane=%s rep=%d mode=%d logical=%d objects=%d runs=%d cpu=%d wall=%d alloc=%d roots_before=%d roots_after=%d catalog=%x",lane,rep,mode,logical,got.objects,len(got.runs),cpu,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,rootBefore,rootAfter,got.catalog)
     if rep==4&&arm==1{
      mustOK(t,s.publishAuthSimilarityStage(filepath.Base(report.Directory)))
      live,e:=s.readAuthSimilarityCurrent();mustOK(t,e)
      if live.Directory!=report.Directory{t.Fatal("native index activation changed")}
      _,data,e:=s.GetObject("release","tree/000");mustOK(t,e)
      if sha256.Sum256(data)!=pinned{t.Fatal("restored current object changed")}
     }else{mustOK(t,os.RemoveAll(report.Directory))}
    }
   }
   final,e:=s.buildAuthSimilarityStage();mustOK(t,e)
   if int(final.Objects)!=len(expected){t.Fatal("public full build changed content coverage",final.Objects,len(expected))}
   mustOK(t,s.publishAuthSimilarityStage(filepath.Base(final.Directory)))
  })
 }
}

func TestMA2272ExactRootEquality(t *testing.T){
 const id="11111111-1111-1111-1111-111111111111"
 const other="22222222-2222-2222-2222-222222222222"
 a:=sha256.Sum256([]byte("manifest metadata A"))
 b:=sha256.Sum256([]byte("manifest metadata B"))
 var roots authRoots
 roots.add(id,a);roots.add(id,a);roots.add(id,b);roots.add(other,a)
 roots.sort()
 roots.compactExactManifestRoots()
 if len(roots.refs)!=3||roots.uuid(0)!=id||roots.uuid(1)!=id||roots.uuid(2)!=other||roots.refs[0].sha!=a||roots.refs[1].sha!=b||roots.refs[2].sha!=a{
  t.Fatal("a distinct root identity collapsed")
 }
}
