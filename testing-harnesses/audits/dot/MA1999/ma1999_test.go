package main

import (
 "bytes"
 "sync"
 "testing"
 "time"
)

func TestMA1999ColdVerifiedReadIndexBurst(t *testing.T){
 remote:=newDF22Remote(t)
 dir,_:=df38Setup(t,remote,"cold-index-burst",8,0)
 s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 defer s.Close()
 type input struct{body *remoteBody;path string;value *remoteReadIndex}
 var in []input
 for _,p:=range s.packSnap().packs{
  b:=remoteBodyAt(p.path);if b==nil||b.side.ReadIndexBytes==0{continue}
  x:=b.readIndex(p.path);if x==nil||len(x.entries)==0{t.Fatal("valid ordinary index missing")}
  in=append(in,input{b,p.path,x})
 }
 if len(in)<3{t.Fatal("need three ordinary digest-verified indexes",len(in))}
 for _,delay:=range []time.Duration{0,200*time.Microsecond}{
  ma1999OpenDelay.Store(int64(delay))
  for rep:=range 8{
   for step:=range 2{
    next:=(rep+step)%2!=0
    ma1999Coalesce.Store(next)
    c:=&remoteReadIndexes
    c.Lock();c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0;c.Unlock()
    start:=make(chan struct{})
    var arrived,wg sync.WaitGroup
    arrived.Add(24);wg.Add(24)
    before:=ma1999OpenCount.Load()
    for i:=range 24{
     go func(){
      defer wg.Done()
      x:=in[(i%3+rep)%len(in)]
      arrived.Done();<-start
      got:=x.body.readIndex(x.path)
      if got==nil||len(got.entries)!=len(x.value.entries) {
       t.Error("ordinary index differs");return
      }
      for j,r:=range got.entries{
       want:=x.value.entries[j]
       if r.off!=want.off||r.kind!=want.kind||!bytes.Equal(r.data,want.data){t.Error("verified parser output differs");return}
      }
     }()
    }
    arrived.Wait()
    then:=time.Now()
    close(start);wg.Wait()
    elapsed:=time.Since(then)
    opens:=ma1999OpenCount.Load()-before
    if next&&opens!=3{t.Fatalf("expected exactly three verified loads, got %d",opens)}
    t.Logf("MA1999 row delay_us=%d rep=%d coalesced=%t readers=24 keys=3 opens=%d wall_ns=%d",delay.Microseconds(),rep,next,opens,elapsed.Nanoseconds())
   }
  }
 }
 ma1999Coalesce.Store(false);ma1999OpenDelay.Store(0)
}
