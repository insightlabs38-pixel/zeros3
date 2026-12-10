package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "runtime"
 "testing"
 "time"
)

func TestMA716NamespaceFirstUse(t *testing.T) {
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
   for round:=range 5{
    arms:=[]bool{false,true,false};if round%2!=0{arms=[]bool{true,false,true}}
    for slot,cp:=range arms{
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     var journal, inventory time.Duration
     ma716OpenPhase=func(name string,d time.Duration){if name=="journal"{journal=d};if name=="segments_and_packs"{inventory=d}}
     c,at:=df61CPU(),time.Now()
     x,e:=openStore(root,false,cp)
     wall,cpu:=time.Since(at),df61CPU()-c
     runtime.ReadMemStats(&b)
     mustOK(t,e);mustOK(t,x.Degraded())
     p,r,z:=x.packTotals()
     if (x.ns.gen!=nil)!=cp||p!=wantP||r!=wantR||z!=wantB{t.Fatal("timed lane drift")}
     ma716OpenPhase=nil
     if journal<=0||inventory<=0{t.Fatal("missing phase measurement")}
     key:=(round*173+137)%(keys-22)
     name:=fmt.Sprintf("k/%05d",key)
     begin:=time.Now()
     _,body,err:=x.GetObject("b",name)
     get:=time.Since(begin)
     mustOK(t,err)
     if !bytes.Equal(body,p1cBody(history*keys+key,256)){t.Fatal("first GET bytes")}
     begin=time.Now()
     page,err:=x.ListObjectsV2("b","k/","",name,20)
     list:=time.Since(begin)
     mustOK(t,err)
     if len(page.contents)!=20||!page.truncated{t.Fatal("first list shape")}
     for i,v:=range page.contents{if v.key!=fmt.Sprintf("k/%05d",key+1+i){t.Fatalf("first list key %q",v.key)}}
     t.Logf("MA716 history=%d round=%d slot=%d checkpoint=%t cpu_us=%d open_us=%d journal_us=%d inventory_us=%d first_get_us=%d first_list_us=%d cumulative_us=%d open_alloc_B=%d packs=%d records=%d",history,round,slot,cp,cpu.Microseconds(),wall.Microseconds(),journal.Microseconds(),inventory.Microseconds(),get.Microseconds(),list.Microseconds(),(wall+get+list).Microseconds(),b.TotalAlloc-a.TotalAlloc,p,r)
     mustOK(t,x.Close())
    }
   }
  })
 }
}
