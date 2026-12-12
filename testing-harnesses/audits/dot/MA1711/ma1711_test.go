package main

import(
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
func ma1711CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1711BinaryPolicyDryRun(t *testing.T){
 old:=smallObjectSegments
 defer func(){smallObjectSegments=old}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,packed:=range []bool{false,true}{
  t.Run(fmt.Sprint(packed),func(t *testing.T){
   smallObjectSegments=packed
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   const n=4096
   data:=func(i int)[]byte{if i%10<2{return []byte("same shared payload across two tier requests")};return []byte(fmt.Sprintf("valid preserved body %06d",i))}
   key:=func(i int)string{return fmt.Sprintf("%s/key-%06d",[]string{"cold","warm"}[i%2],i)}
   for i:=range n{
    if i%16==0{
     _,e=s.PutObject("b",key(i),[]byte(fmt.Sprintf("retained root %d",i)),"application/octet-stream",nil);mustOK(t,e)
    }
    _,e=s.PutObject("b",key(i),data(i),"application/octet-stream",nil);mustOK(t,e)
   }
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   rs:=tierResolver{}
   rs.rules[scopeCurrent]=[]resolvedRule{
    {bucket:"b",prefix:"cold/",rank:[2]int{2,5},t:tierCold},
    {bucket:"b",prefix:"warm/",rank:[2]int{2,5},t:tierWarm},
   }
   opt:=rebalanceOptions{TargetBytes:1<<20}
   plan:=func(binaryMode bool)(RebalanceResult,error){
    tg:=&tierTargets{}
    var rr reachabilityResult;var e error
    if binaryMode{
     tg.binary=map[[32]byte]chunkWant{}
     rr,e=s.reachabilityScanOpts(reachOpts{binaryObs:tg.binaryObserve(rs)})
    }else{
     tg.want=map[string]chunkWant{}
     rr,e=s.computeReachabilityObserved(false,tg.observer(rs))
    }
    if e!=nil{return RebalanceResult{},e}
    return s.rebalance(rr,tg,opt)
   }
   want,e:=plan(false);mustOK(t,e)
   if !want.LiveSetOK||!want.DryRun||want.ChunksPromotedBySharing==0||want.RootCounts["history"]==0{t.Fatal("invalid tier control",want.LiveSetOK,want.ChunksPromotedBySharing)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=ma1711CPU(t),time.Now()
     got,e:=plan(arm==1);ns,elapsed:=ma1711CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e);if !reflect.DeepEqual(want,got){t.Fatal("exact tier report differs",arm)}
     uri:="/b/"+key(n-1)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data(n-1)){t.Fatal("exact local read changed",w.Code)}
     t.Logf("MA1711 row packed=%v pair=%d arm=%d promotion=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",packed,pair,arm,got.ChunksPromotedBySharing,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed)
    }
   }
  })
 }
}
