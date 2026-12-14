package main

import (
    "errors"
    "fmt"
    "sync/atomic"
    "testing"
    "time"
)

func TestMA3084SubmissionWait(t *testing.T){
    store,dir:=newBucketStore(t)
    for i:=0;i<24;i++{
        if _,err:=store.PutObject("b",fmt.Sprintf("object-%02d",i),[]byte("content"),"",nil);err!=nil{t.Fatal(err)}
    }
    armed:=atomic.Bool{};armed.Store(true)
    entered,gate:=make(chan struct{}),make(chan struct{})
    defer func(){select{case <-gate:default:close(gate)}}()
    withTestHook(t,func(p string){
        if p==hookAfterJournalWriteBeforeSync&&armed.CompareAndSwap(true,false){
            close(entered);<-gate
        }
    })
    makeGroup:=func(from,n int,insertControls bool)[]*rootCommitReq{
        out:=make([]*rootCommitReq,0,n+3)
        for i:=from;i<from+n;i++{
            out=append(out,&rootCommitReq{bucket:"b",key:fmt.Sprintf("object-%02d",i),deleteRoot:true})
        }
        if insertControls{
            out=append(out,&rootCommitReq{bucket:"no-such-bucket",key:"one",deleteRoot:true})
            out=append(out,&rootCommitReq{bucket:"b",key:fmt.Sprintf("object-%02d",from),deleteRoot:true})
            out=append(out,&rootCommitReq{bucket:"b",key:"absent",deleteRoot:true})
        }
        return out
    }
    first:=makeGroup(0,6,false)
    done:=make(chan []*rootCommitReq,4)
    go func(){store.submitRootCommits(first);done<-first}()
    select{case <-entered:case <-time.After(10*time.Second):t.Fatal("journal barrier not reached")}
    groups:=[][]*rootCommitReq{makeGroup(6,3,true),makeGroup(9,5,true),makeGroup(14,10,true)}
    count:=0
    for _,g:=range groups{
        count+=len(g)
        go func(){store.submitRootCommits(g);done<-g}()
    }
    until:=time.Now().Add(10*time.Second)
    for {
        store.commits.mu.Lock(); n:=len(store.commits.q);store.commits.mu.Unlock()
        if n==count{break}
        if time.Now().After(until){t.Fatal("following submissions did not queue",n,count)}
        time.Sleep(time.Millisecond)
    }
    select{case <-done:t.Fatal("a caller released before journal sync");default:}
    close(gate)
    for range 4{
        var g []*rootCommitReq
        select{case g=<-done:case <-time.After(10*time.Second):t.Fatal("submission not released")}
        for i,req:=range g{
            if (req.done!=nil)!=(i==0)||(req.lead!=nil)!=(i==0){
                t.Fatalf("submission notifications differ at member %d",i)
            }
            if req.bucket=="no-such-bucket"{
                if !errors.Is(req.err,errNoSuchBucket){t.Fatalf("member result changed: %v",req.err)}
            } else if req.err!=nil {t.Fatalf("valid member failed: %v",req.err)}
        }
    }
    withTimeout(t,10*time.Second,"queue becomes idle",func(){
      for {
        store.commits.mu.Lock();done:=len(store.commits.q)==0&&!store.commits.leading;store.commits.mu.Unlock()
        if done{return};time.Sleep(time.Millisecond)
      }
    })
    if err:=store.Close();err!=nil{t.Fatal(err)}
    reopened,err:=OpenStore(dir);if err!=nil{t.Fatal(err)};defer reopened.Close()
    for i:=0;i<24;i++{
        k:=fmt.Sprintf("object-%02d",i)
        vs,cur,err:=reopened.ListVersions("b",k)
        if err!=nil||cur!=nil||len(vs)!=1||vs[0].reason!=historyReasonDeleted{t.Fatalf("reopen %s: %d %v",k,len(vs),err)}
    }
    t.Log("MA3084 exact grouped completion, failed member and 24 reopened histories")
}
