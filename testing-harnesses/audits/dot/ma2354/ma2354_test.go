//go:build linux

package main

import (
 "fmt"
 "reflect"
 "runtime"
 "slices"
 "testing"
)

func TestMA2354MetadataPlanner(t *testing.T) {
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments
 defer func(){smallObjectSegments=old; ma2354MetaMode.Store(0); ma2349Capture.Store(false); ma2349LastPlan=nil}()
 for _, fixture:= range []string{"cold-versions","inline-metadata"} {
  t.Run(fixture,func(t *testing.T){
   smallObjectSegments = false
   dir,_:=df22Store(t,24,1_000_000)
   smallObjectSegments=fixture=="inline-metadata"
   if smallObjectSegments {
    h,e:=OpenStore(dir); mustOK(t,e)
    for i:=range 96{
     _,e=h.PutObject("b",fmt.Sprintf("inline-%03d",i),[]byte(fmt.Sprintf("inline value %03d",i)),"application/octet-stream",nil)
     mustOK(t,e)
    }
    h.sealSegments()
    mustOK(t,h.Close())
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   }
   b:=newDF22Remote(t);df22Init(t,dir,b,"ma2354")
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   opt:=DefaultRemoteOffloadOptions()
   rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !rr.OK(){t.Fatal("liveness precondition")}
   want:=map[string]bool{}
   for _,u:=range s.packUsagesLive(rr.liveSet()){if u.LiveManifestRecords>0{want[u.ID]=true}}
   if got:=ma2354ManifestPacks(s.packSnap(),rr.manTbl);!reflect.DeepEqual(got,want){t.Fatalf("metadata pack set differ: got %v want %v",got,want)}
   if smallObjectSegments && len(want)==0{t.Fatal("inline fixture must exercise retained metadata")}
   for _,limited:=range []bool{false,true}{
    opt.maxBytes=0
    if limited{opt.maxBytes=2<<20}
    ma2354MetaMode.Store(0);ma2349Capture.Store(true)
    base,e:=s.remoteOffload(opt);mustOK(t,e)
    if base.Packs==0||!base.DryRun{t.Fatal("empty baseline")}
    if smallObjectSegments && base.KeptMetadata==0{t.Fatal("inline metadata must be retained")}
    if limited&&base.PendingPacks==0{t.Fatal("budget never limited plan")}
    plan:=slices.Clone(ma2349LastPlan)
    for _,m:=range []int{1,2,3}{
     ma2354MetaMode.Store(uint32(m))
     got,e:=s.remoteOffload(opt);mustOK(t,e)
     if !reflect.DeepEqual(got,base)||!slices.Equal(plan,ma2349LastPlan){t.Fatalf("mode %d changed plan %+v %+v",m,base,got)}
    }
    ma2349Capture.Store(false)
    for rep:=range 7{
     for phase:=range 4{
      m:=(rep+phase)%4;ma2354MetaMode.Store(uint32(m))
      var a,b runtime.MemStats;runtime.ReadMemStats(&a)
      cpu:=df72CPU()
      for range 4 {got,e:=s.remoteOffload(opt);mustOK(t,e);if !reflect.DeepEqual(got,base){t.Fatal("timed decision changed")}}
      cpu=df72CPU()-cpu;runtime.ReadMemStats(&b)
      t.Logf("MA2354 row fixture=%s limited=%t packs=%d bundles=%d kept=%d pending=%d manifests=%d chunks=%d rep=%d mode=%d rounds=4 cpu=%d alloc=%d allocs=%d",fixture,limited,base.Packs,base.Bundles,base.KeptMetadata,base.PendingPacks,rr.manTbl.len(),rr.tbl.len(),rep,m,cpu,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
     }
    }
   }
   ma2354MetaMode.Store(3)
   opt.maxBytes=0;opt.Apply=true
   got,e:=s.remoteOffload(opt);mustOK(t,e)
   if got.Packs==0||got.VerifyBytes!=got.ObjectBytes||got.StubBytes<=0{t.Fatalf("candidate apply was not exercised: %+v",got)}
   if smallObjectSegments{entry,sm,e:=s.headServed("b","inline-095");mustOK(t,e);if entry.size!=int64(len("inline value 095"))||sm==nil{t.Fatal("inline metadata unavailable after offload")}}
   if v,e:=s.Verify(false);e!=nil||!v.OK(){t.Fatalf("verify after apply: %v %v",v.OK(),e)}
  })
 }
}
