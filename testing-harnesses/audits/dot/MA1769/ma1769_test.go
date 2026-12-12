package main

import(
 "bytes"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1769WideNativeManifestHoldout(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old;ma1768View=false}()
 source,e:=os.ReadFile("../tmp/ssa.tar");mustOK(t,e)
 for _,modern:=range []bool{false,true}{
  t.Run(fmt.Sprint(modern),func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   s.writeBinaryManifests=true;s.writeCompactManifests=modern
   mustOK(t,s.CreateBucket("b"))
   type record struct{id string; sha [32]byte}
   recs:=make([]record,0,32)
   revisions:=bytes.Clone(source)
   for i:=0;i<32;i++{
    at:=577+i*389271%(len(revisions)-1024)
    copy(revisions[at:],fmt.Sprintf("deterministic revision %d",i))
    name:=fmt.Sprintf("cohort-%02d.tar",i)
    _,e:=s.PutObject("b",name,revisions,"application/x-tar",nil);mustOK(t,e)
    v,e:=s.lookupObject("b",name);mustOK(t,e)
    recs=append(recs,record{v.manifestUUID,v.manifestSHA256})
   }
   data,inline,e:=s.loadManifestBytesV(recs[0].id,recs[0].sha,nil);mustOK(t,e)
   _,rows,e:=decodeBinaryManifestRows(data,false);mustOK(t,e)
   if inline||len(rows)/manifestBinChunk<64{t.Fatal("fixture did not exercise wide loose native rows")}
   ma1768View=false
   want,e:=s.computeStats(statsScope{});mustOK(t,e)
   for _,r:=range recs{
    a,b:=s.ma1768AnalyzeManifest(r.id,r.sha,nil,false),s.ma1768AnalyzeManifest(r.id,r.sha,nil,true)
    if !a.loaded||!a.ok||a.sha!=b.sha||a.ok!=b.ok||a.total!=b.total||a.objSHA!=b.objSHA||a.chunkCount()!=b.chunkCount(){t.Fatal("manifest verdict differs")}
    for j:=range a.chunkCount(){
     da,na:=a.ma1768Chunk(j)
     db,nb:=b.ma1768Chunk(j)
     if da!=db||na!=nb{t.Fatal("exact manifest row differs")}
    }
   }
   for _,lane:=range []string{"analyze","stats"}{
    for pair:=range 9{for step:=range 2{
     arm:=(pair+step)%2
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);at:=time.Now()
     if lane=="analyze"{
      for _,r:=range recs{
       v:=s.ma1768AnalyzeManifest(r.id,r.sha,nil,arm==1)
       if !v.ok||!v.loaded{t.Fatal("expected valid native manifest after reread")}
      }
     }else{
      ma1768View=arm==1
      got,e:=s.computeStats(statsScope{});mustOK(t,e)
      if !reflect.DeepEqual(got,want){t.Fatal("whole native report differs")}
     }
     ns:=time.Since(at).Nanoseconds();runtime.ReadMemStats(&b)
     t.Logf("MA1769 row compact=%v lane=%s pair=%d arm=%d ns=%d alloc=%d allocations=%d objects=%d refs=%d first_manifest_bytes=%d first_manifest_capacity=%d first_rows=%d",modern,lane,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(recs),want.LogicalChunkReferenceCount,len(data),cap(data),len(rows)/manifestBinChunk)
    }}
   }
  })
 }
}
