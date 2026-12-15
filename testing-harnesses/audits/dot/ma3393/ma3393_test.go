package main

import (
 "fmt"
 "runtime"
 "testing"
 "time"
)

func TestMA3393FirstTouchReplay(t *testing.T){
 useProductionLayout(t);defer ma3393ReserveReplay.Store(false)
 for _,n:=range []int{64,384}{
  for _,versions:=range []int{3,12}{
   t.Run(fmt.Sprintf("keys%d/versions%d",n,versions),func(t *testing.T){
     d:=t.TempDir()
     s,e:=OpenStore(d);mustOK(t,e)
     mustOK(t,s.CreateBucket("b"))
     fill:=func(tag string,rounds int){
       for j:=0;j<rounds;j++{for i:=0;i<n;i++{
          k:=fmt.Sprintf("k/%06d",i);payload:=[]byte(fmt.Sprintf("%s/%d/%d",tag,j,i))
          _,e:=s.PutObject("b",k,payload,"text/plain",nil);mustOK(t,e)
       }}
     }
     fill("prefix",versions)
     mustOK(t,s.nsConsolidate(true))
     base,_:=df104Published(s)
     if base<=0{t.Fatal("published table required")}
     fill("append",1)
     tail:=s.journal.end.Load()-base
     want:=nsDump(t,s);mustOK(t,s.Close())
     for r:=0;r<4;r++{
       for _,reserve:=range []bool{r%2!=0,r%2==0}{
         ma3393ReserveReplay.Store(reserve)
         runtime.GC()
         var a,b runtime.MemStats
         runtime.ReadMemStats(&a)
         now:=time.Now()
         opened,e:=OpenStoreShared(d);mustOK(t,e)
         dt:=time.Since(now)
         runtime.ReadMemStats(&b)
         if end,_:=df104Published(opened);end!=base{t.Fatalf("checkpoint not adopted: %d vs %d",end,base)}
         if got:=nsDump(t,opened);got!=want{t.Fatal("retained metadata or key state differs")}
         mustOK(t,opened.Close())
         t.Logf("MA3393 keys=%d prefixVersions=%d round=%d reserved=%t suffix=%d ns=%d bytes=%d allocs=%d",n,versions,r,reserve,tail,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
       }
     }
   })
  }
 }
 t.Log("MA3393 exact: published checkpoint, full appended history and four replay geometries")
}
