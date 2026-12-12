package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func lr566CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestLR566BlockStorageReadFrontier(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldWindow:=authPackWindows
 authPackWindows=false
 defer func(){authPackWindows=oldWindow}()
 textBytes,e:=os.ReadFile("../tmp/rev0-file0");mustOK(t,e)
 zip,e:=os.ReadFile("../tmp/rev0.zip");mustOK(t,e)
 for _,work:=range []struct{name string;data []byte}{
  {"text",textBytes},{"zip",zip},{"mixed",append(bytes.Clone(zip),textBytes[:1<<20]...)},
 }{
  for _,log:=range []uint8{0,12,13,14,15,16}{
   t.Run(fmt.Sprintf("%s/%d",work.name,log),func(t *testing.T){
    dir:=t.TempDir()
    s,e:=OpenStore(dir);mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","object",work.data,"application/octet-stream",nil);mustOK(t,e)
    mustOK(t,s.Close())
    b5Repack(t,dir,repackOptions{BlockLog:log})
    s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
    var encoded,allocated int64
    lz,blocked,raw:=0,0,0
    for _,p:=range s.packSnap().packs{
     if p.open{continue}
     f,e:=os.Stat(p.path);mustOK(t,e);encoded+=p.size;allocated+=f.Sys().(*syscall.Stat_t).Blocks*512
     _,entries,e:=verifyPackFile(p.path);mustOK(t,e)
     for _,r:=range entries{
      switch r.codec{case packCodecRaw:raw++;case packCodecBlocked:blocked++;case packCodecDeflate:lz++}
     }
    }
    h,signer:=newTestServerAndSignerFor(t,s)
    for _,n:=range []int64{4096,64<<10,512<<10}{
     var mem0,mem1 runtime.MemStats
     runtime.ReadMemStats(&mem0)
     cpu:=lr566CPU(t)
     calls,stored:=int64(0),int64(0)
     for i:=range 18{
      off:=(int64(i)*12243+1177)*(int64(len(work.data))-n)/221330
      s.purgeReadCaches()
      req:=httptest.NewRequest(http.MethodGet,"/b/object",nil)
      req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
      signTestRequest(t,req,signer,"/b/object","",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      a,b:=lr564PackCalls.Load(),lr564PackBytes.Load()
      h.ServeHTTP(w,req)
      calls+=lr564PackCalls.Load()-a;stored+=lr564PackBytes.Load()-b
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),work.data[off:off+n]){t.Fatalf("range %d + %d differs, status %d",off,n,w.Code)}
     }
     cpu=lr566CPU(t)-cpu
     runtime.ReadMemStats(&mem1)
     if calls==0||stored==0{t.Fatal("no native pack observations")}
     t.Logf("LR566 row cohort=%s log=%d size=%d pack=%d ext4=%d calls=%d bytes=%d cpu_ns=%d allocated=%d raw=%d blocked=%d deflate=%d signed=18",work.name,log,n,encoded,allocated,calls,stored,cpu,mem1.TotalAlloc-mem0.TotalAlloc,raw,blocked,lz)
    }
   })
  }
 }
}
