package main

import(
    "fmt"
    "reflect"
    "runtime"
    "sync"
    "testing"
    "time"
)

func TestMA3327StreamingPlanCheckpointOverlay(t *testing.T){
    defer ma3327Stream.Store(false)
    df100LowFloor(t)
    keys:=make([]string,384)
    for i:=range keys{keys[i]=fmt.Sprintf("g/%04d",i)}
    dir,s:=pruneFixture(t,keys,4)
    mustOK(t,s.nsPublishNow(1))
    mustOK(t,s.Close())
    var e error
    s,e=OpenStore(dir)
    mustOK(t,e)
    defer s.Close()
    if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("fixture lacked checkpoint history")}
    for i:=range 24{
        key:=keys[i*13]
        mustPutObject(t,s,"b",key,[]byte("overlay-"+key),"text/plain",nil)
    }
    for _,c:=range []struct{name string;opt historyPruneOptions}{
        {"none",historyPruneOptions{Bucket:"b",KeepLast:new(16)}},
        {"some",historyPruneOptions{Bucket:"b",Prefix:"g/",KeepLast:new(4)}},
        {"dense",historyPruneOptions{Bucket:"b",Prefix:"g/0",KeepLast:new(0)}},
        {"point",historyPruneOptions{Bucket:"b",Key:keys[123],KeepLast:new(2)}},
        {"absent",historyPruneOptions{Bucket:"not-yet-created",KeepLast:new(2)}},
        {"age",historyPruneOptions{Bucket:"b",KeepLast:new(1),OlderThan:time.Hour,Now:time.Now().Add(2*time.Hour)}},
    }{
        ma3327Stream.Store(false)
        want:=mustPrunePlan(t,s,c.opt)
        for round:=range 3{
            for arm:=range 3{
                ma3327Stream.Store(arm==1)
                runtime.GC()
                var a,b runtime.MemStats
                runtime.ReadMemStats(&a)
                now:=time.Now()
                got:=mustPrunePlan(t,s,c.opt)
                ns:=time.Since(now).Nanoseconds()
                runtime.ReadMemStats(&b)
                if !reflect.DeepEqual(got,want){t.Fatal("ordered metadata or counters changed",c.name,arm)}
                t.Logf("MA3327 sample shape=%s round=%d arm=%d selected=%d examined=%d ns=%d bytes=%d",c.name,round,arm,got.HistoricalSelected,got.HistoricalExamined,ns,b.TotalAlloc-a.TotalAlloc)
            }
        }
    }
    t.Log("MA3327 exact on-disk history and overlay, all six plans")
}
func TestMA3327WriterAfterCapturedPlan(t *testing.T){
    _,s:=pruneFixture(t,[]string{"a","c","d"},8)
    defer s.Close()
    opt:=historyPruneOptions{Bucket:"b",KeepLast:new(1)}
    prior:=mustPrunePlan(t,s,opt)
    hit,release:=make(chan struct{}),make(chan struct{})
    var once sync.Once
    h:=func(){once.Do(func(){close(hit);<-release})}
    ma3327Cut.Store(&h)
    defer ma3327Cut.Store(nil)
    ma3327Stream.Store(true)
    defer ma3327Stream.Store(false)
    type result struct{r HistoryPruneResult;e error}
    done:=make(chan result,1)
    go func(){r,e:=s.PlanHistoryPrune(opt);done<-result{r,e}}()
    <-hit
    _,e:=s.PutObject("b","d",[]byte("post-capture"),"",nil)
    close(release)
    mustOK(t,e)
    before:=<-done
    mustOK(t,before.e)
    if !reflect.DeepEqual(prior,before.r){t.Fatal("concurrent archival escaped pre-write view")}
    after:=mustPrunePlan(t,s,opt)
    if after.HistoricalSelected!=prior.HistoricalSelected+1{t.Fatal("fresh view lacks archived root")}
    t.Log("MA3327 exact captured ordering with a real later archive")
}
