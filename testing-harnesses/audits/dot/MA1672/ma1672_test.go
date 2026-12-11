package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "runtime"
 "slices"
 "strings"
 "sync"
 "syscall"
 "testing"
 "time"
)
func ma1672CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func ma1672P95(x []int64)int64{
 if len(x)==0{return 0}
 slices.Sort(x)
 return x[(len(x)*95+99)/100-1]
}
func TestMA1672SignedPeerLatency(t *testing.T){
 defer func(){ma1669Parallel=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 body:=[]byte("exact peer response under list pressure")
 for i:=range 2300{
  if i>0&&i%128==0{s.sealSegments()}
  _,e=s.PutObject("b",fmt.Sprintf("p/item-%05d",i),body,"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.nsConsolidate(true));mustOK(t,s.Close())
 s,e=openStore(root,false,true);mustOK(t,e);defer s.Close()
 h,signer:=newTestServerAndSignerFor(t,s)
 const list="/b?list-type=2&max-keys=1000"
 const get="/b/p/item-02299"
 q:=func(uri string)*httptest.ResponseRecorder{
  req:=httptest.NewRequest(http.MethodGet,uri,nil)
  path,raw,_:=strings.Cut(uri,"?")
  signTestRequest(t,req,signer,path,raw,nil,time.Now(),nil)
  w:=httptest.NewRecorder();h.ServeHTTP(w,req)
  return w
 }
 base:=q(list);if base.Code!=200{t.Fatal(base.Code)}
 want:=sha256.Sum256(base.Body.Bytes())
 // All cohorts have the same number of requests in both arms.
 for _,l:=range []struct{name string;clients,getters int}{
  {"single",1,0},{"two-list",2,0},{"eight-list",8,0},{"mixed-peers",8,6},
 }{
  for pair:=range 7{
   for step:=range 2{
    arm:=(pair+step)%2;ma1669Parallel=arm==1
    const n=12
    start:=make(chan struct{})
    var wg sync.WaitGroup
    times:=make([][n]int64,l.clients)
    bad:=make([]int,l.clients)
    for j:=range l.clients{
     wg.Go(func(){
      uri:=list
      if j<l.getters{uri=get}
      <-start
      for k:=range n{
       b:=time.Now();w:=q(uri);times[j][k]=time.Since(b).Nanoseconds()
       if w.Code!=200 || (uri==list && sha256.Sum256(w.Body.Bytes())!=want) || (uri==get && !bytes.Equal(w.Body.Bytes(),body)){bad[j]++}
      }
     })
    }
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    cpu,wall:=ma1672CPU(t),time.Now()
    close(start);wg.Wait()
    elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1672CPU(t)-cpu
    runtime.ReadMemStats(&b)
    var one,two []int64
    for j,x:=range times{
     if bad[j]>0{t.Fatal("exact signed output changed",j,bad[j])}
     if j<l.getters{two=append(two,x[:]...)}else{one=append(one,x[:]...)}
    }
    t.Logf("MA1672 row lane=%s pair=%d arm=%d requests=%d list_p95_ns=%d get_p95_ns=%d alloc=%d cpu_ns=%d wall_ns=%d",l.name,pair,arm,n*l.clients,ma1672P95(one),ma1672P95(two),b.TotalAlloc-a.TotalAlloc,pCPU,elapsed)
   }
  }
 }
}
