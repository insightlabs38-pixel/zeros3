package main

import (
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync/atomic"
 "testing"
)

func TestMA2647BothRealDescribeCapsUseNarrowerPrefix(t *testing.T){
 const n=200
 p:=newDF86ReplPeers(t,n)
 block:=genRandomBytes(260000,1<<20)
 for _,seed:=range []struct{s *Server; bucket string; mb int}{{p.src,"source",65},{p.dst,"destination",130}}{
  _,e:=seed.s.store.PutObject(seed.bucket,"seed",repeatMA2647(block,seed.mb),"application/octet-stream",nil);mustOK(t,e)
 }
 objects:=make([]xmlContent,0,n)
 for i:=range n{
  tag:=fmt.Sprintf("%03d",i)
  src,dst:="objects/"+tag,"replica/"+tag
  for _,seed:=range []struct{s *Server;bucket,key string}{{p.src,"source",src},{p.dst,"destination",dst}}{
   _,_,e:=seed.s.store.CopyObject(CopyObjectRequest{SrcBucket:seed.bucket,SrcKey:"seed",DstBucket:seed.bucket,DstKey:seed.key})
   mustOK(t,e)
  }
  objects=append(objects,xmlContent{Key:src})
 }
 info,e:=discoverZeroS3Sync(p.cfg.Dest);mustOK(t,e)
 info.NativeIdentityBatch=false
 dstHost:=strings.TrimPrefix(p.cfg.Dest.Endpoint,"http://")
 var left,right atomic.Int32
 p.mu.Lock()
 p.intercept=func(w http.ResponseWriter,r *http.Request)bool{
  if r.URL.Path!=nativeBatchDescribe{return false}
  peer,seen:=p.src,&left
  if r.Host==dstHost{peer,seen=p.dst,&right}
  rec:=httptest.NewRecorder();peer.ServeHTTP(rec,r)
  if rec.Code==http.StatusRequestEntityTooLarge{
   var v nativeDescribeBatchLimitReply
   if e:=json.Unmarshal(rec.Body.Bytes(),&v);e!=nil{t.Error(e)}
   seen.Store(int32(v.FittingPrefix))
  }
  for k,v:=range rec.Header(){w.Header()[k]=v}
  w.WriteHeader(rec.Code);_,_=w.Write(rec.Body.Bytes());return true
 }
 p.mu.Unlock()
 a:=&nativeReplWindow{objects:objects}
 err:=planNativeReplWindow(p.cfg,info,a)
 size:=nativeDescribeRetryWidth(err,n)
 if !errors.Is(err,errNativeBatchSize)||left.Load()<=right.Load()||right.Load()<=0||size!=int(right.Load()){
  t.Fatalf("expected smaller real peer cap: source=%d destination=%d selected=%d err=%v",left.Load(),right.Load(),size,err)
 }
 b:=&nativeReplWindow{objects:objects[:size]}
 mustOK(t,planNativeReplWindow(p.cfg,info,b))
 if len(b.commits)!=size||len(b.failures)!=0||p.count("destination "+nativeBatchCommit)!=0{
  t.Fatal("a pure planning retry changed publication or dropped a key",size)
 }
 t.Logf("MA2647 source_prefix=%d destination_prefix=%d selected=%d prepared=%d",left.Load(),right.Load(),size,len(b.commits))
}

func repeatMA2647(block []byte,n int)[]byte{
 out:=make([]byte,n*len(block))
 for i:=range n{copy(out[i*len(block):(i+1)*len(block)],block)}
 return out
}
