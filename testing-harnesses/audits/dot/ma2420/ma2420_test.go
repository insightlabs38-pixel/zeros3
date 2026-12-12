package main

import (
 "fmt"
 "math/rand"
 "net/http"
 "net/http/httptest"
 "reflect"
 "testing"
 "time"
)

func TestMA2420SignedSparseConfirmation(t *testing.T){
 defer ma2417Modern.Store(false)
 rng:=rand.New(rand.NewSource(2420))
 srv,signer:=newTestServerAndSigner(t)
 ts:=httptest.NewServer(srv);defer ts.Close()
 client:=ts.Client()
 mustOK(t,doCreateBucket(t,client,ts.URL,signer,"b"))
 for _,n:=range []int{96,127,129,257,1024}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   key:=fmt.Sprintf("sparse-%d",n)
   id:=doCreateMultipartUpload(t,client,ts.URL,signer,"b",key)
   srv.store.mu.Lock()
   up:=srv.store.uploads[id]
   for i:=range n {
     j:=1+i*9999/(n-1)
     up.parts[j]=&multipartPart{partNumber:j,etag:fmt.Sprintf("%032x",j),size:32768+int64(i),uploadedAt:time.Unix(1700000000+int64(i),0).UTC()}
   }
   srv.store.mu.Unlock()
   for _,marker:=range []int{4444,9200}{
    query:=fmt.Sprintf("max-parts=16&part-number-marker=%d",marker)
    call:=func()any {
     got,code:=doListPartsQuery(t,client,ts.URL,signer,"b",key,id,query)
     if code!=http.StatusOK{t.Fatalf("unexpected signed status %d",code)}
     return got
    }
    ma2417Modern.Store(false)
    want:=call()
    for r:=range 5 {
     var ds [2][]time.Duration
     for range 8 {
      k:=rng.Intn(2)
      for j:=range 2{
       mode:=(k+j)%2
       ma2417Modern.Store(mode==1)
       for range 2 {if got:=call();!reflect.DeepEqual(got,want){t.Fatal("warm response differs")}}
       for range 32{
        start:=time.Now();got:=call();ds[mode]=append(ds[mode],time.Since(start))
        if !reflect.DeepEqual(got,want){t.Fatal("decoded response fields differ")}
       }
      }
     }
     t.Logf("MA2420 row n=%d marker=%d rep=%d count=%d stock_p50=%d clean_p50=%d stock_p95=%d clean_p95=%d stock_p99=%d clean_p99=%d",
       n,marker,r,len(ds[0]),ma2417Q(ds[0],50),ma2417Q(ds[1],50),ma2417Q(ds[0],95),ma2417Q(ds[1],95),ma2417Q(ds[0],99),ma2417Q(ds[1],99))
    }
   }
  })
 }
}
