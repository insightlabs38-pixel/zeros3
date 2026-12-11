package main

import(
 "bytes"
 "compress/gzip"
 "debug/elf"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "sync/atomic"
 "testing"
 "time"
)
func ma1574CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestMA1574WholeFrameDiagnosis(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1574_WORKSPACE")
 old:=remoteCacheBytes
 defer func(){remoteCacheBytes=old;ma1574Mode=0}()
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
  t.Logf("MA1574 pack log=%d logical=%d physical=%d native=%d",log,logical,physical,native)
  mustOK(t,s.Close())
  s=df23Offload(t,dir,origin,"")
  mustOK(t,s.Close())
 }
 remoteCacheBytes=64<<20
 for pair:=range 2{for j:=range 2{
  log:=uint8(16);if (pair+j)%2!=0{log=14}
  dir:=dirs[log]
  for p:=range 3{
   mode:=(p+pair)%3
   ma1574Mode=mode
   closeRemoteStore(dir)
   s,e:=OpenStore(dir);mustOKTB(t,e)
   r,e:=remoteStoreFor(dir);mustOKTB(t,e)
   var readNs,decodeNs,runs,rows atomic.Int64
   s.packTrace=&packTrace{
    OnRun:func(records,stored,logical int){runs.Add(1)},
    OnRecord:func(sum *[32]byte,pk int32,off int64,stored,logical uint32,codec byte,read,decode int64){
     readNs.Add(read);decodeNs.Add(decode);rows.Add(1)
    },
   }
   handler,signer:=newTestServerAndSignerFor(t,s)
   for _,key:=range keys{
    data:=bodies[key]
    uri:="/b/"+key
    q:=httptest.NewRequest(http.MethodGet,uri,nil)
    signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    var mem0,mem1 runtime.MemStats
    runtime.ReadMemStats(&mem0)
    before:=r.snapshot();st:=time.Now();cpu:=ma1574CPU(t)
    n0,d0,r0,rows0:=readNs.Load(),decodeNs.Load(),runs.Load(),rows.Load()
    got:=httptest.NewRecorder();handler.ServeHTTP(got,q)
    wall:=time.Since(st);usedCPU:=ma1574CPU(t)-cpu
    runtime.ReadMemStats(&mem1)
    if got.Code!=http.StatusOK||!bytes.Equal(got.Body.Bytes(),data){t.Fatal("whole diagnosis response differs",pair,log,mode,key,got.Code)}
    report:=remoteStatsDelta(r.snapshot(),before)
    t.Logf("MA1574 exact pair=%d log=%d mode=%d key=%s gets=%d bytes=%d wall_ns=%d cpu_ns=%d alloc_bytes=%d waits=%d read_ns=%d decode_ns=%d runs=%d traced_rows=%d",
     pair,log,mode,key,report.Gets,report.GetBytes,wall.Nanoseconds(),usedCPU,mem1.TotalAlloc-mem0.TotalAlloc,report.Waits,readNs.Load()-n0,decodeNs.Load()-d0,runs.Load()-r0,rows.Load()-rows0)
   }
   deadline:=time.Now().Add(5*time.Second)
   for r.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
   if r.ahead.Load()!=0{t.Fatal("prefetch did not drain")}
   mustOKTB(t,s.Close())
  }
 }}
}
