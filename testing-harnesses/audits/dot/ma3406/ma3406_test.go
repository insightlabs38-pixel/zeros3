package main

import (
 "fmt"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA3406DefaultDebtWhileBusy(t *testing.T){
 if nsDebtFloor!=16<<20{t.Fatal("need production floor")}
 useProductionLayout(t)
 for _,follow:=range []bool{false,true}{
  t.Run(fmt.Sprintf("follow=%t",follow),func(t *testing.T){
    ma3388RecheckDebt.Store(follow);defer ma3388RecheckDebt.Store(false)
    d:=t.TempDir()
    s,e:=OpenStore(d);mustOK(t,e)
    closed:=false;defer func(){if !closed{s.Close()}}()
    mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","stable",[]byte("exact"),"text/plain",nil);mustOK(t,e)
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
    unblock()
    s.ns.wg.Wait()
    end,sz:=df104Published(s)
    v:=s.journal.end.Load()
    suffix:=v-end
    if follow {
      if suffix!=0||published.Load()!=2{t.Fatalf("follow-on did not settle exactly once: %d %d",suffix,published.Load())}
    }else if suffix<nsDebtFloor||published.Load()!=1{
      t.Fatalf("control did not retain busy debt: %d %d",suffix,published.Load())
    }
    t.Logf("MA3406 follow=%t cycles=%d checkpoints=%d checkpointBytes=%d journal=%d suffix=%d",follow,next,published.Load(),sz,v-initial,suffix)
    want:=nsDump(t,s)
    mustOK(t,s.Close());closed=true
    r,e:=OpenStore(d);mustOK(t,e);defer r.Close()
    if got:=nsDump(t,r);got!=want{t.Fatal("checkpoint replay differs")}
    p,e:=r.ListParts("b","kept",keep);mustOK(t,e)
    if len(p)!=1||p[0].size!=10{t.Fatal("retained part differs")}
    if v,e:=r.Verify(true);e!=nil||!v.OK(){t.Fatalf("verify: %v %+v",e,v.Issues)}
  })
 }
 t.Log("MA3406 exact: production-floor busy debt, existing checkpoint, retained part and deep verify")
}
