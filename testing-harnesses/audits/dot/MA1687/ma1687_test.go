package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "runtime"
 "strings"
 "syscall"
 "testing"
 "time"
)

func ma1687CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1687ReachabilityPackedScratch(t *testing.T){
 defer func(){ma1687Trial=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,l:=range []struct{name string; buckets,keys,versions int}{{"dense",1,6144,1},{"retained",4,256,3},{"compressed",2,512,2}}{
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
     _,e=s.PutObject(bucket,key(k),body,"application/octet-stream",map[string]string{"note":strings.Repeat("verify-",170)});mustOK(t,e)
    }
   }
   s.sealSegments()
   if l.name=="compressed"{
    r,e:=s.computeReachability(false);mustOK(t,e)
    rep,e:=s.repack(r,repackOptions{TargetBytes:defaultPackTargetBytes,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    if !rep.LiveSetOK||rep.PacksRewritten==0{t.Fatal("recomputed pack fixtures not ready")}
   }
   mustOK(t,s.nsConsolidate(true))
   ma1687Trial=false
   r0,e:=s.computeReachability(false);mustOK(t,e)
   ma1687Trial=true
   r1,e:=s.computeReachability(false);mustOK(t,e)
   if !r0.OK()||!r1.OK()||!reflect.DeepEqual(r0.ReferencedManifests,r1.ReferencedManifests)||!reflect.DeepEqual(r0.ManifestSHA,r1.ManifestSHA){t.Fatal("exact retained manifest verdicts differ")}
   ma1687Trial=false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.CurrentRootCount!=l.buckets*l.keys||want.HistoricalRootCount!=(l.versions-1)*l.buckets*l.keys{t.Fatal("bad live roots baseline",want.CurrentRootCount,want.HistoricalRootCount)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2;ma1687Trial=arm==1
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     cpu,wall:=ma1687CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     took,ns:=time.Since(wall).Nanoseconds(),ma1687CPU(t)-cpu
     runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !reflect.DeepEqual(got,want){t.Fatal("different reachability report")}
     for _,j:=range []int{0,l.buckets-1}{
      uri:=fmt.Sprintf("/b%d/%s",j,key(l.keys-1))
      q:=httptest.NewRequest(http.MethodGet,uri,nil)
      signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder();h.ServeHTTP(w,q)
      if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){t.Fatal("signed live root changed",w.Code)}
     }
     t.Logf("MA1687 row lane=%s pair=%d arm=%d roots=%d history=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",l.name,pair,arm,want.CurrentRootCount,want.HistoricalRootCount,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,took)
    }
   }
  })
 }
}
