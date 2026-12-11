package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma1689CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1689LooseGCLivenessHoldout(t *testing.T){
 defer func(){ma1683Trial=false;ma1684NoLeafPath=false}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 t.Setenv("ZEROS3_SMALL_OBJECT_STORAGE","loose")
 for _,l:=range []struct{live,stale int}{{4096,1024},{1024,4096}}{
  t.Run(fmt.Sprintf("live-%d",l.live),func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   for i:=range l.live{
    payload:=[]byte(fmt.Sprintf("live immutable object contents %09d",i))
    _,e=s.PutObject("b",fmt.Sprintf("object-%08d",i),payload,"application/octet-stream",nil);mustOK(t,e)
   }
   for i:=range l.stale{
    raw:=[]byte(fmt.Sprintf("unreferenced immutable object %09d",i))
    sum:=sha256.Sum256(raw)
    chunk:=s.chunkPath(sum)
    mustOK(t,os.MkdirAll(filepath.Dir(chunk),0700));mustOK(t,os.WriteFile(chunk,raw,0600))
    m:=buildManifestV1FromRefs([]chunkRef{{SHA256:hex.EncodeToString(sum[:]),Length:int64(len(raw))}},int64(len(raw)),sum,"e","application/octet-stream",nil)
    data,e:=s.marshalManifest(m);mustOK(t,e)
    mustOK(t,os.WriteFile(filepath.Join(dir,"manifests",m.ManifestUUID+".json"),data,0600))
   }
   mustOK(t,s.nsConsolidate(true))
   ma1683Trial,ma1684NoLeafPath=false,false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.CurrentRootCount!=l.live||want.ChunksReachable!=l.live||want.ChunksUnreachable!=l.stale||want.ManifestsUnreachable!=l.stale{
    t.Fatal("not a valid loose layout",want.CurrentRootCount,want.ChunksReachable,want.ChunksUnreachable,want.ManifestsUnreachable)
   }
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 3{
     arm:=(pair+step)%3
     ma1683Trial,ma1684NoLeafPath=arm>0,arm==2
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=ma1689CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1689CPU(t)-cpu
     runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !reflect.DeepEqual(want,got){t.Fatal("dry report differs",arm)}
     i:=l.live-1;uri:=fmt.Sprintf("/b/object-%08d",i)
     q:=httptest.NewRequest(http.MethodGet,uri,nil)
     signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),[]byte(fmt.Sprintf("live immutable object contents %09d",i))){t.Fatal("signed survivor differs",arm,w.Code)}
     t.Logf("MA1689 row live=%d stale=%d pair=%d arm=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",l.live,l.stale,pair,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,elapsed)
    }
   }
  })
 }
}
