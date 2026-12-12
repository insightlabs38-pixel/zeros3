package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func lr563CPU(t *testing.T)int64{
 var r syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&r))
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestLR563ColdPlacementAndOffloadObservation(t *testing.T){
 old:=smallObjectSegments
 defer func(){smallObjectSegments=old}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,packedMeta:=range []bool{false,true}{
  t.Run(fmt.Sprintf("packed-meta-%v",packedMeta),func(t *testing.T){
   smallObjectSegments=packedMeta
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   const n=3072
   data:=func(i int)[]byte{return []byte(fmt.Sprintf("cold local cohort object %06d",i))}
   for i:=range n{
    _,e=s.PutObject("b",fmt.Sprintf("key-%06d",i),data(i),"application/octet-stream",nil);mustOK(t,e)
   }
   s.sealSegments()
   if !packedMeta{
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e);if !rr.OK(){t.Fatal("bad input")}
    _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierCold,TargetBytes:128<<10,MinBytes:1,PackSmall:true});mustOK(t,e)
   }
   mustOK(t,s.Close())
   if packedMeta{
    r,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    if r.PacksMoved==0{t.Fatal("expected cold metadata packs")}
   }
   mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:"http://127.0.0.1:9",Bucket:"scratch-local",Prefix:"dry-plan",Region:"us-east-1"}))
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   opt:=DefaultRemoteOffloadOptions()
   type plans struct{Placement RebalanceResult;Offload RemoteOffloadReport}
   rs:=tierResolver{}
   rs.rules[scopeCurrent]=[]resolvedRule{{bucket:"b",prefix:"",rank:[2]int{2,0},t:tierCold}}
   plan:=func(shared bool)(plans,error){
    var r plans
    st:=s.packSnap()
    owners:=map[int32]map[string]struct{}{}
    tg:=&tierTargets{want:map[string]chunkWant{}}
    ob:=tg.observer(rs)
    if shared{
     off:=auditOffloadObserver(st,owners)
     tier:=ob
     ob=func(scope rootScope,b,k string,refs []chunkRef){tier(scope,b,k,refs);off(scope,b,k,refs)}
    }
    rr,e:=s.computeReachabilityObserved(false,ob);if e!=nil{return r,e}
    r.Placement,e=s.rebalance(rr,tg,rebalanceOptions{TargetBytes:1<<20})
    if e!=nil{return r,e}
    var v *auditOffloadView
    if shared{
     if st!=s.packSnap(){t.Fatal("pack snapshot drifted before second report")}
     v=&auditOffloadView{st:st,rr:rr,owners:owners}
    }
    r.Offload,e=s.auditRemoteOffload(opt,v)
    return r,e
   }
   want,e:=plan(false);mustOK(t,e)
   summary:=want.Offload
   if !want.Placement.LiveSetOK||!summary.DryRun||summary.Remote.Gets!=0||summary.Remote.Puts!=0||(packedMeta&&summary.KeptMetadata==0)||(!packedMeta&&summary.Packs==0){
    t.Fatal("cold plan control not exercised")
   }
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=lr563CPU(t),time.Now()
     got,e:=plan(arm==1)
     ns,elapsed:=lr563CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e);if !reflect.DeepEqual(want,got){t.Fatal("exact dry offload plan changed")}
     uri:=fmt.Sprintf("/b/key-%06d",n-1)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     r:=httptest.NewRecorder();h.ServeHTTP(r,q)
     if r.Code!=200||!bytes.Equal(r.Body.Bytes(),data(n-1)){t.Fatal("signed local read differs",r.Code)}
     t.Logf("LR563 row meta=%v pair=%d arm=%d candidates=%d kept=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",packedMeta,pair,arm,got.Offload.Packs,got.Offload.KeptMetadata,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed)
    }
   }
  })
 }
}
