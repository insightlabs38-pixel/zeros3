package main
import("bytes";"compress/gzip";"crypto/sha256";"fmt";"hash";"io";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"syscall";"testing";"time")
type ma1592Writer struct{ h http.Header; sum hash.Hash; status int; n int64 }
func (w *ma1592Writer)Header()http.Header{return w.h}
func (w *ma1592Writer)WriteHeader(c int){if w.status==0{w.status=c}}
func (w *ma1592Writer)Write(b []byte)(int,error){w.WriteHeader(200);n,e:=w.sum.Write(b);w.n+=int64(n);return n,e}
func ma1592CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1598OptionalRunScratch(t *testing.T){
 oldM,oldW,oldR:=pipeMinRange,pipeWorkers,pipeRunMaxStored
 defer func(){pipeMinRange,pipeWorkers,pipeRunMaxStored,ma1597Mode=oldM,oldW,oldR,0}()
 pipeMinRange,pipeWorkers=4<<20,3
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1598_WORKSPACE")
 raw:=map[string][]byte{}
 files:=[]string{"curl-8.14.1.tar.gz","pingora-0.6.0.tar.gz"}
 for _,file:=range files {
  f,e:=os.Open(filepath.Join(root,"lr430/inputs",file));if e!=nil{f,e=os.Open(filepath.Join(root,"lr442/inputs",file))};mustOK(t,e)
  gz,e:=gzip.NewReader(f);mustOK(t,e)
  b,e:=io.ReadAll(io.LimitReader(gz,11<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,f.Close())
  if len(b)<5<<20{t.Fatal("archive too short",file,len(b))}
  raw[file]=b
 }
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 b5PutAll(t,s,raw);mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true});mustOK(t,e)
 b5Repack(t,dir,repackOptions{Tier:"warm"})
 s,e=OpenStore(dir);mustOK(t,e)
 var parts [2][][]byte
 for i,k:=range files {
  _,m,e:=s.HeadObject("b",k);mustOK(t,e)
  var at int64
  for _,c:=range m.Chunks{parts[i]=append(parts[i],raw[k][at:at+c.Length]);at+=c.Length}
  if len(parts[i])<40{t.Fatal("not enough source chunks",k,len(parts[i]))}
 }
 // Build new ordinary objects, using complete existing chunks as segments.
 // Do not repack after the PUTs: the target streams traverse the old packs.
 contents:=map[string][]byte{}
 for i,k:=range []string{"interleaved","reverse"}{
  var b []byte
  for j:=0; j<min(len(parts[0]),len(parts[1]))-1&&len(b)<10<<20;j++{
   for q:=range 2 {
    a:=(q+i)%2
    at:=j
    if i==1 {at=len(parts[a])-2-j}
    b=append(b,parts[a][at]...)
   }
  }
  if len(b)<6<<20{t.Fatal("short fragmented body",k,len(b))}
  contents[k]=b
  _,e=s.PutObject("b",k,b,"application/octet-stream",nil);mustOK(t,e)
 }
 mustOK(t,s.Close())
 for _,lane:=range []struct{name string; stored int}{
  {"fragmented",1<<20},{"contiguous",1<<20},
 }{
  pipeRunMaxStored=lane.stored
  for pair:=range 5{for a:=range 2{
   arm:=(pair+a)%2;ma1597Mode=arm
   s,e:=OpenStore(dir);mustOK(t,e)
   handler,signer:=newTestServerAndSignerFor(t,s)
   type read struct{k string;lo,hi int;want [32]byte}
   var todo []read
   keys,body:=[]string{"interleaved","reverse"},contents
   if lane.name=="contiguous"{keys,body=files,raw}
   for _,k:=range keys{
    b:=body[k]
    todo=append(todo, read{k,0,len(b),sha256.Sum256(b)},read{k,13091,len(b)-17091,sha256.Sum256(b[13091:len(b)-17091])})
   }
   var mem0,mem1 runtime.MemStats;runtime.ReadMemStats(&mem0)
   old:=ma1597ReadInline.Load()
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
   reused:=ma1597ReadInline.Load()-old
   if arm==1&&lane.name=="fragmented"&&reused<20{t.Fatal("pipeline task reuse not exercised",lane.name)}
   t.Logf("MA1598 exact lane=%s pair=%d arm=%d signed=%d bytes=%d reused=%d cpu_ns=%d wall_ns=%d alloc=%d nalloc=%d",lane.name,pair,arm,len(todo),total,reused,used,wall,mem1.TotalAlloc-mem0.TotalAlloc,mem1.Mallocs-mem0.Mallocs)
   mustOK(t,s.Close())
  }}
 }
}
