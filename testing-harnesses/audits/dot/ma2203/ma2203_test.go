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

func TestMA2203SignedRemoteDiskWriteScratch(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 defer ma2203Mode.Store(0)
 dir,bodies,_:=df23DiskStore(t,64<<20)
 var keys []string
 for k:=range bodies{keys=append(keys,k)}
 slices.Sort(keys)
 var wantSnap [32]byte
 for rep:=range 9{
  for arm:=range 4{
   mode:=(rep+arm)%4
   ma2203ResetScratch(int32(mode))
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
    t.Logf("MA2203 row rep=%d mode=%d phase=%d signed=%d writes=%d hits=%d get_bytes=%d scratch_new=%d scratch_idle=%d alloc=%d wall=%d",rep,mode,phase,len(keys),d.DiskWrites,d.DiskHits,d.GetBytes,ma2203News.Load(),len(ma2203Free),tail[phase].TotalAlloc-head[phase].TotalAlloc,wall[phase])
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
