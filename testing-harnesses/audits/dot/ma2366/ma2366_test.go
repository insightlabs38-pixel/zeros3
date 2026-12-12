//go:build linux

package main

import (
 "fmt"
 "reflect"
 "runtime"
 "slices"
 "testing"
)

func TestMA2366SparseOffloadOnPersistedLocator(t *testing.T) {
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;df21Resident(t,0)
 defer func(){smallObjectSegments=old;ma2354MetaMode.Store(0);ma2349Capture.Store(false);ma2349LastPlan=nil}()
 for _,persist:=range []bool{false,true}{
  if persist {locResidentRecords=4096}
  t.Run(fmt.Sprintf("runs-%t",persist),func(t *testing.T){
   smallObjectSegments=false
   dir:=t.TempDir()
   inv:=df18Fixture(t,dir,df18Spec{Records:65536,PackRecords:1024,DupPermille:60,Seed:2366})
   s:=df21Open(t,dir)
   existing:=map[string]bool{}
   for _,p:=range s.packSnap().packs {existing[p.id]=true}
   mustOK(t,s.CreateBucket("b"))
   cur:=map[string][]byte{}
   for i:=range 24{
    key:=fmt.Sprintf("active-%02d",i/4);body:=p1cBody(2366+i, (768<<10)+8*i)
    _,e:=s.PutObject("b",key,body,"application/octet-stream",nil);mustOK(t,e)
    cur[key]=body
   }
   s.sealSegments();mustOK(t,s.Close())
   smallObjectSegments=true
   s=df21Open(t,dir)
   for i:=range 64{
    key:=fmt.Sprintf("inline-%02d",i);body:=[]byte(fmt.Sprintf("inline-live-%02d",i))
    _,e:=s.PutObject("b",key,body,"application/x-ma2366",nil);mustOK(t,e)
    cur[key]=body
   }
   s.sealSegments()
   var ids []string
   for _,p:=range s.packSnap().packs{if !p.open&&!existing[p.id]{ids=append(ids,p.id)}}
   mustOK(t,s.Close())
   if len(ids)<4{t.Fatal("no separate live data/inline pack groups")}
   m,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,IDs:ids,Apply:true});mustOK(t,e)
   if m.PacksMoved<4{t.Fatal("cold packs not exercised")}
   backend:=newDF22Remote(t);df22Init(t,dir,backend,"ma2366")
   ss:=df21Open(t,dir);defer ss.Close()
   stats:=ss.LocatorStats()
   if (stats.Runs>0)!=persist{t.Fatalf("locator did not enter requested mode: %+v",stats)}
   rr,e:=ss.reachabilityScan(false,nil);mustOK(t,e)
   if !rr.OK()||rr.manTbl.len()==0||rr.manTbl.len()>128{t.Fatalf("manifest scan not valid/sparse: %v count %d",rr.OK(),rr.manTbl.len())}
   o:=DefaultRemoteOffloadOptions()
   ma2354MetaMode.Store(1);ma2349Capture.Store(true)
   base,e:=ss.remoteOffload(o);mustOK(t,e)
   if base.Packs<4||base.KeptMetadata<1{t.Fatalf("cold packs or live inline metadata absent: %+v",base)}
   plan:=slices.Clone(ma2349LastPlan)
   ma2354MetaMode.Store(3)
   got,e:=ss.remoteOffload(o);mustOK(t,e)
   if !reflect.DeepEqual(got,base)||!slices.Equal(ma2349LastPlan,plan){t.Fatal("sparse optimization changed eligibility/plan")}
   ma2349Capture.Store(false)
   t.Logf("MA2366 inventory=%s hot=%d cold=%d manifests=%d runs=%d retained=%d",inv,len(existing),m.PacksMoved,rr.manTbl.len(),stats.Runs,base.KeptMetadata)
   for rep:=range 7{
    for offset:=range 2{
     arm:=(rep+offset)%2;ma2354MetaMode.Store([]uint32{1,3}[arm])
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     t0:=df72CPU()
     for range 4{got,e:=ss.remoteOffload(o);mustOK(t,e);if !reflect.DeepEqual(got,base){t.Fatal("timed plan changed")}}
     cpu:=df72CPU()-t0;runtime.ReadMemStats(&b)
     t.Logf("MA2366 row persisted=%t rep=%d mode=%d rounds=4 cpu=%d alloc=%d allocs=%d",persist,rep,arm,cpu,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
   ma2354MetaMode.Store(3);o.Apply=true
   out,e:=ss.remoteOffload(o);mustOK(t,e)
   if out.Packs!=base.Packs||out.KeptMetadata!=base.KeptMetadata||out.VerifyBytes!=out.ObjectBytes{t.Fatalf("applied plan differs: %+v %+v",base,out)}
   df22ReadAll(t,ss,cur)
  })
 }
}
