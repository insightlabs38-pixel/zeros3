package main

import (
 "crypto/sha256"
 "fmt"
 "runtime"
 "runtime/metrics"
 "testing"
 "time"
)

func TestMA717ListFirstUse(t *testing.T) {
 const keys=1500
 for _,history:=range []int{0,3}{
  t.Run(fmt.Sprintf("history_%d",history),func(t *testing.T){
   root:=t.TempDir()
   w,e:=openStore(root,true,true);mustOK(t,e)
   mustOK(t,w.CreateBucket("b"))
   for n:=0;n<=history;n++{
    for k:=range keys{
     payload:=p1cBody(n*keys+k,256)
     _,e:=w.PutObject("b",fmt.Sprintf("k/%05d",k),payload,"application/octet-stream",nil);mustOK(t,e)
    }
   }
   w.sealSegments()
   mustOK(t,w.nsConsolidate(true))
   _,e=w.PutObject("b","tail",[]byte("retained suffix"),"",nil);mustOK(t,e)
   w.sealSegments()
   mustOK(t,w.Close())
   var digest [32]byte
   wantP,wantR:=0,0
   var wantB int64
   for _,cp:=range []bool{false,true}{
    v,e:=openStore(root,false,cp);mustOK(t,e);mustOK(t,v.Degraded())
    if (v.ns.gen!=nil)!=cp{t.Fatalf("checkpoint lane %t unexpectedly has generation %t",cp,v.ns.gen!=nil)}
    n,h:=nsCounts(t,v);if n!=keys+1||h!=keys*history{t.Fatalf("counts %d,%d",n,h)}
    d:=sha256.Sum256([]byte(nsDump(t,v)))
    p,r,b:=v.packTotals()
    if !cp {digest,wantP,wantR,wantB=d,p,r,b; if p==0||r==0{t.Fatal("no stable pack inventory")}} else if d!=digest||p!=wantP||r!=wantR||b!=wantB{t.Fatal("namespace or inventory mismatch")}
    _,body,e:=v.GetObject("b","tail");mustOK(t,e);if string(body)!="retained suffix"{t.Fatal("tail differs")}
    mustOK(t,v.Close())
   }
   gcSample:=[]metrics.Sample{{Name:"/gc/cycles/total:gc-cycles"},{Name:"/cpu/classes/gc/mark/assist:cpu-seconds"}}
   sample:=func()(uint64,float64){metrics.Read(gcSample);return gcSample[0].Value.Uint64(),gcSample[1].Value.Float64()}
   for round:=range 8 {
    for _,mode:=range []string{"immediate","after-get","after-gc"} {
     arms:=[]bool{false,true};if round%2!=0{arms=[]bool{true,false}}
     for slot,cp:=range arms{
      runtime.GC()
      x,e:=openStore(root,false,cp);mustOK(t,e);mustOK(t,x.Degraded())
      p,r,z:=x.packTotals()
      if (x.ns.gen!=nil)!=cp||p!=wantP||r!=wantR||z!=wantB{t.Fatal("lane drift")}
      key:=(round*449+137)%(keys-22)
      name:=fmt.Sprintf("k/%05d",key)
      if mode=="after-get"{_,got,e:=x.GetObject("b",name);mustOK(t,e);if sha256.Sum256(got)!=sha256.Sum256(p1cBody(history*keys+key,256)){t.Fatal("bad GET")}}
      if mode=="after-gc"{runtime.GC()}
      for rep:=range 3{
       c0,a0:=sample()
       begin:=time.Now()
       page,e:=x.ListObjectsV2("b","k/","",name,20)
       wall:=time.Since(begin)
       c1,a1:=sample()
       mustOK(t,e)
       if len(page.contents)!=20||!page.truncated{t.Fatal("list wrong shape")}
       for i,v:=range page.contents{if v.key!=fmt.Sprintf("k/%05d",key+1+i){t.Fatalf("list key %q",v.key)}}
       t.Logf("MA717 history=%d round=%d mode=%s slot=%d checkpoint=%t repeat=%d key=%d wall_ns=%d gc_cycles=%d gc_assist_ns=%.0f",history,round,mode,slot,cp,rep,key,wall.Nanoseconds(),c1-c0,(a1-a0)*1e9)
      }
      mustOK(t,x.Close())
     }
    }
   }
  })
 }
}
