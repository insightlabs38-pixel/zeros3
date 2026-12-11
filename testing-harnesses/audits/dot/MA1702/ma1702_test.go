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

func ma1702CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1702HistoryBlockHoldout(t *testing.T){
 defer func(){ma1702Blocks=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,lane:=range []string{"even","skew-and-snapshot"}{
  t.Run(lane,func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   key:=func(i int)string{return fmt.Sprintf("prefix/%06d/%016x",i,uint64(i)*0x9e3779b97f4a7c15)}
   body:=[]byte("verified live root under history control")
   const buckets,keys=3,640
   nHist:=0
   for j:=range buckets{
    bucket:=fmt.Sprintf("b%d",j);mustOK(t,s.CreateBucket(bucket))
    for i:=range keys{
     n:=3
     if lane!="even"{
      n=i%2;if i%19==0{n=29}
     }
     for v:=range n{
      _,e=s.PutObject(bucket,key(i),[]byte(fmt.Sprintf("prior %d/%d/%d",j,i,v)),"application/octet-stream",nil);mustOK(t,e)
      nHist++
     }
     _,e=s.PutObject(bucket,key(i),body,"application/octet-stream",nil);mustOK(t,e)
    }
   }
   snapCount:=0
   if lane!="even"{
    r,e:=s.captureSnapshotEntries("b0","");mustOK(t,e)
    mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b0",Entries:r}))
    snapCount=len(r)
   }
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   ma1702Blocks=false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.HistoricalRootCount!=nHist||want.CurrentRootCount!=buckets*keys||want.SnapshotRootCount!=snapCount{t.Fatal("invalid planned roots")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 8{
    for step:=range 2{
     arm:=(pair+step)%2;ma1702Blocks=arm==1
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=ma1702CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     ns,elapsed:=ma1702CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e);if !reflect.DeepEqual(want,got){t.Fatal("exact dry result differs")}
     for _,j:=range []int{0,buckets-1}{
      uri:=fmt.Sprintf("/b%d/%s",j,key(keys-1))
      q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
      w:=httptest.NewRecorder();h.ServeHTTP(w,q)
      if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){t.Fatal("exact signed survivor differs",w.Code)}
     }
     t.Logf("MA1702 row lane=%s history=%d snapshots=%d pair=%d arm=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d gc_runs=%d",lane,nHist,snapCount,pair,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed,b.NumGC-a.NumGC)
    }
   }
  })
 }
}
