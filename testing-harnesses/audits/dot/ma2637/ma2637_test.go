package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2637NativeReplicaPreservesNewerGeneration(t *testing.T){
 for _,mode:=range []string{"clean","metadata","restore","legacy_metadata"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86ReplPeers(t,4)
   bodies:=df86ReplObjects(t,p.src,6)
   old:=[]byte("original independent destination bytes")
   const k="replica/000"
   initial,e:=p.dst.store.PutObject("destination",k,old,"text/plain",nil);mustOK(t,e)
   host:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   var seen atomic.Bool
   var observed atomic.Uint64
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.Host!=host{return false}
    if mode=="legacy_metadata" && r.URL.Path==zeros3SyncInfoPath {
     rec:=httptest.NewRecorder();p.dst.ServeHTTP(rec,r)
     var d syncDiscoveryResponse
     if e:=json.Unmarshal(rec.Body.Bytes(),&d);e!=nil{t.Error(e);return false}
     d.CommitExpectedVersion,d.CommitExpectedPublication=false,false
     d.MaxBatchObjects=4
     writeSyncJSON(w,http.StatusOK,d)
     return true
    }
    if r.URL.Path!=nativeBatchCommit || seen.Swap(true) || mode=="clean" {return false}
    if mode=="metadata"||mode=="legacy_metadata" {
     next,e:=p.dst.store.PutObject("destination",k,old,"text/plain",map[string]string{"writer":"independent"})
     if e!=nil {t.Error(e);return false}
     if next.etag!=initial.etag || next.manifestUUID==initial.manifestUUID {t.Error("wrong metadata control")}
     observed.Store(next.seq)
     return false
    }
    if _,e:=p.dst.store.PutObject("destination",k,[]byte("temporary distinct bytes"),"text/plain",nil);e!=nil{t.Error(e);return false}
    h,_,e:=p.dst.store.ListVersions("destination",k);if e!=nil{t.Error(e);return false}
    for _,v:=range h{
     if v.manifestUUID!=initial.manifestUUID{continue}
     restore,_,e:=p.dst.store.RestoreObjectVersion("destination",k,v.versionID);if e!=nil{t.Error(e);return false}
     if restore.etag!=initial.etag||restore.manifestUUID!=initial.manifestUUID||restore.seq==initial.seq {t.Error("wrong restore control")}
     observed.Store(restore.seq)
     return false
    }
    t.Error("missing expected original archived version")
    return false
   }
   res,e:=replicateNamespace(p.cfg);mustOK(t,e)
   current,got,e:=p.dst.store.GetObject("destination",k);mustOK(t,e)
   for sk,data:=range bodies{
    dk:="replica/"+strings.TrimPrefix(sk,"objects/")
    if dk==k{continue}
    _,b,e:=p.dst.store.GetObject("destination",dk);mustOK(t,e)
    if !bytes.Equal(data,b){t.Fatal("unrelated output differs",dk)}
   }
   t.Logf("MA2637 lane=%s held=%t initial=%d intervening=%d final=%d result=%d failed=%d",mode,seen.Load(),initial.seq,observed.Load(),current.seq,res.Replicated,res.Failed)
   if !seen.Load(){t.Fatal("native commit fixture not exercised")}
   if mode=="clean"||mode=="legacy_metadata"{
    if !bytes.Equal(got,bodies["objects/000"])||!res.OK()||res.Replicated!=6 {t.Fatalf("control changed: %+v",res)}
    return
   }
   if observed.Load()==0||current.seq!=observed.Load()||!bytes.Equal(got,old)||res.Failed!=1||res.Replicated!=5{
    t.Errorf("native replica superseded a generation with the same ETag: %+v",res)
   }
  })
 }
}
