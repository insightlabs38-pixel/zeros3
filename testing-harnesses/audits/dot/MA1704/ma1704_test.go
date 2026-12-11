package main

import (
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma1704CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1704TieredHistoryHead(t *testing.T){
 defer func(){ma1702Blocks=false;ma1703Adaptive=false;ma1704Tiered=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,l:=range []struct{keys,history int}{{128,0},{128,4},{128,33},{256,129},{1024,700}}{
  nh:=l.history
  t.Run(fmt.Sprint(nh),func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   n:=l.keys
   key:=func(i int)string{return fmt.Sprintf("item-%05d",i)}
   body:=[]byte("current live bytes independent of historical cadence")
   for i:=range n{
    if i<nh{
     _,e=s.PutObject("b",key(i),[]byte(fmt.Sprintf("distinct retained prior history %d",i)),"application/octet-stream",nil);mustOK(t,e)
    }
    _,e=s.PutObject("b",key(i),body,"application/octet-stream",nil);mustOK(t,e)
   }
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   ma1702Blocks,ma1703Adaptive,ma1704Tiered=false,false,false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.HistoricalRootCount!=nh{t.Fatal("wrong native history count")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 3{
     arm:=(pair+step)%3;ma1702Blocks,ma1703Adaptive,ma1704Tiered=arm>0,arm==2,arm==2
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=ma1704CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     pCPU,elapsed:=ma1704CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !reflect.DeepEqual(want,got){t.Fatal("exact dry rows changed")}
     uri:="/b/"+key(n-1)
     r:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,r,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,r)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){t.Fatal("exact signed survivor changed",w.Code)}
     t.Logf("MA1704 row current=%d history=%d pair=%d arm=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",n,nh,pair,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,elapsed)
    }
   }
  })
 }
}
