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

func ma1706CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1706MaintenanceBinaryBoundary(t *testing.T){
 orig:=smallObjectSegments
 defer func(){smallObjectSegments=orig;ma1706Binary=false}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,packed:=range []bool{false,true}{
  t.Run(fmt.Sprint(packed),func(t *testing.T){
   smallObjectSegments=packed
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   const n=4096
   data:=func(k int)[]byte{return []byte(fmt.Sprintf("physical chunk bytes %d",k))}
   for i:=range n{
    _,e=s.PutObject("b",fmt.Sprintf("key-%06d",i),data(i),"application/octet-stream",nil);mustOK(t,e)
   }
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   raw,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   if !raw.OK()||raw.CurrentRootCount!=n{t.Fatal("invalid live set")}
   opt:=compactOptions{DryRun:true,TargetBytes:1<<20,MinBytes:1,Layout:layoutLocality}
   plan:=func()(CompactResult,error){return s.compactLive(raw.liveSet(),opt)}
   status:=func()(TierStatusResult,error){
    var rr reachabilityResult
    var e error
    if ma1706Binary{rr,e=s.reachabilityScan(false,nil)}else{rr,e=s.computeReachability(false)}
    if e!=nil{return TierStatusResult{},e}
    return s.tierStatus(rr)
   }
   ma1706Binary=false
   wantPlan,e:=plan();mustOK(t,e)
   wantStatus,e:=status();mustOK(t,e)
   if !packed && wantPlan.LocalityRanked!=n{t.Fatal("did not reach locality planning",wantPlan.LocalityRanked)}
   if packed && wantStatus.Tiers[0].PackCount==0{t.Fatal("no packed status input")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2;ma1706Binary=arm==1
     var a,b,c runtime.MemStats
     runtime.ReadMemStats(&a);cpu:=ma1706CPU(t);x,e:=plan();pCPU:=ma1706CPU(t)-cpu
     runtime.ReadMemStats(&b);cpu=ma1706CPU(t);mustOK(t,e); y,e:=status();sCPU:=ma1706CPU(t)-cpu
     runtime.ReadMemStats(&c);mustOK(t,e)
     if !reflect.DeepEqual(wantPlan,x)||!reflect.DeepEqual(wantStatus,y){t.Fatal("entire plan/status report changed")}
     uri:=fmt.Sprintf("/b/key-%06d",n-1)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data(n-1)){t.Fatal("native signed survivor differs",w.Code)}
     t.Logf("MA1706 row packed=%v pair=%d arm=%d compact_alloc=%d compact_cpu_ns=%d status_alloc=%d status_cpu_ns=%d",packed,pair,arm,b.TotalAlloc-a.TotalAlloc,pCPU,c.TotalAlloc-b.TotalAlloc,sCPU)
    }
   }
  })
 }
}
