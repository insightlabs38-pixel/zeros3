package main
import("bytes";"compress/gzip";"crypto/sha256";"fmt";"hash";"io";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"syscall";"testing";"time")
type ma1593Writer struct{ h http.Header; sum hash.Hash; status int; n int64 }
func (w *ma1593Writer)Header()http.Header{return w.h}
func (w *ma1593Writer)WriteHeader(c int){if w.status==0{w.status=c}}
func (w *ma1593Writer)Write(b []byte)(int,error){w.WriteHeader(200);n,e:=w.sum.Write(b);w.n+=int64(n);return n,e}
func ma1593CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1595DictionaryInteractions(t *testing.T){
 oldM,oldW,oldR:=pipeMinRange,pipeWorkers,pipeRunMaxStored
 defer func(){pipeMinRange,pipeWorkers,pipeRunMaxStored,ma1593Local,ma1593Trace,ma1595InlineDiag=oldM,oldW,oldR,false,false,false}()
 pipeMinRange,pipeWorkers=4<<20,3
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 root:=os.Getenv("MA1595_WORKSPACE")
 contents:=map[string][]byte{}
 for _,file:=range []string{"libpng-1.6.51.tar.gz","jq-1.8.1.tar.gz"}{
  f,e:=os.Open(filepath.Join(root,"lr442/inputs",file));mustOK(t,e)
  z,e:=gzip.NewReader(f);mustOK(t,e)
  b,e:=io.ReadAll(io.LimitReader(z,12<<20));mustOK(t,e);mustOK(t,z.Close());mustOK(t,f.Close())
  if len(b)<4<<20{t.Fatal("archive too short",file,len(b))}
  contents[file]=b
 }
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);b5PutAll(t,s,contents);mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 b5Repack(t,dir,repackOptions{Tier:"cold"})
 for _,lane:=range []struct{name string; stored int}{
  {"stock-runs",1<<20},
 }{
  pipeRunMaxStored=lane.stored
  for pair:=range 4{for a:=range 4{
   arm:=(pair+a)%4;ma1593Local,ma1595InlineDiag=arm&1!=0,arm&2!=0
   s,e:=OpenStore(dir);mustOK(t,e)
   handler,signer:=newTestServerAndSignerFor(t,s)
   type read struct{k string;lo,hi int;want [32]byte}
   var todo []read
   for _,k:=range []string{"libpng-1.6.51.tar.gz","jq-1.8.1.tar.gz"}{
    b:=contents[k]
    todo=append(todo, read{k,0,len(b),sha256.Sum256(b)},read{k,13091,len(b)-17091,sha256.Sum256(b[13091:len(b)-17091])})
   }
   serve:=func(v read)int64{
    uri:="/b/"+v.k;q:=httptest.NewRequest(http.MethodGet,uri,nil)
    status:=http.StatusOK
    if v.lo!=0{q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",v.lo,v.hi-1));status=http.StatusPartialContent}
    signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
    got:=&ma1593Writer{h:make(http.Header),sum:sha256.New()}
    handler.ServeHTTP(got,q)
    if got.status!=status||got.n!=int64(v.hi-v.lo)||!bytes.Equal(got.sum.Sum(nil),v.want[:]){t.Fatal("signed stream changed",lane.name,v.k,got.status,got.n)}
    if s.pipeStreams.Load()!=0{t.Fatal("pipe activity leaked")}
    return got.n
   }
   ma1593Trace=true
   old:=ma1593Resolves.Load()
   serve(todo[0])
   resolves:=ma1593Resolves.Load()-old
   ma1593Trace=false
   if resolves==0 {t.Fatal("dictionary-bearing run not exercised",lane.name,arm)}
   var mem0,mem1 runtime.MemStats;runtime.ReadMemStats(&mem0)
   cpu,st:=ma1593CPU(t),time.Now()
   var total int64
   for _,v:=range todo{total+=serve(v)}
   wall,used:=time.Since(st).Nanoseconds(),ma1593CPU(t)-cpu
   runtime.ReadMemStats(&mem1)
   t.Logf("MA1595 exact lane=%s pair=%d arm=%d signed=%d bytes=%d resolves=%d cpu_ns=%d wall_ns=%d alloc=%d nalloc=%d",lane.name,pair,arm,len(todo)+1,total,resolves,used,wall,mem1.TotalAlloc-mem0.TotalAlloc,mem1.Mallocs-mem0.Mallocs)
   mustOK(t,s.Close())
  }}
 }
}
