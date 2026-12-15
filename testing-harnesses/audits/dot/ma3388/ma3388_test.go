package main

import (
 "fmt"
 "sync"
 "testing"
 "time"
)

func TestMA3388QuietAfterBusy(t *testing.T){
 df104LowDebtFloor(t,8<<10)
 for _,recheck:=range []bool{false,true}{
  t.Run(fmt.Sprintf("recheck=%t",recheck),func(t *testing.T){
    ma3388RecheckDebt.Store(recheck);defer ma3388RecheckDebt.Store(false)
    d:=t.TempDir()
    s,e:=OpenStore(d);mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","seed",[]byte("a"),"text/plain",nil);mustOK(t,e)
    mustOK(t,s.nsConsolidate(true))
    if !s.ns.auto||!s.ns.publish {t.Fatal("need automatic checkpoint")}
    // Arm one build between freeze and swap while later real signed-store
    // semantics (journal durability + in-memory application) remain active.
    reached,release:=make(chan struct{}),make(chan struct{})
    var hit,done sync.Once
    unblock:=func(){done.Do(func(){close(release)})}
    old:=testHook
    testHook=func(point string){
       if point==hookNamespaceCheckpointSynced{
         hit.Do(func(){close(reached);<-release})
       }
    }
    closed:=false; defer func(){unblock();s.ns.wg.Wait();testHook=old;if !closed{s.Close()}}()
    for i:=0;i<256;i++{
       select{case <-reached:goto frozen;default:}
       _,e=s.PutObject("b","hot",[]byte(fmt.Sprintf("a%d",i)),"text/plain",nil);mustOK(t,e)
    }
    select{case <-reached:case <-time.After(5*time.Second):t.Fatal("first checkpoint did not freeze")}
    frozen:
    for i:=0;i<480;i++{
       _,e=s.PutObject("b","hot",[]byte(fmt.Sprintf("b%d",i)),"text/plain",nil);mustOK(t,e)
       if i%16==15 {p:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",KeepLast:pruneKeep(1)});mustOK(t,s.ApplyHistoryPrune(&p))}
    }
    // End writes first. The worker finishing is the only remaining wake.
    unblock()
    s.ns.wg.Wait()
    end,sz:=df104Published(s)
    v:=s.journal.end.Load()
    suffix:=v-end
    t.Logf("MA3388 recheck=%t checkpoint=%d end=%d suffix=%d file=%d",recheck,end,v,suffix,sz)
    if recheck && suffix>=max(nsDebtFloor,sz){t.Fatal("quiet suffix still owes a checkpoint")}
    if !recheck && suffix<4*max(nsDebtFloor,sz){t.Fatal("stock did not retain a large unpaid suffix")}
    want:=nsDump(t,s)
    mustOK(t,s.Close());closed=true
    full,e:=openStore(d,false,false);mustOK(t,e);defer full.Close()
    if got:=nsDump(t,full);got!=want{t.Fatal("independent replay differs")}
  })
 }
 t.Log("MA3388 exact: covered prefix, quiet suffix, and independent full replay")
}
