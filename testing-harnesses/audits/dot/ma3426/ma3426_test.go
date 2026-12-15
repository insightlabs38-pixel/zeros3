package main

import (
 "fmt"
 "net/http/httptest"
 "os"
 "runtime"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA3426PriceFullNamespace(t *testing.T){
 if nsDebtFloor!=16<<20{t.Fatal("need production floor")}
 useProductionLayout(t)
 rounds,stockRows,opens:=3,4096,8
 if os.Getenv("MA3426_RACE")=="1"{rounds,stockRows,opens=1,768,3}
 for round:=0;round<rounds;round++{
 for _,follow:=range []bool{round%2!=0,round%2==0}{
  t.Run(fmt.Sprintf("round=%d/follow=%t",round,follow),func(t *testing.T){
    ma3388RecheckDebt.Store(follow);defer ma3388RecheckDebt.Store(false)
    d:=t.TempDir()
    s,e:=OpenStore(d);mustOK(t,e)
    closed:=false;defer func(){if !closed{s.Close()}}()
    mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","stable",[]byte("exact"),"text/plain",nil);mustOK(t,e)
    put:=func(i int)string{return fmt.Sprintf("known exact body %05d",i)}
    for i:=0;i<stockRows;i++{
       _,e:=s.PutObject("b",fmt.Sprintf("keep/%05d",i),[]byte(put(i)),"text/plain",nil);mustOK(t,e)
    }
    s.ns.wg.Wait()
    keep,e:=s.CreateMultipartUpload("b","kept","text/plain",nil);mustOK(t,e)
    _,e=s.UploadPart("b","kept",keep,1,[]byte("still here"));mustOK(t,e)
    mustOK(t,s.nsConsolidate(true))
    initial,_:=df104Published(s)
    if initial<=0||!s.ns.auto||!s.ns.publish{t.Fatal("need actual published store")}
    reached,release:=make(chan struct{}),make(chan struct{})
    var first,once sync.Once
    unblock:=func(){once.Do(func(){close(release)})}
    var published atomic.Int64
    old:=testHook
    testHook=func(point string){
       if point==hookNamespaceCheckpointSynced{first.Do(func(){close(reached);<-release})}
       if point==hookNamespaceSwapped{published.Add(1)}
    }
    defer func(){unblock();s.ns.wg.Wait();testHook=old}()
    metadata:=map[string]string{"label":strings.Repeat("x",1536)}
    next:=0
    burst:=func(delta int64){
       before:=s.journal.end.Load()
       for j:=0;j<18000&&s.journal.end.Load()-before<delta;j++ {
         next++
         key:=fmt.Sprintf("mpu/%07d",next)
         id,e:=s.CreateMultipartUpload("b",key,"text/plain",metadata);mustOK(t,e)
         mustOK(t,s.AbortMultipartUpload("b",key,id))
       }
       if s.journal.end.Load()-before<delta{t.Fatal("did not drive exact debt volume")}
    }
    burst(nsDebtFloor+(256<<10))
    select{case <-reached:case <-time.After(6*time.Second):t.Fatal("first generation did not reach controlled pause")}
    burst(nsDebtFloor+(256<<10))
    settleStart:=time.Now()
    unblock()
    s.ns.wg.Wait()
    settleNS:=time.Since(settleStart).Nanoseconds()
    end,sz:=df104Published(s)
    v:=s.journal.end.Load()
    suffix:=v-end
    if follow {
      if suffix!=0||published.Load()!=2{t.Fatalf("follow-on did not settle exactly once: %d %d",suffix,published.Load())}
    }else if suffix<nsDebtFloor||published.Load()!=1{
      t.Fatalf("control did not retain busy debt: %d %d",suffix,published.Load())
    }
    t.Logf("MA3426 follow=%t cycles=%d checkpoints=%d checkpointBytes=%d journal=%d suffix=%d",follow,next,published.Load(),sz,v-initial,suffix)
    want:=nsDump(t,s)
    mustOK(t,s.Close());closed=true
    runtime.GC()
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before)
    openStart:=time.Now()
    for i:=0;i<opens;i++{
       r,e:=OpenStoreShared(d);mustOK(t,e);mustOK(t,r.Close())
    }
    openNS:=time.Since(openStart).Nanoseconds()
    runtime.ReadMemStats(&after)
    t.Logf("MA3426 price round=%d follow=%t rows=%d checkpointBytes=%d settleNS=%d opens=%d openNS=%d openAlloc=%d suffix=%d",round,follow,stockRows,sz,settleNS,opens,openNS,after.TotalAlloc-before.TotalAlloc,suffix)
    o,e:=OpenStoreShared(d);mustOK(t,e)
    if got:=nsDump(t,o);got!=want{t.Fatal("shared snapshot differs")}
    creds:=Credentials{AccessKeyID:"audit",SecretAccessKey:"audit-secret"}
    const region="us-east-1"
    ts:=httptest.NewServer(NewServer(o,creds,region))
    for i:=0;i<stockRows;i+=stockRows/16{
       got:=getSyncObjectBytes(t,ts,creds,region,"b",fmt.Sprintf("keep/%05d",i))
       if string(got)!=put(i){t.Fatal("signed reopened body differs")}
    }
    ts.Close();mustOK(t,o.Close())
    r,e:=OpenStore(d);mustOK(t,e);defer r.Close()
    if got:=nsDump(t,r);got!=want{t.Fatal("owner checkpoint replay differs")}
    p,e:=r.ListParts("b","kept",keep);mustOK(t,e)
    if len(p)!=1||p[0].size!=10{t.Fatal("retained part differs")}
    if v,e:=r.Verify(true);e!=nil||!v.OK(){t.Fatalf("verify: %v %+v",e,v.Issues)}
  })
 }
 }
 t.Log("MA3426 exact: production-floor busy debt, existing checkpoint, retained part and deep verify")
}
