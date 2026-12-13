package main
import("runtime";"testing";"time")
type epochProbe struct{ start func()uint64; done func(uint64); settle func(); inspect func()(uint64,int) }
func TestMA2565EpochWaits(t *testing.T){
 for _,name:=range []string{"stock-a","stock-b","candidate"}{
  t.Run(name,func(t *testing.T){
   for _,n:=range []int{1,128,8192}{
    var a stockFills;var b leanFills
    p:=epochProbe{a.start,a.done,a.settle,func()(uint64,int){a.mu.Lock();defer a.mu.Unlock();return a.epoch,a.wake}}
    if name=="candidate"{p=epochProbe{b.start,b.done,b.settle,func()(uint64,int){b.mu.Lock();defer b.mu.Unlock();return b.epoch,b.wake}}}
    p.settle() // empty scope retains exact epoch progression
    e:=p.start()
    for range n-1{if p.start()!=e{t.Fatal("unexpected earliest epoch")}}
    older,newer:=make(chan struct{}),make(chan struct{})
    go func(){p.settle();close(older)}()
    awaitEpoch:=func(want uint64){
     until:=time.Now().Add(3*time.Second)
     for {now,_:=p.inspect();if now==want{return};if time.Now().After(until){t.Fatal("settle failed to enter")};runtime.Gosched()}
    }
    awaitEpoch(e+1)
    e2:=p.start()
    go func(){p.settle();close(newer)}()
    awaitEpoch(e2+1)
    future:=p.start()
    for range n-1{p.done(e);runtime.Gosched()}
    _,partial:=p.inspect()
    select{case <-older:t.Fatal("older returned with an outstanding fill");default:}
    select{case <-newer:t.Fatal("newer returned with outstanding fills");default:}
    if name=="candidate"&&partial!=0{t.Fatalf("partial completions caused %d wakes",partial)}
    p.done(e)
    select{case <-older:case <-time.After(3*time.Second):t.Fatal("older waited for a later epoch")}
    select{case <-newer:t.Fatal("newer returned with its own outstanding fill");default:}
    p.done(e2)
    select{case <-newer:case <-time.After(3*time.Second):t.Fatal("newer waited for future epoch")}
    p.done(future)
    p.settle()
    _,total:=p.inspect()
    t.Logf("MA2565 arm=%s fills=%d partial_wakes=%d total_wakes=%d",name,n,partial,total)
   }
  })
 }
}
