package main

import (
 "bytes"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)
func TestMA2646DescriptorPrefixHintFitsActualEnvelope(t *testing.T){
 const n=420;const width=200
 block:=genRandomBytes(260000,1<<20)
 large:=bytes.Repeat(block,65)
 for _,mode:=range []string{"no_hint","hint"}{
  t.Run(mode,func(t *testing.T){
   p:=newDF86ReplPeers(t,width)
   _,e:=p.dst.store.PutObject("destination","seed",large,"application/octet-stream",nil);mustOK(t,e)
   for i:=range n{
    k:=fmt.Sprintf("%03d",i)
    _,e:=p.src.store.PutObject("source","objects/"+k,[]byte("new "+k),"application/octet-stream",nil);mustOK(t,e)
    _,_,e=p.dst.store.CopyObject(CopyObjectRequest{SrcBucket:"destination",SrcKey:"seed",DstBucket:"destination",DstKey:"replica/"+k});mustOK(t,e)
   }
   host:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
   var describes,oversized,hintPrefix atomic.Int32
   p.mu.Lock()
   p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
    if r.Host!=host{return false}
    switch r.URL.Path{
    case zeros3SyncInfoPath:
     rec:=httptest.NewRecorder();p.dst.ServeHTTP(rec,r)
     var inf syncDiscoveryResponse
     if e:=json.Unmarshal(rec.Body.Bytes(),&inf);e!=nil{t.Error(e);return false}
     inf.NativeIdentityBatch=false;inf.MaxBatchObjects=width
     writeSyncJSON(w,http.StatusOK,inf);return true
    case nativeBatchDescribe:
     rec:=httptest.NewRecorder();p.dst.ServeHTTP(rec,r)
     describes.Add(1)
     if rec.Code==http.StatusRequestEntityTooLarge{
      oversized.Add(1)
      var hint nativeDescribeBatchLimitReply
      if e:=json.Unmarshal(rec.Body.Bytes(),&hint);e!=nil||hint.FittingPrefix<=width/2||hint.FittingPrefix>=width{
       t.Error("wrong safe prefix hint",hint.FittingPrefix,e)
      }
      hintPrefix.Store(int32(hint.FittingPrefix))
      if mode=="no_hint"{
       writeSyncError(w,http.StatusRequestEntityTooLarge,hint.Code,hint.Message)
       return true
      }
     }
     for k,v:=range rec.Header(){w.Header()[k]=v}
     w.WriteHeader(rec.Code);_,_=w.Write(rec.Body.Bytes());return true
    }
    return false
   }
   p.mu.Unlock()
   result,e:=replicateNamespace(p.cfg);mustOK(t,e)
   nCommits:=p.count("destination "+nativeBatchCommit)
   point:=p.count("destination "+zeros3SyncCommitPath)
   t.Logf("MA2646 mode=%s discovers=%d refused=%d fitting_prefix=%d commits=%d point=%d synced=%d",
    mode,describes.Load(),oversized.Load(),hintPrefix.Load(),nCommits,point,result.Replicated)
   if !result.OK()||result.Replicated!=n||oversized.Load()!=1||point!=0{t.Fatalf("incorrect signed outcome %+v",result)}
   if mode=="hint"&&(nCommits!=3||describes.Load()!=4)||mode=="no_hint"&&(nCommits!=5||describes.Load()!=6){t.Fatal("wrong split count")}
   for i:=range n{
    k:=fmt.Sprintf("%03d",i);dest:="replica/"+k
    _,got,e:=p.dst.store.GetObject("destination",dest);mustOK(t,e)
    hist,_,e:=p.dst.store.ListVersions("destination",dest);mustOK(t,e)
    if string(got)!="new "+k||len(hist)!=1{t.Fatal("wrong destination or history",k)}
   }
  })
 }
}
func TestMA2646InvalidPrefixFallsBackToHalf(t *testing.T){
 for _,i:=range []int{-1,0,200,201,1<<28}{
  if got:=nativeDescribeRetryWidth(&nativeDescribeBatchSizeError{i},200);got!=100{t.Fatal("bad prefix controlled width",i,got)}
 }
 if got:=nativeDescribeRetryWidth(errNativeBatchSize,11);got!=5{t.Fatal("legacy rule changed",got)}
}
