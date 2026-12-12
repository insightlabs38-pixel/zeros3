package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "testing"
 "time"
)
func TestMA1722FusedTierAndOffloadPreview(t *testing.T){
 old:=smallObjectSegments
 defer func(){smallObjectSegments=old}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID","locally-scoped-fixture")
 t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY","not-a-real-secret")
 for _,packedMeta:=range []bool{false,true}{
  t.Run(fmt.Sprintf("packed-meta-%v",packedMeta),func(t *testing.T){
   smallObjectSegments=packedMeta
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   const n=129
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
   polset,e:=tierPolicySet(dir,tierPolicyRule{Scope:"current",Bucket:"b",Tier:"cold"});mustOK(t,e)
   if polset.Action==""{t.Fatal("policy was not saved")}
   s,e=OpenStore(dir);mustOK(t,e)
   ref,e:=s.computeReachability(false);mustOK(t,e)
   if !ref.OK(){t.Fatal("source proof invalid")}
   expectedMetadata:=0
   for _,u:=range s.packUsages(ref.live()){if u.tier==tierCold&&u.LiveManifestRecords>0{expectedMetadata++}}
   opt:=DefaultRemoteOffloadOptions()
   want,e:=s.remoteOffload(opt);mustOK(t,e)
   if want.KeptMetadata!=expectedMetadata||!want.DryRun||want.Remote.Gets!=0||want.Remote.Puts!=0||(packedMeta&&want.KeptMetadata==0)||(!packedMeta&&want.Packs==0){
    t.Fatal("cold plan control not exercised",want.DryRun,want.Packs,want.KeptMetadata)
   }
   policy,e:=loadTierPolicy(dir);mustOK(t,e)
   tg:=&tierTargets{want:map[string]chunkWant{}}
   rr,e:=s.computeReachabilityObserved(false,tg.observer(policy.resolver()));mustOK(t,e)
   opts:=rebalanceOptions{TargetBytes:1<<20,Offload:true}
   placement,e:=s.rebalance(rr,tg,opts);mustOK(t,e)
   placement.PolicyRules=len(policy.rules)
   placement.Offload=&want
   mustOK(t,s.Close())
   got,e:=tierRebalance(dir,opts);mustOK(t,e)
   if !reflect.DeepEqual(placement,got){t.Fatalf("actual tier preview differs: want %+v got %+v",placement,got)}
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   h,signer:=newTestServerAndSignerFor(t,s)
   for range 3 {
     uri:=fmt.Sprintf("/b/key-%06d",n-1)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     r:=httptest.NewRecorder();h.ServeHTTP(r,q)
     if r.Code!=200||!bytes.Equal(r.Body.Bytes(),data(n-1)){t.Fatal("signed local read differs",r.Code)}
   }
   t.Logf("MA1722 exact: packed=%v metadata=%d candidates=%d signed=3",packedMeta,want.KeptMetadata,want.Packs)
  })
 }
}
