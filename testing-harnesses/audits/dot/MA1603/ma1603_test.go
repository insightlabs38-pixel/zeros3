package main
import("bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"sync/atomic";"syscall";"testing";"time")
func ma1603CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1603MultipartReadWorkspace(t *testing.T){
 oldMin:=directPackMinBytes
 defer func(){ma1603Mode=0;directPackMinBytes=oldMin}()
 root:=os.Getenv("MA1603_WORKSPACE")
 z,e:=os.Open(filepath.Join(root,"lr430/inputs","curl-8.14.1.tar.gz"));mustOK(t,e)
 gz,e:=gzip.NewReader(z);mustOK(t,e)
 body,e:=io.ReadAll(io.LimitReader(gz,12<<20));mustOK(t,e);mustOK(t,gz.Close());mustOK(t,z.Close())
 if len(body)!=12<<20{t.Fatal("source too short")}
 partsBody:=[][]byte{body[:5<<20],body[5<<20:10<<20],body[10<<20:]}
 sum:=fmt.Sprintf("%x",sha256.Sum256(body))
 for _,lane:=range []string{"loose","packed"}{
  directPackMinBytes=oldMin
  if lane=="loose"{directPackMinBytes=1<<60}
  dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  if lane=="packed" {
   for i,b:=range partsBody{_,e=s.PutObject("b",fmt.Sprintf("seed-%d",i),b,"application/octet-stream",nil);mustOK(t,e)}
   mustOK(t,s.Close())
   _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true});mustOK(t,e)
   b5Repack(t,dir,repackOptions{Tier:"warm"})
   s,e=OpenStore(dir);mustOK(t,e)
  }
  srv,signer:=newTestServerAndSignerFor(t,s)
  ts:=httptest.NewServer(srv)
  for pair:=range 5{for a:=range 2{
   arm:=(pair+a)%2;ma1603Mode=0
   key:=fmt.Sprintf("u-%d-%d",pair,arm);id,e:=s.CreateMultipartUpload("b",key,"application/octet-stream",nil);mustOK(t,e)
   var parts []completedPart
   for i,b:=range partsBody{parts=append(parts,completedPart{i+1,fb10UploadPartHTTP(t,ts,signer,key,id,i+1,b,nil)})}
   if arm==1{if lane=="loose"{ma1603Mode=2}else{ma1603Mode=1}}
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
   if arm==1&&(lane=="packed"&&pks==0||lane=="loose"&&los==0){t.Fatal("workspace path not exercised",lane,pks,los)}
   uri:="/b/"+key;q:=httptest.NewRequest(http.MethodGet,uri,nil)
   off:=(5<<20)-2079;q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+4095));signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
   got:=httptest.NewRecorder();srv.ServeHTTP(got,q)
   if got.Code!=http.StatusPartialContent||!bytes.Equal(got.Body.Bytes(),body[off:off+4096]){t.Fatal("signed range changed",lane,arm)}
   t.Logf("MA1603 exact lane=%s pair=%d arm=%d signed=1 body=%d refs=%d reads=%d pack=%d loose=%d alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",lane,pair,arm,len(body),len(m.Chunks),payload.Load(),pks,los,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,c,w)
  }}
  ts.Close();mustOK(t,s.Close())
 }
}
