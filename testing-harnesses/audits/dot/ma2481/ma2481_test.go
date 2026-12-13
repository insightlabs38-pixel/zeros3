package main
import("bytes";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"runtime";"testing";"time")
func TestMA2481RetainedVerdictKinds(t *testing.T){
 h:=sha256.Sum256([]byte("blob"));w:=hex.EncodeToString(h[:])
 e:=sha256.Sum256(nil);z:=hex.EncodeToString(e[:])
 for _,r:=range []struct{name string;m reachManifest;keep bool}{
  {"unread",reachManifest{},false},
  {"invalid",reachManifest{loaded:true},false},
  {"empty",reachManifest{loaded:true,ok:true,objSHA:z},false},
  {"wrong-empty",reachManifest{loaded:true,ok:true,objSHA:w},true},
  {"single",reachManifest{loaded:true,ok:true,objSHA:w,sums:h[:],ends:[]int64{4}},false},
  {"wrong-single",reachManifest{loaded:true,ok:true,objSHA:z,sums:h[:],ends:[]int64{4}},true},
  {"malformed-single",reachManifest{loaded:true,ok:true,objSHA:"not-a-digest",sums:h[:],ends:[]int64{4}},true},
  {"wide",reachManifest{loaded:true,ok:true,objSHA:w,ends:[]int64{4,8}},true},
 }{if got:=needsRetainedWholeProof(&r.m);got!=r.keep{t.Fatal(r.name,got,r.keep)}}
}
func TestMA2481FullStoreVerdicts(t *testing.T){
 defer func(){ma2481OnlyWhole=false;ma2481Observe=nil}()
 for _,f:=range []struct{shape string;n int}{{"shared-small",32768},{"distinct-small",16384},{"multi-control",96}}{
  t.Run(f.shape,func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close();mustOK(t,s.CreateBucket("b"))
   for i:=range f.n {
    key:=fmt.Sprintf("k-%08d",i)
    body:=[]byte("small fixture")
    if f.shape=="distinct-small"{body=append(body,[]byte(key)...)}
    if f.shape=="multi-control"{body=b4Body(248100+i,512<<10)}
    _,e=s.PutObject("b",key,body,"application/octet-stream",nil);mustOK(t,e)
   }
   var base []byte
   for rep:=range 4{for j:=range 3{
    arm:=(rep+j)%3;ma2481OnlyWhole=arm==2
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    count:=0
    ma2481Observe=func(rr *reachabilityResult){count=len(rr.manifests)}
    start:=time.Now();out,e:=s.Verify(true);ns:=time.Since(start).Nanoseconds()
    ma2481Observe=nil;mustOK(t,e)
    runtime.ReadMemStats(&b)
    if !out.OK()||out.CurrentRootCount!=f.n{t.Fatalf("bad report %+v",out)}
    v,e:=json.Marshal(out);mustOK(t,e);if base==nil{base=v}
    if !bytes.Equal(base,v){t.Fatalf("public report changed %s %d",f.shape,arm)}
    if f.shape!="multi-control"&&((arm==2&&count!=0)||(arm<2&&count!=f.n)){t.Fatalf("unexpected proof roster %s %d %d",f.shape,arm,count)}
    t.Logf("MA2481 row shape=%s rep=%d mode=%d kept=%d ns=%d bytes=%d allocs=%d",f.shape,rep,arm,count,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
   }}
   for arm:=range 2{
    ma2481OnlyWhole=arm==1
    var heap,count uint64
    ma2481Observe=func(rr *reachabilityResult){runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m);heap=m.HeapAlloc;count=uint64(len(rr.manifests));runtime.KeepAlive(rr)}
    out,e:=s.Verify(true);mustOK(t,e);if !out.OK()||heap==0{t.Fatal("invalid boundary probe")}
    ma2481Observe=nil
    t.Logf("MA2481 retention shape=%s mode=%d kept=%d live_heap=%d",f.shape,arm,count,heap)
   }
  })
 }
}
func TestMA2481NativeParallelReportControl(t *testing.T){
 ma2481OnlyWhole=true;defer func(){ma2481OnlyWhole=false}()
 TestP4DeepVerifyParallelEqualsSerial(t)
}
