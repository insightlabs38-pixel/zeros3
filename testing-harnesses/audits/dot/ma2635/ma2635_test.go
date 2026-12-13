package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2635ReadOnlyNamespaceRecovery(t *testing.T) {
 for _,mode:=range []string{"before_delivery","changed_item_shape","misnamed_one_item","no_delivery_with_exact_old_state"}{
  t.Run(mode,func(t *testing.T) {
   p:=newDF86ReplPeers(t,4)
   bodies:=df86ReplObjects(t,p.src,6)
   host:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   const key="replica/000"
   var before uint64
   if mode=="no_delivery_with_exact_old_state"{
    v,e:=p.dst.store.PutObject("destination",key,bodies["objects/000"],"text/plain",map[string]string{"n":"0"});mustOK(t,e);before=v.seq
   }
   var seen atomic.Bool
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.Host!=host || r.URL.Path!=nativeBatchCommit || seen.Swap(true){return false}
    if mode=="changed_item_shape" || mode=="misnamed_one_item" {
     raw:=httptest.NewRecorder()
     p.dst.ServeHTTP(raw,r)
     if raw.Code!=http.StatusOK { t.Error("intended batch did not publish",raw.Code) }
     if mode=="misnamed_one_item" {
      var reply nativeBatchEnvelope[nativeBatchItem]
      if e:=json.Unmarshal(raw.Body.Bytes(),&reply); e!=nil || len(reply.Items)!=4 { t.Error("expected four native replies",e);return true }
      var first syncCommitResponse
      if e:=json.Unmarshal(reply.Items[0].Body,&first); e!=nil {t.Error(e);return true}
      first.Key="misnamed acknowledgement"
      reply.Items[0].Body,_=json.Marshal(first)
      writeSyncJSON(w,http.StatusOK,reply)
     } else {
      writeSyncJSON(w,http.StatusOK,nativeBatchEnvelope[nativeBatchItem]{Version:nativeBatchVersion})
     }
     return true
    }
    if mode=="before_delivery"{
     writeSyncError(w,http.StatusInternalServerError,"InternalError","not dispatched in this fixture")
     return true
    }
    panic(http.ErrAbortHandler)
   }
   res,e:=replicateNamespace(p.cfg);mustOK(t,e)
   if !seen.Load()||p.count("destination "+zeros3SyncCommitPath)!=0 { t.Fatalf("unexpected fallback %+v",res) }
   t.Logf("MA2635 mode=%s replicated=%d failed=%d point_posts=%d",mode,res.Replicated,res.Failed,p.count("destination "+zeros3SyncCommitPath))
   if mode=="changed_item_shape" || mode=="misnamed_one_item" {
    if !res.OK()||res.Replicated!=6 {t.Fatalf("%+v",res)}
    df86CheckReplica(t,p.dst,bodies)
    if hist,_,err:=p.dst.store.ListVersions("destination",key);err!=nil||len(hist)!=0{t.Fatal("unusable reply created a duplicate",err)}
    return
   }
   if res.Replicated!=2||res.Failed!=4 {t.Fatalf("%+v",res)}
   for _,bad:=range res.Failures{if !errors.Is(bad.Err,errNativeReplicaOutcomeUnknown){t.Fatalf("%+v",bad)}}
   for k,expected:=range bodies{
    dst:="replica/"+strings.TrimPrefix(k,"objects/")
    v,body,e:=p.dst.store.GetObject("destination",dst)
    switch {
    case dst==key && before!=0:
     if e!=nil||v.seq!=before||!bytes.Equal(body,expected){t.Fatalf("existing exact state changed: %v",e)}
    case dst=="replica/004"||dst=="replica/005":
     if e!=nil||!bytes.Equal(body,expected){t.Fatalf("unrelated next window lost: %v",e)}
    default:
     if !errors.Is(e,errNoSuchKey){t.Fatalf("undispatched write %s: %v",dst,e)}
    }
   }
  })
 }
}
