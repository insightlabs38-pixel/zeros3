package main
import("bytes";"fmt";"io";"net/http/httptest";"runtime";"strconv";"sync/atomic";"syscall";"testing";"time")
var ma1225Mode,ma1225Hits,ma1225Depth,ma1225Tail,ma1225Second atomic.Int64
func ma1225CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1225SignedLRU(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 const n=80
 for _,useChunkCache:=range []bool{false,true}{t.Run(fmt.Sprint(useChunkCache),func(t *testing.T){
  mb:=int64(0);if useChunkCache{mb=chunkCacheDefaultBytes>>20}
  t.Setenv("ZEROS3_CHUNK_CACHE_MIB",strconv.FormatInt(mb,10))
  root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
  bodies:=make([][]byte,n);keys:=make([]string,n)
  for i:=range bodies{
   bodies[i]=genRandomBytes(int64(122500+i),1_200_000);keys[i]=fmt.Sprintf("obj-%d",i)
   _,e=s.PutObject("b",keys[i],bodies[i],"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  }
  mustOK(t,s.Close())
  _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  be:=newDF22Remote(t);s=df23Offload(t,root,be,"")
  eligible:=0
  for _,p:=range s.packSnap().packs{if b:=remoteBodyAt(p.path);b!=nil&&b.side.ReadIndexBytes>0{eligible++}}
  if eligible<n/2{t.Fatal("expected real offloaded index coverage",eligible,n)}
  t.Logf("offloaded_index_roots=%d",eligible)
  mustOK(t,s.Close());closeRemoteStore(root)
  for _,lane:=range []string{"same","pair","rotate"}{
   for pair:=0;pair<5;pair++{for arm:=0;arm<3;arm++{
    mode:=int64((pair+arm)%3);ma1225Mode.Store(mode)
    s,e=OpenStore(root);mustOK(t,e);rs,e:=remoteStoreFor(root);mustOK(t,e)
    h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
    c:=&remoteReadIndexes;c.Lock();clear(c.m);c.order=nil;c.used=0;c.Unlock()
    signed:=func(j,i int){
      body:=bodies[j];lo:=256+(i*8191)%(len(body)-4096-256)
      r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+keys[j],nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+4095)})
      got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e);if r.StatusCode!=206||!bytes.Equal(got,body[lo:lo+4096]){t.Fatal("signed bytes changed",lane,i,j)}
    }
    for i:=0;i<n;i++{signed(i,0)}
    wait:=func(){
     end:=time.Now().Add(7*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(end){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("unsettled")}
    }
    wait()
    c.Lock();stockRows:=len(c.order);c.Unlock()
    if stockRows<n/2{t.Fatal("deep LRU not exercised",stockRows)}
    var x,y runtime.MemStats;runtime.GC();runtime.ReadMemStats(&x)
    t0,cpu0:=time.Now(),ma1225CPU()
    b:=rs.snapshot();h0,d0,t0n,u0:=ma1225Hits.Load(),ma1225Depth.Load(),ma1225Tail.Load(),ma1225Second.Load()
    const reps=128
    for i:=0;i<reps;i++{
     j:=n-1
     if lane=="pair"{j=n-1-i%2}
     if lane=="rotate"{j=(17*i)%n}
     signed(j,i+1)
    }
    wait();cpu,wall:=ma1225CPU()-cpu0,time.Since(t0);runtime.ReadMemStats(&y);a:=rs.snapshot()
    t.Logf("chunkcache=%t lane=%s pair=%d mode=%d rows=%d signed=%d hits=%d depth_sum=%d tail=%d second=%d cpu=%d wall=%d wire=%d gets=%d alloc=%d",useChunkCache,lane,pair,mode,stockRows,reps,ma1225Hits.Load()-h0,ma1225Depth.Load()-d0,ma1225Tail.Load()-t0n,ma1225Second.Load()-u0,cpu,wall,a.GetBytes-b.GetBytes,a.Gets-b.Gets,y.TotalAlloc-x.TotalAlloc)
    srv.Close();mustOK(t,s.Close());closeRemoteStore(root)
   }}
  }
 })}
}
