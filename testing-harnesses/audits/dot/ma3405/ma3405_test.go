package main

import (
 "errors"
 "fmt"
 "net/http/httptest"
 "sync"
 "testing"
 "time"
)

func TestMA3405SubmissionBoundaries(t *testing.T){
 h:=make(chan struct{})
 row:=[]*rootCommitReq{{lead:h},{},{lead:h},{},{},{lead:h},{}}
 for i,want:=range []int{0,0,2,2,2,5,5,7}{
    if got:=ma3405NotifyLimit(row,i);got!=want{t.Fatalf("done=%d release=%d expected %d",i,got,want)}
 }
 t.Log("MA3405 exact: aggregate submissions remain indivisible for notification")
}
func TestMA3405EarlyFollowerAfterDurability(t *testing.T){
 for _,case_:=range []struct{early bool;late string}{{false,"none"},{true,"none"},{true,"error"},{true,"panic"}}{
  t.Run(fmt.Sprintf("early=%t/late=%s",case_.early,case_.late),func(t *testing.T){
    df56Writer(t,true)
    ma3405EarlyNotify.Store(case_.early);defer ma3405EarlyNotify.Store(false)
    l:=newAuthLab(t);s:=l.s
    l.put("base",[]byte("reference bytes"))
    m:=repManifestOfT(t,s,"base")
    sha,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    man:=buildManifestV1FromRefs(m.Chunks,m.TotalLength,sha,m.ETag,"text/plain",nil)
    if !s.txnOn(){t.Fatal("needs real ordered units")}
    before:=s.txnUnits.Load()
    first,begun:=make(chan struct{}),make(chan struct{})
    later,laterStarted:=make(chan struct{}),make(chan struct{})
    var initOnce,lateOnce sync.Once
    unFirst:=func(){initOnce.Do(func(){close(first)})}
    unLate:=func(){lateOnce.Do(func(){close(later)})}
    type result struct{err error;panicked any}
    var joined sync.WaitGroup
    defer func(){unFirst();unLate();joined.Wait()}()
    goSerial:=func(run func()error)<-chan result{
       out:=make(chan result,1)
       req:=&rootCommitReq{serial:run}
       joined.Add(1)
       go func(){
          defer joined.Done()
          defer func(){out<-result{req.err,recover()}}()
          s.submitRootCommit(req)
       }()
       return out
    }
    wait:=func(c <-chan struct{}){
      select{case <-c:case <-time.After(5*time.Second):t.Fatal("queue point not reached")}
    }
    get:=func(c <-chan result)result{
      select{case r:=<-c:return r;case <-time.After(5*time.Second):t.Fatal("submission did not return");return result{}}
    }
    queued:=func(n int){
      limit:=time.Now().Add(5*time.Second)
      for time.Now().Before(limit){
        s.commits.mu.Lock();k:=len(s.commits.q);s.commits.mu.Unlock()
        if k==n{return}
        time.Sleep(time.Millisecond)
      }
      t.Fatalf("queue never contained %d pending submissions",n)
    }
    a:=goSerial(func()error{close(begun);<-first;return nil})
    wait(begun)
    lead:=goSerial(func()error{return nil});queued(1)
    alpha:=goSerial(func()error{
       _,e:=s.publishNew(publicationIntent{bucket:"b",key:"alpha",man:man},true)
       return e
    });queued(2)
    laterError:=errors.New("controlled late failure")
    beta:=goSerial(func()error{
       close(laterStarted);<-later
       if case_.late=="error"{return laterError}
       if case_.late=="panic"{panic(laterError)}
       _,e:=s.publishNew(publicationIntent{bucket:"b",key:"beta",man:man},true)
       return e
    });queued(3)
    unFirst();wait(laterStarted)
    if s.txnUnits.Load()!=before+1{t.Fatal("earlier follower did not complete its own durable unit")}
    creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
    const region="us-east-1"
    ts:=httptest.NewServer(NewServer(s,creds,region));defer ts.Close()
    if got:=getSyncObjectBytes(t,ts,creds,region,"b","alpha");string(got)!="reference bytes"{t.Fatal("earlier object not readable")}
    if case_.early {
       out:=get(alpha);if out.panicked!=nil||out.err!=nil{t.Fatalf("returned result was not durable: %+v",out)}
    } else {
       select{case out:=<-alpha:t.Fatalf("old follower returned too early: %+v",out);default:}
    }
    select{case <-lead:t.Fatal("leader returned before the final slot");default:}
    unLate()
    if out:=get(a);out.err!=nil||out.panicked!=nil{t.Fatalf("initial leader: %+v",out)}
    if !case_.early{out:=get(alpha);if out.err!=nil||out.panicked!=nil{t.Fatalf("old follower: %+v",out)}}
    leader,last:=get(lead),get(beta)
    switch case_.late{
    case "none":
       if leader.panicked!=nil||leader.err!=nil||last.panicked!=nil||last.err!=nil||s.txnUnits.Load()!=before+2{t.Fatalf("unexpected normal end %+v %+v",leader,last)}
       df105Exactly1(t,s,"beta",[]byte("reference bytes"))
    case "error":
       if !errors.Is(last.err,laterError)||last.panicked!=nil||leader.panicked!=nil||s.txnUnits.Load()!=before+1{t.Fatalf("unexpected controlled failure %+v %+v",leader,last)}
    case "panic":
       if leader.panicked!=laterError||last.err==nil||last.panicked!=nil||s.txnUnits.Load()!=before+1{t.Fatalf("unexpected guarded panic %+v %+v",leader,last)}
    }
    df105Exactly1(t,s,"alpha",[]byte("reference bytes"))
  })
 }
 t.Log("MA3405 exact: earlier durable follower, waiting leader, and later failure or panic separated")
}
