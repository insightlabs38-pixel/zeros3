package main

import (
 "crypto/sha256"
 "fmt"
 "runtime"
 "testing"
 "time"
)

func TestMA715NamespaceOpen(t *testing.T) {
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
   for round:=range 7{
    arms:=[]bool{false,true,false};if round%2!=0{arms=[]bool{true,false,true}}
    for slot,cp:=range arms{
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     c,at:=df61CPU(),time.Now()
     x,e:=openStore(root,false,cp)
     wall,cpu:=time.Since(at),df61CPU()-c
     runtime.ReadMemStats(&b)
     mustOK(t,e);mustOK(t,x.Degraded())
     p,r,z:=x.packTotals()
     if (x.ns.gen!=nil)!=cp||p!=wantP||r!=wantR||z!=wantB{t.Fatal("timed lane drift")}
     t.Logf("MA715 history=%d round=%d slot=%d checkpoint=%t cpu_us=%d wall_us=%d alloc_B=%d packs=%d records=%d pack_bytes=%d",history,round,slot,cp,cpu.Microseconds(),wall.Microseconds(),b.TotalAlloc-a.TotalAlloc,p,r,z)
     mustOK(t,x.Close())
    }
   }
  })
 }
}
