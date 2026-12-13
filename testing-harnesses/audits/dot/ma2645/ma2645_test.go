package main

import(
 "bytes"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2645ProjectedDestinationAvoidsEnvelopeSplit(t *testing.T){
 const n=200
 block:=genRandomBytes(260000,1<<20)
 large:=bytes.Repeat(block,65)
 for _,mode:=range []string{"legacy","projected"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86ReplPeers(t,n)
   _,e:=p.dst.store.PutObject("destination","seed",large,"application/octet-stream",nil);mustOK(t,e)
   want:=make(map[string][]byte,n)
   for i:=range n {
    rel:=fmt.Sprintf("%03d",i); key:="replica/"+rel
    b:=[]byte(fmt.Sprintf("tiny replacement %03d",i));want[key]=b
    _,e:=p.src.store.PutObject("source","objects/"+rel,b,"application/octet-stream",nil);mustOK(t,e)
    _,_,e=p.dst.store.CopyObject(CopyObjectRequest{SrcBucket:"destination",SrcKey:"seed",DstBucket:"destination",DstKey:key});mustOK(t,e)
   }
   host:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   var calls,oversized,wire atomic.Int64
   p.mu.Lock()
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.Host!=host{return false}
    switch r.URL.Path {
    case zeros3SyncInfoPath:
     if mode!="legacy"{return false}
     rec:=httptest.NewRecorder();p.dst.ServeHTTP(rec,r)
     var inf syncDiscoveryResponse
     if e:=json.Unmarshal(rec.Body.Bytes(),&inf);e!=nil{t.Error(e);return false}
     inf.NativeIdentityBatch=false; inf.MaxBatchObjects=n
     writeSyncJSON(w,http.StatusOK,inf);return true
    case nativeBatchDescribe:
     rcv:=httptest.NewRecorder()
     p.dst.ServeHTTP(rcv,r)
     calls.Add(1);wire.Add(int64(rcv.Body.Len()))
     if rcv.Code==http.StatusRequestEntityTooLarge{oversized.Add(1)}
     for k,v:=range rcv.Header(){w.Header()[k]=v}
     w.WriteHeader(rcv.Code);_,_=w.Write(rcv.Body.Bytes())
     return true
    }
    return false
   }
   p.mu.Unlock()
   got,e:=replicateNamespace(p.cfg);mustOK(t,e)
   commits:=p.count("destination "+nativeBatchCommit)
   points:=p.count("destination "+zeros3SyncCommitPath)
   t.Logf("MA2645 mode=%s described=%d oversized=%d destination_wire=%d commits=%d point=%d result=%d",
    mode,calls.Load(),oversized.Load(),wire.Load(),commits,points,got.Replicated)
   if !got.OK()||got.Replicated!=n||points!=0 {t.Fatalf("incorrect native result %+v",got)}
   if mode=="projected"&&(calls.Load()!=1||oversized.Load()!=0||commits!=1) {t.Fatal("projection did not fit in one native batch")}
   if mode=="legacy"&&(oversized.Load()==0||calls.Load()<3||commits<2) {t.Fatal("full descriptor control did not exceed the actual cap")}
   for key,b:=range want{
    _,body,e:=p.dst.store.GetObject("destination",key);mustOK(t,e)
    versions,_,e:=p.dst.store.ListVersions("destination",key);mustOK(t,e)
    if !bytes.Equal(b,body)||len(versions)!=1{t.Fatal("different body or version count",key)}
   }
  })
 }
}
