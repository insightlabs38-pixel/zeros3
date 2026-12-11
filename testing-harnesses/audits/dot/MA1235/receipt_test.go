package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "strconv"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

type ma1235Flight struct{done chan struct{};ri *remoteReadIndex}
var ma1235Flights=map[remoteReadIndexKey]*ma1235Flight{} // guarded by remoteReadIndexes.Mutex
var ma1235Mode atomic.Bool
var ma1235Read,ma1235Parsed,ma1235Opened,ma1235Joined,ma1235Delay atomic.Int64

func TestMA1235ColdIndexOverlap(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 release,e:=os.ReadFile("../../lr430/inputs/curl-8.14.1.tar.gz");mustOK(t,e)
 bs:=[][]byte{release}
 for i:=1;i<8;i++{bs=append(bs,genRandomBytes(int64(123510+i),1_300_000))}
 root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 for i,body:=range bs{
  _,e=s.PutObject("b","key-"+strconv.Itoa(i),body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
 }
 mustOK(t,s.Close())
 _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 be:=newDF22Remote(t);s=df23Offload(t,root,be,"")
 idx:=0
 for _,p:=range s.packSnap().packs{if b:=remoteBodyAt(p.path);b!=nil&&b.side.ReadIndexBytes>0{idx++}}
 if idx<len(bs){t.Fatal("not enough actual offloaded input stubs",idx)}
 mustOK(t,s.Close());closeRemoteStore(root)
 for _,lane:=range []string{"cold-same","cold-distinct","warm-same","delay-same"}{t.Run(lane,func(t *testing.T){
  for pair:=range 5{for a:=range 2{
   mode:=(pair+a)%2!=0;ma1235Mode.Store(mode)
   s,e=OpenStore(root);mustOK(t,e);rs,e:=remoteStoreFor(root);mustOK(t,e)
   h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
   c:=&remoteReadIndexes;c.Lock()
   if len(ma1235Flights)!=0{t.Errorf("leftover flight")}
   clear(c.m);c.order=nil;c.used=0;c.Unlock()
   makeReq:=func(i int)*http.Request{
     k:=0;if lane=="cold-distinct"{k=i}
     req:=mustSignedRequest(t,signer,http.MethodGet,fmt.Sprintf("%s/b/key-%d",srv.URL,k),nil)
     lo:=160+65537*i;req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095))
     return req
   }
   exact:=func(req *http.Request,i int) error{
    k:=0;if lane=="cold-distinct"{k=i}
    lo:=160+65537*i
    resp,e:=srv.Client().Do(req);if e!=nil{return e}
    data,e:=io.ReadAll(resp.Body);resp.Body.Close();if e!=nil{return e}
    if resp.StatusCode!=206||!bytes.Equal(data,bs[k][lo:lo+4096]){return fmt.Errorf("range changed: %d %d",k,resp.StatusCode)}
    return nil
   }
   wait:=func(){
     deadline:=time.Now().Add(6*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("prefetch unsettled")}
   }
   ma1235Delay.Store(0)
   if lane=="warm-same"{mustOK(t,exact(makeReq(0),0));wait()}
   if lane=="delay-same"{ma1235Delay.Store(int64(time.Millisecond))}
   var reqs []*http.Request
   for i:=range 8{reqs=append(reqs,makeReq(i))}
   var aStats,bStats runtime.MemStats
   runtime.GC();runtime.ReadMemStats(&aStats)
   traffic:=rs.snapshot();p,o,d,j:=ma1235Parsed.Load(),ma1235Opened.Load(),ma1235Read.Load(),ma1235Joined.Load()
   var wg sync.WaitGroup
   gate:=make(chan struct{})
   for i,req:=range reqs{wg.Go(func(){<-gate;if e:=exact(req,i);e!=nil{t.Error(e)}})}
   start:=time.Now();close(gate);wg.Wait();wall:=time.Since(start)
   wait()
   runtime.ReadMemStats(&bStats);done:=rs.snapshot()
   parsed,joined,opened:=ma1235Parsed.Load()-p,ma1235Joined.Load()-j,ma1235Opened.Load()-o
   switch lane{
   case "warm-same":if parsed!=0||joined!=0{t.Fatal("warm control parsed",parsed,joined)}
   case "cold-distinct":if parsed<8{t.Fatal("distinct paths missing",parsed)}
   default:if parsed<1||mode&&parsed!=1{t.Fatal("cold load count",parsed,lane,mode)}
   }
   t.Logf("lane=%s pair=%d coalesced=%t idx=%d signed=8 opened=%d parse=%d joined=%d index_bytes=%d alloc=%d wall=%d gets=%d wire=%d",lane,pair,mode,idx,opened,parsed,joined,ma1235Read.Load()-d,bStats.TotalAlloc-aStats.TotalAlloc,wall.Nanoseconds(),done.Gets-traffic.Gets,done.GetBytes-traffic.GetBytes)
   srv.Close();mustOK(t,s.Close());closeRemoteStore(root)
  }}
 })}
}
