package main
import("bytes";"crypto/md5";"fmt";"net/http";"net/http/httptest";"net/url";"runtime";"slices";"syscall";"testing";"time")
func ma1619CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1619MultipartReplayRoster(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 defer func(){ma1619Slots=0}()
 const parts=192
 for _,lane:=range []struct{name string;n int;pick func(int)int}{
  {"adjacent",2,func(i int)int{return i/96}},
  {"alternating",2,func(i int)int{return i%2}},
  {"cycle-four",4,func(i int)int{return i%4}},
  {"unique",parts,func(i int)int{return i}},
 }{
  dir:=t.TempDir()
  s,e:=openStoreWithFeatures(dir,true,false,false,false,false,storeResearch{multipartPages:true});mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  id,e:=s.CreateMultipartUpload("b","upload","application/octet-stream",nil);mustOK(t,e)
  data:=bytes.Repeat([]byte("multipart proof workspace"),1024)
  rosters:=make([]ingestResult,lane.n)
  for j:=range rosters{
   data[0],data[1]=byte(j),byte(j>>8)
   digest,e:=s.casWrite(data);mustOK(t,e)
   refs:=make([]chunkRef,129)
   for i:=range refs{refs[i]=chunkRef{SHA256:fmt.Sprintf("%x",digest),Length:int64(len(data))}}
   et:=md5.New();for range refs{et.Write(data)};var tag[md5.Size]byte;et.Sum(tag[:0])
   rosters[j]=ingestResult{chunks:refs,size:int64(len(data)*len(refs)),etagMD5:tag}
  }
  for i:=range parts{_,e=s.commitPart("b","upload",id,i+1,rosters[lane.pick(i)]);mustOK(t,e)}
  mustOK(t,s.Close())
  var golden []byte
  for pair:=range 4{for a:=range 3{
   arm:=(pair+a)%3;ma1619Slots=[]int{0,2,4}[arm]
   n0:=ma1619Reads.Load();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   cpu,st:=ma1619CPU(t),time.Now()
   s,e=openStoreWithFeatures(dir,true,false,false,false,false,storeResearch{multipartPages:true});mustOK(t,e)
   c,w:=ma1619CPU(t)-cpu,time.Since(st).Nanoseconds()
   runtime.ReadMemStats(&m1);reads:=ma1619Reads.Load()-n0
   got,e:=s.ListParts("b","upload",id);mustOK(t,e)
   if len(got)!=parts{t.Fatal("part count changed",lane.name,arm)}
   for i,p:=range got{
    want:=rosters[lane.pick(i)]
    if p.partNumber!=i+1||p.size!=want.size||p.etag!=fmt.Sprintf("%x",want.etagMD5)||!slices.Equal(p.chunks,want.chunks){t.Fatal("replay changed roster",lane.name,arm,i)}
   }
   handler,signer:=newTestServerAndSignerFor(t,s)
   path,q:="/b/upload",url.Values{"uploadId":{id},"max-parts":{"64"},"part-number-marker":{"63"}}.Encode()
   request:=httptest.NewRequest(http.MethodGet,path+"?"+q,nil);signTestRequest(t,request,signer,path,q,nil,time.Now(),nil)
   w0:=httptest.NewRecorder();handler.ServeHTTP(w0,request)
   if w0.Code!=http.StatusOK{t.Fatal("signed list failed",lane.name,arm,w0.Code)}
   if golden==nil{golden=bytes.Clone(w0.Body.Bytes())}else if !bytes.Equal(golden,w0.Body.Bytes()){t.Fatal("signed replay page changed",lane.name,arm)}
   t.Logf("MA1619 exact lane=%s pair=%d arm=%d signed=1 parts=%d reads=%d alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",lane.name,pair,arm,parts,reads,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,c,w)
   mustOK(t,s.Close())
  }}
 }
}
