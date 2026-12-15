package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "slices"
 "sync"
 "testing"
 "time"
)

func TestMA3410MixedSignedFollower(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 defer ma3405EarlyNotify.Store(false)
 n,rounds:=96,4
 if os.Getenv("MA3410_RACE")=="1"{n,rounds=24,1}
 for _,delay:=range []time.Duration{0,2*time.Millisecond}{
  for i:=0;i<rounds;i++{
   for _,early:=range []bool{i%2!=0,i%2==0}{
    t.Run(fmt.Sprintf("delay=%s/round=%d/early=%t",delay,i,early),func(t *testing.T){
      ma3405EarlyNotify.Store(early)
      _,svc,creds,region:=newSyncTestServer(t)
      srv:=httptest.NewServer(svc);defer srv.Close()
      client:=srv.Client()
      signer:=testSigner{accessKey:creds.AccessKeyID,secretKey:creds.SecretAccessKey,region:region}
      createSyncTestBucket(t,srv,creds,region,"b")
      store:=svc.store
      if !store.txnOn(){t.Fatal("need publication unit writer")}
      payload:=genRandomBytes(3410,4096)
      _,e:=store.PutObject("b","seed",payload,"application/octet-stream",nil);mustOK(t,e)
      sha:=sha256.Sum256(payload)
      parts:=[]syncChunkDescriptor{{SHA256:hex.EncodeToString(sha[:]),Length:int64(len(payload))}}
      mock:=segSync
      segSync=func(f *os.File)error{if delay>0{time.Sleep(delay)};return mock(f)}
      defer func(){segSync=mock}()
      before:=store.txnUnits.Load()
      prep:=make([]syncCommitRequest,n)
      for j:=range prep{
         prep[j]=syncCommitRequest{
           Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,
           Bucket:"b",Key:fmt.Sprintf("k%04d",j),Chunks:parts,IfUnchanged:true,ExpectAbsent:true,
         }
      }
      var wg sync.WaitGroup
      barrier:=make(chan struct{})
      latency:=make([]int64,n)
      versions:=make([]string,n)
      for j:=range prep {
        wg.Add(1)
        go func(){
         defer wg.Done()
         <-barrier
         t0:=time.Now()
         if j%2==0{
           body,e:=json.Marshal(prep[j]);if e!=nil{t.Error(e);return}
           code,reply:=doSyncRequest(t,client,srv.URL,signer,http.MethodPost,zeros3SyncCommitPath,body)
           var result syncCommitResponse
           if e:=json.Unmarshal(reply,&result);code!=http.StatusOK||e!=nil||result.Unchanged||result.Key!=prep[j].Key||result.VersionID==""||result.Size!=int64(len(payload)){
             t.Errorf("signed commit %d status=%d: %s",j,code,reply);return
           }
           versions[j]=result.VersionID
         }else{
           resp:=doSignedRequest(t,client,srv.URL,signer,http.MethodPut,"/b/"+prep[j].Key,payload,nil)
           _,e:=io.Copy(io.Discard,resp.Body)
           resp.Body.Close()
           if e!=nil||resp.StatusCode!=http.StatusOK{t.Errorf("signed PUT %d status=%d err=%v",j,resp.StatusCode,e);return}
         }
         latency[j]=time.Since(t0).Nanoseconds()
        }()
      }
      began:=time.Now();close(barrier);wg.Wait();elapsed:=time.Since(began)
      units:=store.txnUnits.Load()-before
      if units<1||units>int64(n){t.Fatalf("implausible durable units: %d",units)}
      var lanes [2][]int64
      for j,q:=range prep{
         if latency[j]<=0{t.Fatalf("missing completed request %d",j)}
         lanes[j%2]=append(lanes[j%2],latency[j])
         if got:=getSyncObjectBytes(t,srv,creds,region,"b",q.Key);!bytes.Equal(got,payload){t.Fatalf("signed GET %s mismatch",q.Key)}
         if j%2==0&&j%16==0{
           body,e:=json.Marshal(q);mustOK(t,e)
           code,reply:=doSyncRequest(t,client,srv.URL,signer,http.MethodPost,zeros3SyncCommitPath,body)
           var got syncCommitResponse
           if e:=json.Unmarshal(reply,&got);code!=http.StatusOK||e!=nil||!got.Unchanged||got.VersionID!=versions[j]{t.Fatalf("repeat changed %s: %d %s",q.Key,code,reply)}
         }
      }
      if store.txnUnits.Load()!=before+units{t.Fatal("repeat issued another publication unit")}
      for j,arr:=range lanes{
        slices.Sort(arr)
        t.Logf("MA3410 delay=%d early=%t lane=%d count=%d units=%d elapsed_ns=%d p50_ns=%d p95_ns=%d",delay.Nanoseconds(),early,j,len(arr),units,elapsed.Nanoseconds(),arr[len(arr)/2],arr[(95*len(arr)-1)/100])
      }
    })
   }
  }
 }
 t.Log("MA3410 exact: signed mixed commits, reads and unchanged-version controls")
}
