package main

import (
 "bytes"
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
)

func TestMA2644InitialProjectionNeverEntersReplyRecovery(t *testing.T){
 data,e:=os.ReadFile(os.Getenv("MA2644_ARCHIVE"));mustOK(t,e)
 for _,mode:=range []string{"modern","legacy"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86ReplPeers(t,4)
   for _,k:=range []string{"000","001"}{
    _,e:=p.src.store.PutObject("source","objects/"+k,data,"application/octet-stream",map[string]string{"meta":"source"});mustOK(t,e)
    _,e=p.dst.store.PutObject("destination","replica/"+k,data,"application/octet-stream",nil);mustOK(t,e)
   }
   host:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   var lost atomic.Bool
   var mu sync.Mutex
   var before,after int
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.Host!=host{return false}
    switch r.URL.Path {
    case zeros3SyncInfoPath:
     if mode!="legacy"{return false}
     rec:=httptest.NewRecorder();p.dst.ServeHTTP(rec,r)
     var info syncDiscoveryResponse
     if e:=json.Unmarshal(rec.Body.Bytes(),&info);e!=nil{t.Error(e);return false}
     if !info.NativeIdentityBatch{t.Error("candidate did not advertise projection")}
     info.NativeIdentityBatch=false;info.MaxBatchObjects=4
     writeSyncJSON(w,http.StatusOK,info);return true
    case nativeBatchCommit:
     if lost.Swap(true){return false}
     ack:=httptest.NewRecorder();p.dst.ServeHTTP(ack,r)
     if ack.Code!=http.StatusOK{t.Error("native batch did not execute",ack.Code)}
     panic(http.ErrAbortHandler)
    case nativeBatchDescribe:
     reqBytes,e:=io.ReadAll(r.Body)
     if e!=nil{t.Error(e);return false}
     desc,e:=decodeNativeBatch[nativeBatchObject](reqBytes,maxNativeBatchObjects)
     if e!=nil{t.Error(e);return false}
     recover:=lost.Load()
     for _,entry:=range desc{
      if entry.IdentityOnly!=(mode=="modern"&&!recover){t.Error("projection in wrong phase",mode,recover)}
     }
     r.Body=io.NopCloser(bytes.NewReader(reqBytes))
     reply:=httptest.NewRecorder();p.dst.ServeHTTP(reply,r)
     mu.Lock()
     if recover{after+=reply.Body.Len()}else{before+=reply.Body.Len()}
     mu.Unlock()
     for k,v:=range reply.Header(){w.Header()[k]=v}
     w.WriteHeader(reply.Code);_,_=w.Write(reply.Body.Bytes());return true
    }
    return false
   }
   result,e:=replicateNamespace(p.cfg);mustOK(t,e)
   if !lost.Load()||!result.OK()||result.Replicated!=2||p.count("destination "+zeros3SyncCommitPath)!=0{
    t.Fatalf("lost reply was not correctly settled: %+v",result)
   }
   for _,k:=range []string{"000","001"}{
    _,got,e:=p.dst.store.GetObject("destination","replica/"+k);mustOK(t,e)
    hist,_,e:=p.dst.store.ListVersions("destination","replica/"+k);mustOK(t,e)
    if !bytes.Equal(got,data)||len(hist)!=1{t.Fatal("wrong bytes or duplicate publication",k)}
   }
   mu.Lock();defer mu.Unlock()
   if before==0||after<10000||mode=="modern"&&before*4>=after||mode=="legacy"&&before<after/2{
    t.Fatalf("not the intended descriptor widths: %d, %d",before,after)
   }
   t.Logf("MA2644 mode=%s initial_wire=%d recovery_wire=%d fully_settled=%d",mode,before,after,result.Replicated)
  })
 }
}
