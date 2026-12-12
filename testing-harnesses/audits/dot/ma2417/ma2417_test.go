package main

import (
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "slices"
 "testing"
 "time"
)

func ma2417Q(ds []time.Duration,q int)int64{
  a:=slices.Clone(ds);slices.Sort(a)
  return a[(len(a)*q+99)/100-1].Nanoseconds()
}

func TestMA2417SignedMultipartLoopback(t *testing.T){
 defer ma2417Modern.Store(false)
 srv,signer:=newTestServerAndSigner(t)
 ts:=httptest.NewServer(srv);defer ts.Close()
 client:=ts.Client()
 mustOK(t,doCreateBucket(t,client,ts.URL,signer,"b"))
 denseID:=doCreateMultipartUpload(t,client,ts.URL,signer,"b","dense")
 sparseID:=doCreateMultipartUpload(t,client,ts.URL,signer,"b","sparse")
 srv.store.mu.Lock()
 for i:=1;i<=10000;i++{
    p:=&multipartPart{partNumber:i,etag:fmt.Sprintf("%032x",i),size:65536,uploadedAt:time.Unix(1700000000+int64(i),0).UTC()}
    srv.store.uploads[denseID].parts[i]=p
    if (i-1)%78==0 {srv.store.uploads[sparseID].parts[i]=p}
 }
 for k,u:=range ma2417Uploads(65536).uploads{
    u.createdAt=time.Unix(1700000000,0).UTC()
    srv.store.uploads[k]=u
 }
 srv.store.mu.Unlock()
 call:=func(lane string)any{
    var got any;var status int
    switch lane {
    case "dense-parts":got,status=doListPartsQuery(t,client,ts.URL,signer,"b","dense",denseID,"max-parts=32")
    case "sparse-parts":got,status=doListPartsQuery(t,client,ts.URL,signer,"b","sparse",sparseID,"max-parts=16&part-number-marker=4444")
    case "first-uploads":got,status=doListMultipartUploadsQuery(t,client,ts.URL,signer,"b","max-uploads=1000")
    case "late-uploads":got,status=doListMultipartUploadsQuery(t,client,ts.URL,signer,"b","max-uploads=1000&key-marker=account-30%2F00500%2Ffile&upload-id-marker=00033000")
    default:t.Fatal("unexpected lane")
    }
    if status!=http.StatusOK{t.Fatal("signed loopback status",lane,status)}
    return got
 }
 for _,l:=range []string{"dense-parts","sparse-parts","first-uploads","late-uploads"}{
    t.Run(l,func(t *testing.T){
      ma2417Modern.Store(false);want:=call(l)
      // HTTP session, signing code and roster stay fixed between arms;
      // assertions run outside the measured interval.
      for r:=range 3{for k:=range 2{
         modern:=(r+k)%2==1
         ma2417Modern.Store(modern)
         for range 4{if got:=call(l);!reflect.DeepEqual(want,got){t.Fatal("warm decoded response differs",l,modern)}}
         ds:=make([]time.Duration,64)
         for i:=range ds{
            start:=time.Now();got:=call(l);ds[i]=time.Since(start)
            if !reflect.DeepEqual(want,got){t.Fatal("signed decoded response differs",l,modern)}
         }
         t.Logf("MA2417 row lane=%s rep=%d clean=%v samples=%d p50_ns=%d p95_ns=%d",l,r,modern,len(ds),ma2417Q(ds,50),ma2417Q(ds,95))
      }}
    })
 }
}
