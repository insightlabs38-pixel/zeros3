//go:build linux

package main

import(
 "fmt"
 "testing"
 "maps"
)

func TestMA2228SparsePersistedMetadataGuard(t *testing.T) {
 g1CDCSpecific(t,"layout")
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
    for j:=range 24{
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
   rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !rr.OK(){t.Fatal("known live fixture was not reachable")}
   lv:=rr.liveSet()
   view:=s.packSnap()
   if !remoteOffloadProbeManifests(view,lv){t.Fatal("native fixture did not exercise sparse guard",lv.manifests.len(),stats.RunRows)}
   want:=map[string]bool{}
   for _,u:=range packUsagesForState(view,lv){if u.LiveManifestRecords>0{want[u.ID]=true}}
   if got:=remoteOffloadMetadataPacks(view,lv);!maps.Equal(got,want){t.Fatal("exact manifest pack map changed",got,want)}
   opt:=DefaultRemoteOffloadOptions()
   report,e:=s.remoteOffload(opt);mustOK(t,e)
   if report.Packs==0||report.KeptMetadata!=len(want){t.Fatal("protected pack in real dry plan",report,want)}
   dense:=&liveSet{manifests:newDigestTable(stats.RunRows)}
   for i:=range stats.RunRows{dense.manifests.put(df18Digest(i),0)}
   if remoteOffloadProbeManifests(view,dense){t.Fatal("dense guard did not choose original traversal")}
   opt.Apply=true
   applied,e:=s.remoteOffload(opt);mustOK(t,e)
   if applied.Packs!=report.Packs||applied.KeptMetadata!=report.KeptMetadata||applied.ObjectBytes==0||applied.VerifyBytes!=applied.ObjectBytes{t.Fatal("actual verified offload disagreed with dry plan",report,applied)}
   for _,p:=range s.packSnap().packs {
    if want[p.id]&&remoteBodyAt(p.path)!=nil{t.Fatal("live inline manifest pack was offloaded")}
   }
   t.Logf("MA2228 preserved lane=%s kept=%d packs=%d manifests=%d persisted_rows=%d",lane,len(want),report.Packs,lv.manifests.len(),stats.RunRows)
  })
 }
}
