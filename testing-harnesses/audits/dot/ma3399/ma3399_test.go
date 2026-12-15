package main

import (
 "net/http/httptest"
 "sync"
 "testing"
 "time"
)

func TestMA3399FollowerWaitsForUnrelatedUnit(t *testing.T){
 df56Writer(t,true)
 l:=newAuthLab(t)
 s:=l.s
 l.put("base",[]byte("reference bytes"))
 m:=repManifestOfT(t,s,"base")
 sha,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
 man:=buildManifestV1FromRefs(m.Chunks,m.TotalLength,sha,m.ETag,"text/plain",nil)
 if !s.txnOn(){t.Fatal("needs actual ordered publication units")}
 before:=s.txnUnits.Load()
 first,begun:=make(chan struct{}),make(chan struct{})
 pause,laterStarted:=make(chan struct{}),make(chan struct{})
 var onceFirst,oncePause sync.Once
 unFirst:=func(){onceFirst.Do(func(){close(first)})}
 unPause:=func(){oncePause.Do(func(){close(pause)})}
 var joined sync.WaitGroup
 defer func(){unFirst();unPause();joined.Wait()}()
 goSerial:=func(run func()error)(*rootCommitReq,<-chan error){
    c:=make(chan error,1)
    req:=&rootCommitReq{serial:run}
    joined.Add(1);go func(){defer joined.Done();s.submitRootCommit(req);c<-req.err}()
    return req,c
 }
 wait:=func(c <-chan struct{}){
    select{case <-c:case <-time.After(5*time.Second):t.Fatal("queue point not reached")}
 }
 queued:=func(n int){
    limit:=time.Now().Add(5*time.Second)
    for time.Now().Before(limit){
       s.commits.mu.Lock();k:=len(s.commits.q);s.commits.mu.Unlock()
       if k==n{return}
       time.Sleep(time.Millisecond)
    }
    t.Fatalf("queue never contained %d requests",n)
 }
 _,firstDone:=goSerial(func()error{close(begun);<-first;return nil})
 wait(begun)
 _,leadDone:=goSerial(func()error{return nil});queued(1)
 alpha,alphaDone:=goSerial(func()error{
    _,e:=s.publishNew(publicationIntent{bucket:"b",key:"alpha",man:man},true)
    return e
 });queued(2)
 _,betaDone:=goSerial(func()error{
    close(laterStarted);<-pause
    _,e:=s.publishNew(publicationIntent{bucket:"b",key:"beta",man:man},true)
    return e
 });queued(3)
 unFirst();wait(laterStarted)
 if s.txnUnits.Load()!=before+1{t.Fatal("earlier follower did not durably complete")}
 creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
 const region="us-east-1"
 ts:=httptest.NewServer(NewServer(s,creds,region));defer ts.Close()
 if got:=getSyncObjectBytes(t,ts,creds,region,"b","alpha");string(got)!="reference bytes"{t.Fatal("earlier durable object not visible")}
 select{case <-alpha.done:t.Fatal("original follower signaled while a later slot is blocked");default:}
 unPause()
 for _,c:=range []<-chan error{firstDone,leadDone,alphaDone,betaDone}{
    select{case err:=<-c:mustOK(t,err);case <-time.After(5*time.Second):t.Fatal("queue did not finish")}
 }
 if s.txnUnits.Load()!=before+2{t.Fatal("unexpected count of durable units")}
 df105Exactly1(t,s,"alpha",[]byte("reference bytes"))
 df105Exactly1(t,s,"beta",[]byte("reference bytes"))
 t.Log("MA3399 exact: an earlier unit was durable and signed-readable before its follower received completion")
}
