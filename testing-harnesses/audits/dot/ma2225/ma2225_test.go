//go:build linux

package main

import(
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2225PersistedMetadataExclusionHoldout(t *testing.T) {
 g1CDCSpecific(t,"layout")
 defer ma2220Lookup.Store(false)
 defer func(){ma2220Trace,ma2220Metadata=nil,nil}()
 for _,lane:=range []string{"inline","files"} {
  t.Run(lane,func(t *testing.T){
   old:=smallObjectSegments
   smallObjectSegments=lane=="inline"
   defer func(){smallObjectSegments=old}()
   df21Resident(t,16)
   r:=newDF22Remote(t)
   var dir string
   if lane=="files"{
    dir,_=df22Store(t,48,1_270_000)
   }else{
    dir=t.TempDir()
    s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    for j:=range 64{
     key:=fmt.Sprintf("cold-%03d",j)
     for v:=range 2 {_,e=s.PutObject("b",key,b5Text(uint64(1000+10*j+v),200<<10),"application/octet-stream",nil);mustOK(t,e)}
    }
    mustOK(t,s.Close())
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    b5Repack(t,dir,repackOptions{Tier:"cold",TargetBytes:4<<20})
   }
   mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   s.locMergeWait()
   stats:=s.LocatorStats()
   if stats.Runs==0{t.Fatal("expected actual persisted locator levels",stats)}
   t.Logf("MA2225 locator lane=%s runs=%d resident=%d",lane,stats.Runs,stats.ResidentRecords)
   opt:=DefaultRemoteOffloadOptions()
   var base RemoteOffloadReport
   var packs,meta []string
   for rep:=range 9 {
    for i:=range 2{
     mode:=(i+rep)%2
     ma2220Lookup.Store(mode!=0)
     ma2220Trace,ma2220Metadata=[]string{},[]string{}
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     now:=time.Now()
     got,e:=s.remoteOffload(opt);mustOK(t,e)
     wall:=time.Since(now)
     runtime.ReadMemStats(&b)
     if rep==0&&i==0{base,packs,meta=got,slices.Clone(ma2220Trace),slices.Clone(ma2220Metadata)}
     if got!=base||!slices.Equal(packs,ma2220Trace)||!slices.Equal(meta,ma2220Metadata){t.Fatal("metadata exclusion or exact dry plan changed",lane,mode)}
     if got.Packs<1||lane=="inline"&&got.KeptMetadata<1{t.Fatal("missing real offload or inline exclusion",lane,got)}
     t.Logf("MA2225 row lane=%s rep=%d mode=%d packs=%d kept=%d alloc=%d wall=%d",lane,rep,mode,got.Packs,got.KeptMetadata,b.TotalAlloc-a.TotalAlloc,wall.Nanoseconds())
    }
   }
  })
 }
}
