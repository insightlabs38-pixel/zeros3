package main
import("bytes";"compress/gzip";"crypto/sha256";"fmt";"hash";"io";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"syscall";"testing";"time")
type ma1592Writer struct{ h http.Header; sum hash.Hash; status int; n int64 }
func (w *ma1592Writer)Header()http.Header{return w.h}
func (w *ma1592Writer)WriteHeader(c int){if w.status==0{w.status=c}}
func (w *ma1592Writer)Write(b []byte)(int,error){w.WriteHeader(200);n,e:=w.sum.Write(b);w.n+=int64(n);return n,e}
func ma1592CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1592PipeTaskOwnership(t *testing.T){
 oldM,oldW,oldR:=pipeMinRange,pipeWorkers,pipeRunMaxStored
 defer func(){pipeMinRange,pipeWorkers,pipeRunMaxStored,ma1592Reuse=oldM,oldW,oldR,false}()
 pipeMinRange,pipeWorkers=4<<20,3
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1592_WORKSPACE")
 contents:=map[string][]byte{}
 for _,file:=range []string{"curl-8.14.1.tar.gz","nginx-1.28.0.tar.gz"}{
  f,e:=os.Open(filepath.Join(root,"lr430/inputs",file));mustOK(t,e)
  z,e:=gzip.NewReader(f);mustOK(t,e)
  b,e:=io.ReadAll(io.LimitReader(z,12<<20));mustOK(t,e);mustOK(t,z.Close());mustOK(t,f.Close())
  if len(b)<6<<20{t.Fatal("archive too short",file,len(b))}
  contents[file]=b
 }
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);b5PutAll(t,s,contents);mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true});mustOK(t,e)
 b5Repack(t,dir,repackOptions{Tier:"warm"})
 for _,lane:=range []struct{name string; stored int}{
  {"stock-runs",1<<20},{"short-runs",32<<10},
 }{
  pipeRunMaxStored=lane.stored
  for pair:=range 5{for a:=range 2{
   arm:=(pair+a)%2;ma1592Reuse=arm==1
   s,e:=OpenStore(dir);mustOK(t,e)
   handler,signer:=newTestServerAndSignerFor(t,s)
   type read struct{k string;lo,hi int;want [32]byte}
   var todo []read
   for _,k:=range []string{"curl-8.14.1.tar.gz","nginx-1.28.0.tar.gz"}{
    b:=contents[k]
    todo=append(todo, read{k,0,len(b),sha256.Sum256(b)},read{k,13091,len(b)-17091,sha256.Sum256(b[13091:len(b)-17091])})
   }
   var mem0,mem1 runtime.MemStats;runtime.ReadMemStats(&mem0)
   old:=ma1592Reused.Load()
   cpu,st:=ma1592CPU(t),time.Now()
   var total int64
   for _,v:=range todo{
    uri:="/b/"+v.k;q:=httptest.NewRequest(http.MethodGet,uri,nil)
    status:=http.StatusOK
    if v.lo!=0{q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",v.lo,v.hi-1));status=http.StatusPartialContent}
    signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    got:=&ma1592Writer{h:make(http.Header),sum:sha256.New()}
    handler.ServeHTTP(got,q)
    if got.status!=status||got.n!=int64(v.hi-v.lo)||!bytes.Equal(got.sum.Sum(nil),v.want[:]){t.Fatal("signed stream changed",lane.name,v.k,got.status,got.n)}
    if s.pipeStreams.Load()!=0{t.Fatal("pipe activity leaked")}
    total+=got.n
   }
   wall,used:=time.Since(st).Nanoseconds(),ma1592CPU(t)-cpu
   runtime.ReadMemStats(&mem1)
   reused:=ma1592Reused.Load()-old
   if arm==1&&reused==0{t.Fatal("pipeline task reuse not exercised",lane.name)}
   t.Logf("MA1592 exact lane=%s pair=%d arm=%d signed=%d bytes=%d reused=%d cpu_ns=%d wall_ns=%d alloc=%d nalloc=%d",lane.name,pair,arm,len(todo),total,reused,used,wall,mem1.TotalAlloc-mem0.TotalAlloc,mem1.Mallocs-mem0.Mallocs)
   mustOK(t,s.Close())
  }}
 }
}
