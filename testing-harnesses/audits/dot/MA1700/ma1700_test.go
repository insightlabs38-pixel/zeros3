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

func ma1700CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1700ReachabilityVerdictBlockLifetime(t *testing.T){
 oldBlock:=reachBlock
 defer func(){ma1700Blocks=false;reachBlock=oldBlock}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,l:=range []struct{name string; main,shared,block int}{{"natural",35072,0,32768},{"sparse-repeat",6144,512,512},{"many-repeat",4096,2048,512}}{
  t.Run(l.name,func(t *testing.T){
   reachBlock=l.block
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"));mustOK(t,s.CreateBucket("pinned"))
   body:=[]byte("current live content across verified verdict blocks")
   for i:=range l.main{
    _,e=s.PutObject("b",fmt.Sprintf("item-%06d",i),body,"application/octet-stream",nil);mustOK(t,e)
   }
   for i:=range l.shared{
    _,e=s.PutObject("pinned",fmt.Sprintf("history-%06d",i),[]byte(fmt.Sprintf("pinned unique object %d",i)),"application/octet-stream",nil);mustOK(t,e)
   }
   if l.shared>0{
    entries,e:=s.captureSnapshotEntries("pinned","");mustOK(t,e)
    mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"pinned",Entries:entries}))
   }
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   ma1700Blocks=false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.CurrentRootCount!=l.main+l.shared||want.SnapshotRootCount!=l.shared{t.Fatal("invalid block fixture")}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 5{
    for step:=range 2{
     arm:=(pair+step)%2;ma1700Blocks=arm==1
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=ma1700CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     ns,elapsed:=ma1700CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e);if !reflect.DeepEqual(want,got){t.Fatal("exact GC report changed")}
     uri:=fmt.Sprintf("/b/item-%06d",l.main-1)
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),body){t.Fatal("exact signed survivor differs",w.Code)}
     t.Logf("MA1700 row lane=%s roots=%d repeated=%d block=%d arm=%d pair=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",l.name,l.main+l.shared,l.shared,l.block,arm,pair,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed)
    }
   }
  })
 }
}
