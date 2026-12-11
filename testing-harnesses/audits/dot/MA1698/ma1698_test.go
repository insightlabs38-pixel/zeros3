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
 "strings"
 "syscall"
 "testing"
 "time"
)
func ma1698CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1698GCAllocationPortfolio(t *testing.T){
 orig:=smallObjectSegments
 defer func(){smallObjectSegments=orig;ma1683Trial=false;ma1684NoLeafPath=false;ma1686Trial=false;ma1687Trial=false;ma1694Stack=false}()
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,l:=range []struct{live,stale int;packed bool}{{4096,1024,true},{4096,1024,false}}{
  t.Run(fmt.Sprintf("packed-%v",l.packed),func(t *testing.T){
   smallObjectSegments=l.packed
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   for i:=range l.live{
    payload:=[]byte(fmt.Sprintf("live immutable object contents %09d",i))
    _,e=s.PutObject("b",fmt.Sprintf("object-%08d",i),payload,"application/octet-stream",map[string]string{"annotation":strings.Repeat("live",220)});mustOK(t,e)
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
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   ma1683Trial,ma1684NoLeafPath,ma1686Trial,ma1687Trial,ma1694Stack=false,false,false,false,false
   want,e:=s.gcOffline(false);mustOK(t,e)
   if !want.LiveSetOK||want.CurrentRootCount!=l.live||(!l.packed&&want.ChunksReachable!=l.live)|| (l.packed&&want.PackSummary.PackCount==0)||want.ChunksUnreachable!=l.stale||want.ManifestsUnreachable!=l.stale{
    t.Fatal("not a valid loose layout",want.CurrentRootCount,want.ChunksReachable,want.ChunksUnreachable,want.ManifestsUnreachable)
   }
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 2{
     arm:=(pair+step)%2
     ma1683Trial,ma1684NoLeafPath,ma1686Trial,ma1687Trial,ma1694Stack=arm>0,arm>0,arm>0,arm>0,arm>0
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=ma1698CPU(t),time.Now()
     got,e:=s.gcOffline(false)
     elapsed,pCPU:=time.Since(wall).Nanoseconds(),ma1698CPU(t)-cpu
     runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !reflect.DeepEqual(want,got){t.Fatal("dry report differs",arm)}
     i:=l.live-1;uri:=fmt.Sprintf("/b/object-%08d",i)
     q:=httptest.NewRequest(http.MethodGet,uri,nil)
     signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),[]byte(fmt.Sprintf("live immutable object contents %09d",i))){t.Fatal("signed survivor differs",arm,w.Code)}
     t.Logf("MA1698 row packed=%v live=%d stale=%d pair=%d arm=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",l.packed,l.live,l.stale,pair,arm,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pCPU,elapsed)
    }
   }
  })
 }
}
