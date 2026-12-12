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
func lr559CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestLR559ShareMaintenanceEvidence(t *testing.T){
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
   type result struct{G GCResult; T TierStatusResult}
   plan:=func(mode int)(result,int,int,error){
    var r result
    scans,usages:=0,0
    scan:=func()(reachabilityResult,error){scans++;return s.reachabilityScan(false,nil)}
    rr,e:=scan()
    if e!=nil{return r,scans,usages,e}
    usage:=func(rr reachabilityResult)func()[]packUsage{return func()[]packUsage{usages++;return s.packUsagesLive(rr.liveSet())}}
    used:=usage(rr)
    var u []packUsage
    if mode==2{u=used();used=func()[]packUsage{return u}}
    r.G,e=s.auditGCReport(false,rr,used)
    if e!=nil{return r,scans,usages,e}
    if mode==0{rr,e=scan();if e!=nil{return r,scans,usages,e};used=usage(rr)}
    r.T,e=s.auditTierStatus(rr,used)
    return r,scans,usages,e
   }
   want,_,_,e:=plan(0);mustOK(t,e)
   if !(want.G.LiveSetOK&&want.T.LiveSetOK&&want.G.HistoricalRootCount>0){t.Fatal("fixture is not an intact retained history")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 3{
     arm:=(pair+step)%3
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=lr559CPU(t),time.Now()
     got,scans,usages,e:=plan(arm);ns,elapsed:=lr559CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e);if !reflect.DeepEqual(want,got){t.Fatal("exact tier report differs",arm)}
     uri:="/b/"+key(n-1)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data(n-1)){t.Fatal("exact local read changed",w.Code)}
     if scans!=[3]int{2,1,1}[arm]||usages!=[3]int{2,2,1}[arm]{t.Fatalf("suppression of repeated stage not exercised: %d %d",scans,usages)}
     t.Logf("LR559 row packed=%v pair=%d arm=%d scans=%d usages=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",packed,pair,arm,scans,usages,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed)
    }
   }
  })
 }
}
