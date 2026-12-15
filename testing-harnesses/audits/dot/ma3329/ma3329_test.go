package main

import (
    "bytes"
    "crypto/sha256"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "os"
    "runtime"
    "sync"
    "testing"
    "time"
)
func ma3329Payload(key,v int)[]byte{
    return []byte(fmt.Sprintf("source key %04d version %03d with immutable object data",key,v))
}
func TestMA3329WholePrune(t *testing.T){
    defer ma3329Mode.Store(0)
    n,rounds:=1024,3
    if os.Getenv("MA3329_SHORT_LANE")=="1"{n,rounds=128,1}
    useProductionLayout(t)
    df100LowFloor(t)
    seed:=t.TempDir()
    s,e:=OpenStore(seed)
    mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    const depth=16
    var wg sync.WaitGroup
    errs:=make(chan error,n)
    for w:=range 16{
        wg.Add(1)
        go func(){
            defer wg.Done()
            for k:=w;k<n;k+=16{
                key:=fmt.Sprintf("k/%04d",k)
                for v:=range depth{
                    if _,err:=s.PutObject("b",key,ma3329Payload(k,v),"text/plain",nil);err!=nil{errs<-err;break}
                }
            }
        }()
    }
    wg.Wait()
    close(errs)
    for err:=range errs{mustOK(t,err)}
    mustOK(t,s.Close())
    var wantJournal,wantTree [32]byte
    var frameCount int
    for r:=range rounds{
        for arm,mode:=range []int32{0,1,2,0}{
            t.Run(fmt.Sprintf("%d/%d",r,arm),func(t *testing.T){
                dst:=t.TempDir()
                copyTreeT(t,seed,dst)
                s,e:=OpenStore(dst)
                mustOK(t,e)
                plan:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",KeepLast:new(1)})
                if plan.HistoricalSelected!=n*(depth-2) || s.markMemo.Load()!=nil {
                    t.Fatal("missing history or idle memo",plan.HistoricalSelected)
                }
                ma3329Mode.Store(mode)
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                now:=time.Now()
                mustOK(t,s.ApplyHistoryPrune(&plan))
                ns:=time.Since(now).Nanoseconds()
                runtime.ReadMemStats(&b)
                if !plan.Applied||plan.VersionsPruned!=n*(depth-2)||plan.JournalFrames<1 {
                    t.Fatal("partial prune",plan.Applied,plan.VersionsPruned,plan.JournalFrames)
                }
                if g:=s.ns.gen;g==nil||!g.meta.Published||g.meta.Offset!=s.journal.writeOffset{
                    t.Fatal("no new checkpoint covers the measured prune")
                }
                openDump:=sha256.Sum256([]byte(nsDump(t,s)))
                mustOK(t,s.Close())
                journal:=sha256.Sum256(journalBytes(t,dst))
                s,e=OpenStore(dst)
                mustOK(t,e)
                defer s.Close()
                actual:=sha256.Sum256([]byte(nsDump(t,s)))
                if actual!=openDump{t.Fatal("live and reopened namespace differ")}
                if r==0&&arm==0{wantJournal,wantTree,frameCount=journal,actual,plan.JournalFrames}
                if journal!=wantJournal||actual!=wantTree||plan.JournalFrames!=frameCount{
                    t.Fatal("different physical journal bytes or logical namespace",r,arm)
                }
                if g:=s.ns.gen;g==nil||!g.meta.Published{
                    t.Fatal("checkpoint publish path not exercised")
                }
                api,sign:=newTestServerAndSignerFor(t,s)
                local:=httptest.NewServer(api)
                defer local.Close()
                for k:=0;k<n;k+=max(1,n/16){
                    key:=fmt.Sprintf("k/%04d",k)
                    req:=mustSignedRequest(t,sign,"GET",local.URL+"/b/"+key,nil)
                    resp,e:=local.Client().Do(req)
                    mustOK(t,e)
                    got,e:=io.ReadAll(resp.Body)
                    resp.Body.Close()
                    mustOK(t,e)
                    if resp.StatusCode!=http.StatusOK||!bytes.Equal(got,ma3329Payload(k,depth-1)){
                        t.Fatal("current signed data changed",k,resp.StatusCode)
                    }
                }
                t.Logf("MA3329 exact round=%d arm=%d selected=%d frames=%d ns=%d allocated=%d gc=%d journal=%x namespace=%x",r,arm,plan.HistoricalSelected,plan.JournalFrames,ns,b.TotalAlloc-a.TotalAlloc,b.NumGC-a.NumGC,journal,actual)
            })
        }
    }
}
