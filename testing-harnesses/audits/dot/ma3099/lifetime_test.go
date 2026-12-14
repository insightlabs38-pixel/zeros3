package main

import (
    "bytes"
    "os"
    "runtime"
    "sync"
    "testing"
    "time"
    "weak"
)

func ma3099Wait(t *testing.T, ch <-chan struct{}) {
    t.Helper()
    select {
    case <-ch:
    case <-time.After(5*time.Second):
        t.Fatal("root queue did not progress")
    }
}

func ma3099Queued(t *testing.T, s *Store, n int) {
    t.Helper()
    until := time.Now().Add(5*time.Second)
    for time.Now().Before(until) {
        s.commits.mu.Lock()
        got:=len(s.commits.q)
        s.commits.mu.Unlock()
        if got==n {return}
        time.Sleep(time.Millisecond)
    }
    t.Fatalf("did not observe %d waiting roots", n)
}

//go:noinline
func ma3099Enqueue(s *Store, r *rootCommitReq) (<-chan struct{}, weak.Pointer[rootCommitReq]) {
    done := make(chan struct{})
    w := weak.Make(r)
    go func() {
        s.submitRootCommit(r)
        close(done)
    }()
    return done,w
}

func TestMA3099ActualQueueTail(t *testing.T) {
    df56Writer(t,true)
    s,_:=newBucketStore(t)
    defer s.Close()
    if !s.txnOn(){t.Fatal("transaction cut not enabled")}
    saved:=txnGroupMaxBytes
    txnGroupMaxBytes=5
    defer func(){txnGroupMaxBytes=saved}()
    start, next:=make(chan struct{}),make(chan struct{})
    releaseFirst, releaseNext:=make(chan struct{}),make(chan struct{})
    var firstOnce, nextOnce sync.Once
    defer firstOnce.Do(func(){close(releaseFirst)})
    defer nextOnce.Do(func(){close(releaseNext)})
    initial,_:=ma3099Enqueue(s,&rootCommitReq{serial:func()error{close(start);<-releaseFirst;return nil}})
    ma3099Wait(t,start)
    complete,watch:=ma3099Enqueue(s,&rootCommitReq{serial:func()error{return nil},seg:[]segRecord{{data:make([]byte,4)}}})
    ma3099Queued(t,s,1)
    suffix,keep:=ma3099Enqueue(s,&rootCommitReq{serial:func()error{close(next);<-releaseNext;return nil},seg:[]segRecord{{data:make([]byte,4)}}})
    ma3099Queued(t,s,2)
    firstOnce.Do(func(){close(releaseFirst)})
    ma3099Wait(t,initial)
    ma3099Wait(t,complete)
    ma3099Wait(t,next)
    runtime.GC()
    runtime.GC()
    held := watch.Value()!=nil
    if keep.Value()==nil{t.Fatal("queue suffix unexpectedly dead")}
    expect:=os.Getenv("MA3099_EXPECT_HELD")=="1"
    if held!=expect{t.Fatalf("completed root held=%t expected=%t",held,expect)}
    nextOnce.Do(func(){close(releaseNext)})
    ma3099Wait(t,suffix)
    body:=[]byte("ordinary object after a forced local queue cut")
    txnGroupMaxBytes=saved
    if _,e:=s.PutObject("b","after-cut",body,"application/octet-stream",nil);e!=nil{t.Fatal(e)}
    _,got,e:=s.GetObject("b","after-cut")
    if e!=nil || !bytes.Equal(got,body){t.Fatal("ordinary write/read did not roundtrip",e)}
    t.Logf("MA3099 actual cut complete; retired-prefix-held=%t; suffix and subsequent write exact",held)
}
