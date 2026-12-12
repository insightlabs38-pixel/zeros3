package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestMA2430SignedRawMultipartXML(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 defer ma2430Modern.Store(false)
 srv,signer:=newTestServerAndSigner(t)
 ts:=httptest.NewServer(srv);defer ts.Close()
 client:=ts.Client()
 mustOK(t,doCreateBucket(t,client,ts.URL,signer,"b"))
 id:=doCreateMultipartUpload(t,client,ts.URL,signer,"b","parts")
 s:=srv.store
 s.mu.Lock()
 for i:=1;i<=2048;i++ {
  s.uploads[id].parts[i]=&multipartPart{partNumber:i,size:1024+int64(i),etag:fmt.Sprintf("%032x",i),uploadedAt:time.Date(2026,11,21,20,59,7,425897000,time.UTC)}
 }
 for i:=range 4096{
  u:=&multipartUpload{bucket:"b",key:fmt.Sprintf("flat/猫-&/%05d",i),uploadID:fmt.Sprintf("flat-%09d",i),createdAt:time.Unix(int64(1700000000+i),123456789).UTC()}
  s.uploads[u.uploadID]=u
 }
 for i:=range 1026{
  u:=&multipartUpload{bucket:"b",key:fmt.Sprintf("groups/%04d-&/leaf",i),uploadID:fmt.Sprintf("group-%09d",i),createdAt:time.Unix(int64(1700000000+i),0)}
  s.uploads[u.uploadID]=u
 }
 s.mu.Unlock()
 for _,lane:=range []struct{name,url string}{
  {"part-short","/b/parts?uploadId="+id+"&max-parts=16&part-number-marker=531"},
  {"part-full","/b/parts?uploadId="+id+"&max-parts=1000"},
  {"upload-short","/b?uploads&prefix=flat%2F&max-uploads=16"},
  {"upload-flat","/b?uploads&prefix=flat%2F&max-uploads=1000"},
  {"upload-grouped","/b?uploads&prefix=groups%2F&delimiter=%2F&max-uploads=1000"},
  {"upload-empty","/b?uploads&prefix=not-there&max-uploads=1000"},
 }{
  t.Run(lane.name,func(t *testing.T){
   read:=func()[]byte{
    r:=doSignedRequest(t,client,ts.URL,signer,http.MethodGet,lane.url,nil,nil)
    defer r.Body.Close()
    got,e:=io.ReadAll(r.Body);mustOK(t,e)
    if r.StatusCode!=http.StatusOK||r.Header.Get("Content-Type")!="application/xml"{t.Fatalf("status or content type changed: %d %q",r.StatusCode,r.Header.Get("Content-Type"))}
    return got
   }
   ma2430Modern.Store(false);want:=read()
   for r:=range 4 {for k:=range 2 {
    mode:=(r+k)%2==1
    ma2430Modern.Store(mode)
    for range 3{if out:=read();!bytes.Equal(want,out){t.Fatal("warm signed raw XML byte drift")}}
    ds:=make([]time.Duration,80)
    for j:=range ds{
     begin:=time.Now();out:=read();ds[j]=time.Since(begin)
     if !bytes.Equal(want,out){t.Fatal("signed raw XML byte drift")}
    }
    t.Logf("MA2430 row lane=%s rep=%d direct=%v samples=%d wire_bytes=%d p50_ns=%d p95_ns=%d",lane.name,r,mode,len(ds),len(want),ma2417Q(ds,50),ma2417Q(ds,95))
   }}
  })
 }
}
