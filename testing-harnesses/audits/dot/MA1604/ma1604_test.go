package main
import("bytes";"crypto/sha256";"fmt";"io";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"sync/atomic";"syscall";"testing";"time")
func ma1603CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1604RawAndMixedWorkspace(t *testing.T){
 oldMin:=directPackMinBytes
 defer func(){ma1603Mode=0;directPackMinBytes=oldMin}()
 root:=os.Getenv("MA1604_WORKSPACE")
 get:=func(name string,n int64)[]byte{
  f,e:=os.Open(filepath.Join(root,"ma1510/corpus",name));mustOK(t,e)
  b,e:=io.ReadAll(io.LimitReader(f,n));mustOK(t,e);mustOK(t,f.Close())
  if int64(len(b))!=n{t.Fatal("raw archive too short",name,len(b))}
  return b
 }
 x:=get("git-2.51.3.tar.xz",7<<20);y:=get("ffmpeg-7.1.6.tar.xz",5<<20)
 partsBody:=[][]byte{x[:5<<20],y,x[5<<20:]}
 body:=append(append(bytes.Clone(partsBody[0]),partsBody[1]...),partsBody[2]...)
 sum:=fmt.Sprintf("%x",sha256.Sum256(body))
 for _,lane:=range []string{"packed-raw","mixed"}{
  directPackMinBytes=oldMin

  dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  {
   seed:=partsBody
   if lane=="mixed"{seed=seed[:2]}
   for i,b:=range seed{_,e=s.PutObject("b",fmt.Sprintf("seed-%d",i),b,"application/octet-stream",nil);mustOK(t,e)}
   mustOK(t,s.Close())
   _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true});mustOK(t,e)
   b5Repack(t,dir,repackOptions{Tier:"warm"})
   s,e=OpenStore(dir);mustOK(t,e)
  }
  if lane=="mixed"{directPackMinBytes=1<<60}
  srv,signer:=newTestServerAndSignerFor(t,s)
  ts:=httptest.NewServer(srv)
  for pair:=range 5{for a:=range 2{
   arm:=(pair+a)%2;ma1603Mode=0
   key:=fmt.Sprintf("u-%d-%d",pair,arm);id,e:=s.CreateMultipartUpload("b",key,"application/octet-stream",nil);mustOK(t,e)
   var parts []completedPart
   for i,b:=range partsBody{parts=append(parts,completedPart{i+1,fb10UploadPartHTTP(t,ts,signer,key,id,i+1,b,nil)})}
   if arm==1{ma1603Mode=3}
   var payload atomic.Int64
   old:=testHook;testHook=func(p string){if p==hookMultipartSourcePayload{payload.Add(1)}}
   pk,lo:=ma1603PackReads.Load(),ma1603LooseReads.Load()
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   st,cpu:=time.Now(),ma1603CPU(t)
   _,m,e:=s.CompleteMultipartUpload("b",key,id,parts)
   w,c:=time.Since(st).Nanoseconds(),ma1603CPU(t)-cpu;runtime.ReadMemStats(&m1);testHook=old
   mustOK(t,e)
   if m.ObjectSHA256!=sum||m.TotalLength!=int64(len(body))||payload.Load()==0{t.Fatal("completion proof changed",lane,arm)}
   pks,los:=ma1603PackReads.Load()-pk,ma1603LooseReads.Load()-lo
   if arm==1&&(pks==0||lane=="mixed"&&los==0||lane=="packed-raw"&&los!=0){t.Fatal("workspace path not exercised",lane,pks,los)}
   uri:="/b/"+key;q:=httptest.NewRequest(http.MethodGet,uri,nil)
   off:=(5<<20)-2079;q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+4095));signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
   got:=httptest.NewRecorder();srv.ServeHTTP(got,q)
   if got.Code!=http.StatusPartialContent||!bytes.Equal(got.Body.Bytes(),body[off:off+4096]){t.Fatal("signed range changed",lane,arm)}
   t.Logf("MA1604 exact lane=%s pair=%d arm=%d signed=1 body=%d refs=%d reads=%d pack=%d loose=%d alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",lane,pair,arm,len(body),len(m.Chunks),payload.Load(),pks,los,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,c,w)
  }}
  ts.Close();mustOK(t,s.Close())
 }
}
