package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestMA1554WholeBundleNoGapPrefetch(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldT,oldS:=directPackTarget,smallObjectSegments
 directPackTarget,smallObjectSegments=512<<10,false
 defer func(){directPackTarget=oldT;smallObjectSegments=oldS;ma1553Merge=false}()
 root:=os.Getenv("MA1554_WORKSPACE")
 origin:=newDF22Remote(t)
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 bodies:=map[string][]byte{}
 for i,p:=range []string{"git-2.51.3.tar.xz","ffmpeg-7.1.6.tar.xz"} {
  body,e:=os.ReadFile(filepath.Join(root,"ma1510/corpus",p));mustOK(t,e)
  k:=fmt.Sprintf("release-%d",i)
  _,e=s.PutObject("b",k,body,"application/octet-stream",nil);mustOK(t,e)
  bodies[k]=body
 }
 mustOK(t,s.Close())
 _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 df22Init(t,dir,origin,"audit/multi-member")
 s,e=OpenStore(dir);mustOK(t,e)
 opt:=DefaultRemoteOffloadOptions()
 opt.Apply,opt.BundleBelow,opt.BundleTarget=true,2<<20,8<<20
 report,e:=s.remoteOffload(opt);mustOK(t,e)
 if report.Bundles==0||report.Packs<10{t.Fatal("expected multiple bundled member packs",report)}
 mustOK(t,s.Close())
 for pair:=range 3{for j:=range 2{
  arm:=(pair+j)%2
  ma1553Merge=arm==1
  for _,lane:=range []struct{name string;width int; n int}{
   {"whole",-1,2},{"mixed",1<<20,6},
  }{
   closeRemoteStore(dir)
   s,e=OpenStore(dir);mustOK(t,e)
   rs,e:=remoteStoreFor(dir);mustOK(t,e)
   srv, signer:=newTestServerAndSignerFor(t,s)
   ma1553Original,ma1553Physical=0,0
   before:=rs.snapshot();st:=time.Now()
   for i:=range lane.n{
    key:=fmt.Sprintf("release-%d",i%2)
    body:=bodies[key];lo,hi:=0,len(body)
    code:=http.StatusOK
    uri:="/b/"+key
    req:=httptest.NewRequest(http.MethodGet,uri,nil)
    if lane.width>0{
     lo=(i*1285317+12517)%(len(body)-lane.width);hi=lo+lane.width
     req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,hi-1))
     code=http.StatusPartialContent
    }
    signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
    dst:=httptest.NewRecorder();srv.ServeHTTP(dst,req)
    if dst.Code!=code||!bytes.Equal(dst.Body.Bytes(),body[lo:hi]){t.Fatal("inexact signed response",key,lo,hi,dst.Code)}
   }
   for end:=time.Now().Add(5*time.Second);rs.ahead.Load()!=0&&time.Now().Before(end);{time.Sleep(time.Millisecond)}
   if rs.ahead.Load()!=0{t.Fatal("prefetch did not drain")}
   delta:=remoteStatsDelta(rs.snapshot(),before)
   if lane.name=="mixed" && ma1553Original!=ma1553Physical {t.Fatal("narrow-range policy must fall back")}
   if ma1553Original==0 || ma1553Physical==0 || ma1553Physical>ma1553Original {t.Fatal("invalid planning receipt",lane.name,ma1553Original,ma1553Physical)}
   t.Logf("MA1554 exact lane=%s pair=%d arm=%d signed=%d bodies=%d jobs=%d get_calls=%d bytes=%d wall_ns=%d",
    lane.name,pair,arm,lane.n,ma1553Original,ma1553Physical,delta.Gets,delta.GetBytes,time.Since(st).Nanoseconds())
   mustOK(t,s.Close())
  }
 }}
}
