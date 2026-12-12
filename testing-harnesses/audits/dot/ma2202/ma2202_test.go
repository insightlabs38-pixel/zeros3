//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)

func TestMA2202SignedRemoteDiskAbsentFile(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 defer ma2202Fast.Store(false)
 dir,bodies,_:=df23DiskStore(t,64<<20)
 var keys []string
 for k:=range bodies{keys=append(keys,k)}
 slices.Sort(keys)
 var wantSnap [32]byte
 for rep:=range 7{
  for arm:=range 2{
   mode:=(rep+arm)%2
   ma2202Fast.Store(mode!=0)
   cdir:=filepath.Join(dir,remoteDiskCacheDir)
   closeRemoteStore(dir)
   mustOK(t,os.RemoveAll(cdir))
   s,rs:=df23Restart(t,dir)
   svc,signer:=newTestServerAndSignerFor(t,s)
   srv:=httptest.NewServer(svc)
   var head,tail [2]runtime.MemStats
   var wall [2]int64
   for phase:=range 2{
    if phase==1{
     srv.Close();s.Close()
     s,rs=df23Restart(t,dir)
     svc,signer=newTestServerAndSignerFor(t,s)
     srv=httptest.NewServer(svc)
    }
    runtime.GC()
    prior:=rs.snapshot()
    ma2202OpenAttempts.Store(0);ma2202NotFound.Store(0);ma2202Skipped.Store(0)
    runtime.ReadMemStats(&head[phase])
    now:=time.Now()
    var wg sync.WaitGroup
    for _,key:=range keys {
     req:=mustSignedRequest(t,signer,http.MethodGet,srv.URL+"/b/"+key,nil)
     lo,hi:=8721,565781
     req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,hi-1))
     wg.Go(func(){
      rsp,e:=srv.Client().Do(req)
      if e!=nil {t.Error(e);return}
      buf,e:=io.ReadAll(rsp.Body);rsp.Body.Close()
      if e!=nil||rsp.StatusCode!=http.StatusPartialContent||!bytes.Equal(buf,bodies[key][lo:hi]) {t.Error("exact cache lifecycle range",key,e)}
     })
    }
    wg.Wait()
    wall[phase]=time.Since(now).Nanoseconds()
    runtime.ReadMemStats(&tail[phase])
    deadline:=time.Now().Add(2*time.Second)
    for rs.ahead.Load()!=0 && time.Now().Before(deadline){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0{t.Fatal("remote prefetch did not quiesce")}
    d:=remoteStatsDelta(rs.snapshot(),prior)
    if phase==0&&(d.DiskWrites==0||d.Gets==0){t.Fatal("expected actual cold fill and disk writes",d)}
    if phase==1&&(d.DiskHits==0||d.Gets!=0){t.Fatal("expected disk hits and zero origin GETs after restart",d)}
    if phase==0 && mode==1 && ma2202Skipped.Load()==0 {t.Fatal("absent cache file did not exercise the run-level negative result")}
    if phase==1 && ma2202Skipped.Load()!=0{t.Fatal("warm cache touched negative path unexpectedly")}
    t.Logf("MA2202 row rep=%d mode=%d phase=%d signed=%d writes=%d hits=%d get_bytes=%d opens=%d absent=%d skipped=%d alloc=%d wall=%d",rep,mode,phase,len(keys),d.DiskWrites,d.DiskHits,d.GetBytes,ma2202OpenAttempts.Load(),ma2202NotFound.Load(),ma2202Skipped.Load(),tail[phase].TotalAlloc-head[phase].TotalAlloc,wall[phase])
   }
   srv.Close();s.Close()
   files,e:=filepath.Glob(filepath.Join(cdir,"*.rpc"));mustOK(t,e)
   h:=sha256.New()
   for _,file:=range files{
    io.WriteString(h,filepath.Base(file))
    f,e:=os.Open(file);mustOK(t,e);_,e=io.Copy(h,f);mustOK(t,e);mustOK(t,f.Close())
   }
   if len(files)==0{t.Fatal("missing cache files")}
   got:=[32]byte(h.Sum(nil))
   if rep==0&&arm==0{wantSnap=got}else if got!=wantSnap{t.Fatalf("cache image mismatch rep=%d arm=%d %x vs %x",rep,arm,got,wantSnap)}
  }
 }
}
