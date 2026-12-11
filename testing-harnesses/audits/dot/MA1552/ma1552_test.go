package main

import(
 "bytes"
 "cmp"
 "math/rand/v2"
 "reflect"
 "slices"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestMA1552SignedPrefetchReplay(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldT,oldS:=directPackTarget,smallObjectSegments
 directPackTarget,smallObjectSegments=512<<10,false
 defer func(){directPackTarget=oldT;smallObjectSegments=oldS}()
 root:=os.Getenv("MA1552_WORKSPACE")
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
  for _,lane:=range []struct{name string;width int; n int}{
   {"whole",-1,2},{"mixed",1<<20,6},
  }{
   closeRemoteStore(dir)
   s,e=OpenStore(dir);mustOK(t,e)
   rs,e:=remoteStoreFor(dir);mustOK(t,e)
   srv, signer:=newTestServerAndSignerFor(t,s)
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
   t.Logf("MA1552 exact lane=%s signed=%d get_calls=%d bytes=%d wall_ns=%d",
    lane.name,lane.n,delta.Gets,delta.GetBytes,time.Since(st).Nanoseconds())
   mustOK(t,s.Close())
  }
}

func TestMA1552NormalizedUnion(t *testing.T){
 body:=&remoteBody{side:remoteSidecar{Offset:473}}
 normalize:=func(rs [][2]int64,gap int64) [][2]int64{
  x:=slices.Clone(rs)
  slices.SortFunc(x,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
  var out [][2]int64
  for _,r:=range x{
   if len(out)==0||r[0]>out[len(out)-1][1]+gap{out=append(out,r)}else{out[len(out)-1][1]=max(out[len(out)-1][1],r[1])}
  }
  return out
 }
 r:=rand.New(rand.NewPCG(1552,71))
 for trial:=range 128{
  var plan remotePlan
  var intervals [][2]int64
  for i:=0;i<1+trial;i++{
   a:=r.Int64N(1<<20);b:=a+1+r.Int64N(1<<14)
   if i>0 && i%5==0 {pick:=intervals[len(intervals)-1];a=pick[0]-473;b=pick[1]-473}
   intervals=append(intervals,[2]int64{a+473,b+473})
   plan.add(body,a,b)
  }
  for _,gap:=range []int64{0,1,8192,16384,128<<10,256<<10,1<<20}{
   if !reflect.DeepEqual(normalize(intervals,gap),normalize(plan.ranges[body],gap)) {t.Fatal("changed merge geometry",trial,gap)}
  }
 }
}
