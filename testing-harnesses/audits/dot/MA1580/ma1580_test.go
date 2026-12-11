package main

import(
 "bytes"
 "compress/gzip"
 "debug/elf"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func ma1580CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1580PersistentHoleRTT(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1580_WORKSPACE")
 old,oldDisk,oldBridge:=remoteCacheBytes,remoteDiskCacheBytes,ma1580Bridge
 defer func(){remoteCacheBytes,remoteDiskCacheBytes,ma1580Bridge=old,oldDisk,oldBridge}()
 read:=func(name string,expand bool,n int64)[]byte{
  f,e:=os.Open(filepath.Join(root,name));mustOK(t,e);defer f.Close()
  var rd io.Reader=f
  if expand{g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close();rd=g}
  b,e:=io.ReadAll(io.LimitReader(rd,n));mustOK(t,e)
  if len(b)<1<<20{t.Fatal("short fixture",name,len(b))}
  return b
 }
 ef,e:=elf.Open(filepath.Join(runtime.GOROOT(),"pkg/tool",runtime.GOOS+"_"+runtime.GOARCH,"compile"));mustOK(t,e)
 elfData:=make([]byte,2<<20)
 _,e=ef.Section(".text").ReadAt(elfData,2<<20);mustOK(t,e)
 mustOK(t,ef.Close())
 bodies:=map[string][]byte{
  "libpng":read("lr442/inputs/libpng-1.6.51.tar.gz",true,4<<20),
  "jq":read("lr442/inputs/jq-1.8.1.tar.gz",true,4<<20),
  "compiler":elfData,
  "raw-archive":read("ma1510/corpus/ffmpeg-7.1.6.tar.xz",false,2<<20),
 }
 keys:=[]string{"jq","libpng","compiler","raw-archive"}
 origin:=newDF22Remote(t)
 dirs:=map[uint8]string{}
 for _,log:=range []uint8{16,14}{
  dir:=t.TempDir()
  dirs[log]=dir
  s,e:=OpenStore(dir);mustOK(t,e)
  b5PutAll(t,s,bodies);mustOK(t,s.Close())
  _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  b5Repack(t,dir,repackOptions{Tier:"cold",BlockLog:log})
  s,e=OpenStore(dir);mustOK(t,e)
  var logical,physical int64
  native:=0
  for _,p:=range s.packSnap().packs{
   if p.tier!=tierCold{continue}
   logical+=p.size;physical+=allocatedBytes(p.path)
   _,rows,e:=loadPackFile(p.path);mustOK(t,e)
   f,e:=openPackScan(p.path);mustOK(t,e)
   for _,row:=range rows{
    if row.codec!=packCodecNative{continue}
    var b [1]byte
    _,e=f.ReadAt(b[:],int64(row.off));mustOK(t,e)
    if b[0]!=log{t.Fatal("unexpected packed block log",b[0],log)}
    native++
   }
   mustOK(t,f.Close())
  }
  if native==0{t.Fatal("native path not exercised",log)}
  t.Logf("MA1580 pack log=%d logical=%d physical=%d native=%d",log,logical,physical,native)
  mustOK(t,s.Close())
  s=df23Offload(t,dir,origin,"")
  mustOK(t,s.Close())
 }
 for pair:=range 3{for j:=range 2{
  log:=uint8(16)
  if (pair+j)%2!=0{log=14}
  dir:=dirs[log]
  for d:=range 2{
   arm:=(d+pair)%2
   ma1580Bridge=arm==1
   closeRemoteStore(dir)
   // Only disposable cache inside this synthetic t.TempDir.
   mustOK(t,os.RemoveAll(filepath.Join(dir,remoteDiskCacheDir)))
   remoteCacheBytes,remoteDiskCacheBytes=64<<20,1<<30
   for _,lane:=range []struct{name string;width,n int}{
    {"sparse",4096,64},{"wide",65536,32},{"whole",0,4},
   }{
    closeRemoteStore(dir)
    s,e:=OpenStore(dir);mustOK(t,e)
    r,e:=remoteStoreFor(dir);mustOK(t,e)
    base:=r.http.Transport
    if base==nil{base=http.DefaultTransport}
    dly:=20*time.Millisecond
    r.http.Transport=ma1580RT{base:base,delay:dly}
    handler,signer:=newTestServerAndSignerFor(t,s)
    var mem0,mem1 runtime.MemStats
    runtime.ReadMemStats(&mem0)
    before:=r.snapshot();st:=time.Now();cpu:=ma1580CPU(t)
    for i:=range lane.n{
     key:=keys[i%len(keys)]
     data:=bodies[key]
     lo,hi:=0,len(data)
     status:=http.StatusOK
     uri:="/b/"+key
     q:=httptest.NewRequest(http.MethodGet,uri,nil)
     if lane.width>0{
      lo=(i*299993+1701)%(len(data)-lane.width);hi=lo+lane.width
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,hi-1))
      status=http.StatusPartialContent
     }
     signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     got:=httptest.NewRecorder();handler.ServeHTTP(got,q)
     if got.Code!=status||!bytes.Equal(got.Body.Bytes(),data[lo:hi]){t.Fatal("signed response differs",pair,log,arm,lane.name,i,got.Code)}
    }
    wall:=time.Since(st);usedCPU:=ma1580CPU(t)-cpu
    runtime.ReadMemStats(&mem1)
    deadline:=time.Now().Add(5*time.Second)
    for r.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
    if r.ahead.Load()!=0{t.Fatal("prefetch did not drain")}
    report:=remoteStatsDelta(r.snapshot(),before)
    t.Logf("MA1580 exact pair=%d log=%d arm=%d lane=%s signed=%d gets=%d bytes=%d wall_ns=%d cpu_ns=%d disk_hits=%d disk_writes=%d gc=%d gc_pause_ns=%d alloc_bytes=%d",pair,log,arm,lane.name,lane.n,report.Gets,report.GetBytes,wall.Nanoseconds(),usedCPU,report.DiskHits,report.DiskWrites,mem1.NumGC-mem0.NumGC,mem1.PauseTotalNs-mem0.PauseTotalNs,mem1.TotalAlloc-mem0.TotalAlloc)
    mustOK(t,s.Close())
   }
  }
 }}
}

type ma1580RT struct {base http.RoundTripper; delay time.Duration}
func (a ma1580RT)RoundTrip(req *http.Request)(*http.Response,error){
 if req.Method==http.MethodGet{
  timer:=time.NewTimer(a.delay)
  defer timer.Stop()
  select{case <-timer.C:case <-req.Context().Done():return nil,req.Context().Err()}
 }
 return a.base.RoundTrip(req)
}
func (a ma1580RT)CloseIdleConnections(){
 if r,ok:=a.base.(interface{CloseIdleConnections()});ok{r.CloseIdleConnections()}
}
