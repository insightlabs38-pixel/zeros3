package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "runtime"
 "runtime/debug"
 "syscall"
 "testing"
 "time"
)

func ma1699CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1699BlockedHistoryEnumeration(t *testing.T){
 defer func(){ma1686Trial=false;ma1692History=false;ma1699Blocks=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,l:=range []struct{name string; buckets,keys,versions int}{{"history-heavy",2,768,5}}{
  t.Run(l.name,func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   key:=func(k int)string{return fmt.Sprintf("root/prefix-%08d-%016x",k,uint64(k)*0x9e3779b97f4a7c15)}
   body:=[]byte("identical live data for verified reachability")
   for j:=range l.buckets{
    bucket:=fmt.Sprintf("b%d",j);mustOK(t,s.CreateBucket(bucket))
    for k:=range l.keys{
     for v:=1;v<l.versions;v++{
      _,e=s.PutObject(bucket,key(k),[]byte(fmt.Sprintf("previous release %d",v)),"application/octet-stream",nil);mustOK(t,e)
     }
     _,e=s.PutObject(bucket,key(k),body,"application/octet-stream",nil);mustOK(t,e)
    }
   }
   s.sealSegments()
   mustOK(t,s.nsConsolidate(true))
   ma1686Trial,ma1692History=false,false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.CurrentRootCount!=l.buckets*l.keys||want.HistoricalRootCount!=(l.versions-1)*l.buckets*l.keys{t.Fatal("bad live roots baseline",want.CurrentRootCount,want.HistoricalRootCount)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for _,gcOn:=range []bool{true,false}{
   for pair:=range 8{
    for step:=range 3{
     arm:=(pair+step)%3;ma1686Trial,ma1692History,ma1699Blocks=true,arm>0,arm==2
     runtime.GC()
     var a,b runtime.MemStats
     if !gcOn{debug.SetGCPercent(-1)}
     runtime.ReadMemStats(&a)
     cpu,wall:=ma1699CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     took,ns:=time.Since(wall).Nanoseconds(),ma1699CPU(t)-cpu
     runtime.ReadMemStats(&b)
     if !gcOn{debug.SetGCPercent(72)}
     mustOK(t,e)
     if !reflect.DeepEqual(got,want){t.Fatal("different reachability report")}
     for _,j:=range []int{0,l.buckets-1}{
      uri:=fmt.Sprintf("/b%d/%s",j,key(l.keys-1))
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder();h.ServeHTTP(w,q)
      if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){t.Fatal("signed live root changed",w.Code)}
     }
     t.Logf("MA1699 row lane=%s gc_on=%v pair=%d arm=%d roots=%d history=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d phase_history_wall_ns=%d gc_runs=%d",l.name,gcOn,pair,arm,want.CurrentRootCount,want.HistoricalRootCount,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,took,ma1695HistoryNS,b.NumGC-a.NumGC)
    }
   }
   }
  })
 }
}
