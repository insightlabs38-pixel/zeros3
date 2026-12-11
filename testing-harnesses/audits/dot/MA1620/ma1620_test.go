package main
import("bytes";"crypto/sha256";"fmt";"io";"net/http";"net/http/httptest";"net/url";"os";"path/filepath";"runtime";"slices";"syscall";"testing";"time")
func ma1620CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1620InterleavedSignedRosters(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 defer func(){ma1619Slots=0}()
 f,e:=os.Open(filepath.Join(os.Getenv("MA1620_WORKSPACE"),"ma1510/corpus","ffmpeg-7.1.6.tar.xz"));mustOK(t,e)
 raw,e:=io.ReadAll(io.LimitReader(f,16<<20));mustOK(t,e);mustOK(t,f.Close())
 const cycle=4
 dir:=t.TempDir();opts:=storeResearch{multipartPages:true}
 s,e:=openStoreWithFeatures(dir,true,false,false,false,false,opts);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 server,signer:=newTestServerAndSignerFor(t,s);ts:=httptest.NewServer(server)
 var bodies [cycle][]byte
 var keys,ids,page [cycle]string
 var tags [cycle][4]string
 var rows [cycle][]chunkRef
 seen:=map[string]bool{}
 for i:=range cycle{
  keys[i]=fmt.Sprintf("release-%d",i)
  ids[i],e=s.CreateMultipartUpload("b",keys[i],"application/octet-stream",nil);mustOK(t,e)
  bodies[i]=bytes.Clone(raw);bodies[i][1024]=byte(i)
 }
 for j:=range 4{for i:=range cycle{
  tags[i][j]=fb10UploadPartHTTP(t,ts,signer,keys[i],ids[i],j+1,bodies[i],nil)
 }}
 for i:=range cycle{
  p,e:=s.ListParts("b",keys[i],ids[i]);mustOK(t,e)
  if len(p)!=4||p[0].pages==""||seen[p[0].pages]{t.Fatal("test did not create distinct paged upload roots",i)}
  page[i],rows[i]=p[0].pages,slices.Clone(p[0].chunks);seen[page[i]]=true
  for _,part:=range p{if part.pages!=page[i]||!slices.Equal(part.chunks,rows[i]){t.Fatal("part reuse fixture changed",i)}}
 }
 ts.Close();mustOK(t,s.Close())
 var xml [cycle][]byte
 for pair:=range 5{for j:=range 2{
  arm:=(pair+j)%2;ma1619Slots=4*arm
  var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
  start,cp,r0:=time.Now(),ma1620CPU(t),ma1619Reads.Load()
  s,e=openStoreWithFeatures(dir,true,false,false,false,false,opts);mustOK(t,e)
  wall,cpu,reads:=time.Since(start).Nanoseconds(),ma1620CPU(t)-cp,ma1619Reads.Load()-r0;runtime.ReadMemStats(&m1)
  handler,signer:=newTestServerAndSignerFor(t,s)
  for i:=range cycle{
   got,e:=s.ListParts("b",keys[i],ids[i]);mustOK(t,e)
   if len(got)!=4{t.Fatal("part count changed",i)}
   for n,p:=range got{if p.etag!=tags[i][n]||p.pages!=page[i]||!slices.Equal(p.chunks,rows[i]){t.Fatal("roster changed",i,n)}}
   uri,args:="/b/"+keys[i],url.Values{"uploadId":{ids[i]}}.Encode()
   q:=httptest.NewRequest(http.MethodGet,uri+"?"+args,nil);signTestRequest(t,q,signer,uri,args,nil,time.Now(),nil)
   w:=httptest.NewRecorder();handler.ServeHTTP(w,q)
   if w.Code!=http.StatusOK{t.Fatal("signed page failed",i,w.Code)}
   if xml[i]==nil{xml[i]=bytes.Clone(w.Body.Bytes())}else if !bytes.Equal(xml[i],w.Body.Bytes()){t.Fatal("signed XML changed",i)}
  }
  t.Logf("MA1620 exact pair=%d arm=%d signed=%d parts=16 reads=%d alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",pair,arm,cycle,reads,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,cpu,wall)
  mustOK(t,s.Close())
 }}
 s,e=openStoreWithFeatures(dir,true,false,false,false,false,opts);mustOK(t,e);defer s.Close()
 _,m,e:=s.CompleteMultipartUpload("b",keys[0],ids[0],[]completedPart{{1,tags[0][0]}});mustOK(t,e)
 if m.ObjectSHA256!=fmt.Sprintf("%x",sha256.Sum256(bodies[0]))||m.TotalLength!=int64(len(raw)){t.Fatal("selected signed part completed differently")}
}
