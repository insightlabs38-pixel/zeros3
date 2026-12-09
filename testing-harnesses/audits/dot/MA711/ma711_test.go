package main

import (
 "encoding/xml"
 "errors"
 "fmt"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)

func TestMA711MixedRelease(t *testing.T) {
 for _, stage := range []bool{false,true} {
 for _, batchFirst := range []bool{false,true} {
  t.Run(fmt.Sprintf("staged=%t/batchFirst=%t",stage,batchFirst),func(t *testing.T){
   root:=t.TempDir()
   s,e:=OpenStore(root)
   mustOK(t,e)
   defer func(){if s!=nil {_=s.Close()}}()
   mustOK(t,s.CreateBucket("b"))
   keys:=[]string{"single","a","b","c","retained"}
   for _,k:=range keys{_,e:=s.PutObject("b",k,[]byte(k),"",nil);mustOK(t,e)}
   p:=filepath.Join(root,spaceBallastName);if stage {p+=".tmp"}
   f,e:=os.Create(p);mustOK(t,e)
   _,e=f.Write(make([]byte,spaceBallastBytes));mustOK(t,e)
   mustOK(t,f.Sync());mustOK(t,f.Close())
   st,e:=os.Stat(p);mustOK(t,e)
   if st.Sys().(*syscall.Stat_t).Blocks*512!=spaceBallastBytes{t.Fatal("reserve not charged")}
   srv,signer:=newTestServerAndSignerFor(t,s)
   released:=map[bool]chan struct{}{false:make(chan struct{}),true:make(chan struct{})}
   once:=map[bool]*sync.Once{false:{},true:{}}
   unblock:=func(b bool){once[b].Do(func(){close(released[b])})}
   arrived:=make(chan bool,2)
   var faults atomic.Int64
   testJournalFault=func(op string,n int)(int,error){
    if op==faultJournalWrite {if _,e:=os.Stat(p);e==nil{faults.Add(1);return n/3,syscall.ENOSPC}}
    return 0,nil
   }
   ma711AfterFirst=func(batch bool){arrived<-batch;<-released[batch]}
   var wg sync.WaitGroup
   defer func(){unblock(false);unblock(true);wg.Wait();ma711AfterFirst=nil;testJournalFault=nil}()
   results:=map[bool]chan *httptest.ResponseRecorder{false:make(chan *httptest.ResponseRecorder,1),true:make(chan *httptest.ResponseRecorder,1)}
   for _,batch:=range []bool{false,true}{
    method,path,body:="DELETE","/b/single",[]byte(nil)
    if batch {method,path,body="POST","/b?delete",[]byte("<Delete><Object><Key>a</Key></Object><Object><Key>b</Key></Object><Object><Key>c</Key></Object></Delete>")}
    req,r,q:=mustAuthTestRequest(method,path,body)
    signTestRequest(t,req,signer,r,q,body,time.Now(),nil)
    wg.Add(1);go func(){defer wg.Done();rec:=httptest.NewRecorder();srv.ServeHTTP(rec,req);results[batch]<-rec}()
   }
   seen:=map[bool]bool{}
   for range 2{select{case x:=<-arrived:if seen[x]{t.Fatal("duplicate first-failure gate")};seen[x]=true;case <-time.After(4*time.Second):t.Fatal("missing first failure")}}
   get:=func(b bool)*httptest.ResponseRecorder{
    unblock(b);select{case r:=<-results[b]:return r;case <-time.After(4*time.Second):t.Fatal("missing response");return nil}
   }
   got:=map[bool]*httptest.ResponseRecorder{}
   got[batchFirst]=get(batchFirst)
   got[!batchFirst]=get(!batchFirst)
   wg.Wait();testJournalFault=nil;ma711AfterFirst=nil
   if faults.Load()<1||faults.Load()>2{t.Fatalf("faulted journal calls %d",faults.Load())}
   if _,e:=os.Stat(p);!os.IsNotExist(e){t.Fatalf("reserve still present: %v",e)}
   candidate:=os.Getenv("MA711_EPOCH")=="1"
   wantSingle:=candidate||!batchFirst
   wantBatch:=candidate||batchFirst
   status:=507;if wantSingle{status=204}
   if got[false].Code!=status{t.Fatalf("single status=%d want=%d",got[false].Code,status)}
   var x struct{Deleted []struct{Key string};Error []struct{Key,Code string}}
   mustOK(t,xml.Unmarshal(got[true].Body.Bytes(),&x))
   expected:=map[string]bool{"a":true,"b":true,"c":true}
   if got[true].Code!=200||wantBatch&&(len(x.Deleted)!=3||len(x.Error)!=0)||!wantBatch&&(len(x.Error)!=3||len(x.Deleted)!=0){t.Fatalf("batch: %s",got[true].Body.String())}
   for _,y:=range x.Deleted{if !expected[y.Key]{t.Fatalf("unexpected deletion %q",y.Key)};delete(expected,y.Key)}
   for _,y:=range x.Error{if !expected[y.Key]||y.Code!="InternalError"{t.Fatalf("unexpected error %+v",y)};delete(expected,y.Key)}
   mustOK(t,s.Close());s=nil
   fresh,e:=OpenStore(root);mustOK(t,e);defer fresh.Close()
   for _,k:=range keys{
    _,v,e:=fresh.GetObject("b",k)
    gone:=k=="single"&&wantSingle || k!="single"&&k!="retained"&&wantBatch
    if gone&&!errors.Is(e,errNoSuchKey)||!gone&&(e!=nil||string(v)!=k){t.Fatalf("reopened %q: %s %v",k,v,e)}
   }
   ver,e:=fresh.Verify(true);mustOK(t,e);if !ver.OK(){t.Fatal(ver.Issues)}
   t.Logf("epoch=%t staged=%t first_batch=%t single=%d batch_deleted=%d batch_errors=%d first_fault_writes=%d reopened_exact=true",candidate,stage,batchFirst,got[false].Code,len(x.Deleted),len(x.Error),faults.Load())
  })
 }
 }
}
