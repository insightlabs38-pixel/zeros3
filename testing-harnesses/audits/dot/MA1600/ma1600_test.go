package main
import("bytes";"crypto/md5";"crypto/sha256";"encoding/binary";"fmt";"net/http";"net/http/httptest";"runtime";"sync/atomic";"syscall";"testing";"time")
func ma1600CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1600MultipartETagCost(t *testing.T){
 defer func(){ma1600Mode=0}()
 for _,n:=range []int{8,1024,10000}{
  parts:=make([]*multipartPart,n)
  for i:=range parts{var k[8]byte;binary.LittleEndian.PutUint64(k[:],uint64(i));parts[i]=&multipartPart{partNumber:i+1,etag:fmt.Sprintf("%x",md5.Sum(k[:]))}}
  ma1600Mode=0
  want,e:=multipartETag(parts);mustOK(t,e)
  for pair:=range 5{for a:=range 2{
   arm:=(pair+a)%2;ma1600Mode=arm
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   cpu,st:=ma1600CPU(t),time.Now()
   for range 12{got,e:=multipartETag(parts);mustOK(t,e);if got!=want{t.Fatal("valid multipart ETag changed",n,arm)}}
   wall,c:=time.Since(st).Nanoseconds(),ma1600CPU(t)-cpu;runtime.ReadMemStats(&m1)
   t.Logf("MA1600 micro exact parts=%d pair=%d arm=%d wall_ns=%d cpu_ns=%d alloc=%d nalloc=%d",n,pair,arm,wall,c,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs)
  }}
 }
}
func TestMA1600MultipartLive(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 defer func(){ma1600Mode=0}()
 repeat,last:=fb10AlignedPart(487),b4Body(598,512<<10)
 wantBody:=append(bytes.Repeat(repeat,5),last...)
 target:=fmt.Sprintf("%x",sha256.Sum256(wantBody))
 for _,proof:=range []bool{false,true}{
  s,e:=openStoreWithFeatures(t.TempDir(),true,true,false,false,false,storeResearch{multipartAdopt:proof});mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  srv,signer:=newTestServerAndSignerFor(t,s)
  ts:=httptest.NewServer(srv)
  for pair:=range 2{for a:=range 4{
   arm:=(pair+a)%4
   key:=fmt.Sprintf("obj-%d-%d",pair,arm)
   id,e:=s.CreateMultipartUpload("b",key,"application/octet-stream",nil);mustOK(t,e)
   var requested []completedPart
   for i:=range 6{
    x:=repeat;if i==5{x=last}
    tag:=fb10UploadPartHTTP(t,ts,signer,key,id,i+1,x,nil)
    requested=append(requested,completedPart{i+1,tag})
   }
   pp,e:=s.ListParts("b",key,id);mustOK(t,e)
   ma1600Mode=0
   tag,e:=multipartETag(pp);mustOK(t,e)
   ma1600Mode=arm
   old:=testHook;var reads atomic.Int64
   testHook=func(p string){if p==hookMultipartSourcePayload{reads.Add(1)}}
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   st,cpu:=time.Now(),ma1600CPU(t)
   _,man,e:=s.CompleteMultipartUpload("b",key,id,requested)
   wall,c:=time.Since(st).Nanoseconds(),ma1600CPU(t)-cpu
   runtime.ReadMemStats(&m1);testHook=old
   mustOK(t,e)
   if man.ETag!=tag||man.ObjectSHA256!=target||man.TotalLength!=int64(len(wantBody))||proof!=(reads.Load()==0){
    t.Fatalf("completion evidence changed proof=%v arm=%d reads=%d manifest=%d bytes",proof,arm,reads.Load(),man.TotalLength)
   }
   uri:="/b/"+key;q:=httptest.NewRequest(http.MethodGet,uri,nil)
   lo:=len(repeat)-2000;q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095))
   signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
   resp:=httptest.NewRecorder();srv.ServeHTTP(resp,q)
   if resp.Code!=http.StatusPartialContent||!bytes.Equal(resp.Body.Bytes(),wantBody[lo:lo+4096]){t.Fatal("signed replay changed",proof,arm)}
   t.Logf("MA1600 live exact proof=%t pair=%d arm=%d bytes=%d chunks=%d reads=%d wall_ns=%d cpu_ns=%d alloc=%d nalloc=%d",proof,pair,arm,len(wantBody),len(man.Chunks),reads.Load(),wall,c,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs)
  }}
  ts.Close();mustOK(t,s.Close())
 }
}
