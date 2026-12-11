package main
import("bytes";"fmt";"io";"net/http/httptest";"os";"runtime";"sync";"sync/atomic";"syscall";"testing";"time")
var ma1204Stack atomic.Bool
func ma1204CPU() int64{
 var r syscall.Rusage; if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1204SparseProbe(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,lim:=range []int64{32<<20,0}{for pair:=0;pair<6;pair++{for arm:=0;arm<2;arm++{
  stack:=(pair+arm)%2!=0
  t.Run(fmt.Sprintf("%d/%d/%t",lim,pair,stack),func(t *testing.T){
   ma1204Stack.Store(stack)
   root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   keys:=[]string{"curl","pingora"};bodies:=make(map[string][]byte)
   for _,f:=range []struct{k,p string}{{"curl","../../lr430/inputs/curl-8.14.1.tar.gz"},{"pingora","../../lr442/inputs/pingora-0.6.0.tar.gz"}}{
    body,e:=os.ReadFile(f.p);mustOK(t,e);bodies[f.k]=body
    _,e=s.PutObject("b",f.k,body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
   }
   mustOK(t,s.Close())
   _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   backend:=newDF22Remote(t);df22Init(t,root,backend,"ma1204")
   remoteDiskCacheBytes=lim
   s,e=OpenStore(root);mustOK(t,e)
   o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
   off,e:=s.remoteOffload(o);mustOK(t,e);if off.VerifyBytes!=off.ObjectBytes{t.Fatal("did not verify offload")}
   mustOK(t,s.Close());closeRemoteStore(root)
   if lim>0{
    s,e=OpenStore(root);mustOK(t,e)
    rs,e:=remoteStoreFor(root);mustOK(t,e)
    h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
    for _,k:=range keys{
     l:=len(bodies[k])/2; r:=l+64<<10
     res:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+k,nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",l,r-1)})
     got,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
     if res.StatusCode!=206||!bytes.Equal(got,bodies[k][l:r]){t.Fatal("seed response changed",k)}
    }
    srv.Close();deadline:=time.Now().Add(5*time.Second)
    for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0||rs.snapshot().DiskWrites==0{t.Fatal("did not seed sparse cache")}
    mustOK(t,s.Close());closeRemoteStore(root)
   }
   for _,cold:=range []bool{true,false}{
    s,e=OpenStore(root);mustOK(t,e)
    rs,e:=remoteStoreFor(root);mustOK(t,e);startStats:=rs.snapshot()
    h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    start,cpuStart:=time.Now(),ma1204CPU()
    var all sync.WaitGroup
    for _,k:=range keys{all.Go(func(){
     body:=bodies[k];n:=1;if !cold{n=12}
     for i:=0;i<n;i++{
      l,r:=0,len(body);header:=map[string]string(nil);code:=200
      if !cold{l=128+(i*137733)%(len(body)-4096);r=l+4096;header=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",l,r-1)};code=206}
      res:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+k,nil,header)
      got,e:=io.ReadAll(res.Body);res.Body.Close()
      if e!=nil||res.StatusCode!=code||!bytes.Equal(got,body[l:r]){t.Errorf("signed content mismatch %s case %d: %v",k,i,e);return}
     }
    })}
    all.Wait()
    stop:=time.Now().Add(6*time.Second)
    for rs.ahead.Load()!=0&&time.Now().Before(stop){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0{t.Fatal("pending prefetch")}
    cpu,wall:=ma1204CPU()-cpuStart,time.Since(start);runtime.ReadMemStats(&b)
    st:=rs.snapshot();writes,gets,wire:=st.DiskWrites-startStats.DiskWrites,st.Gets-startStats.Gets,st.GetBytes-startStats.GetBytes
    if lim==0&&writes!=0{t.Fatal("disabled disk wrote")} 
    if lim!=0&&cold&&writes==0{t.Fatal("cold path did not write cache")}
    if lim!=0&&!cold&&gets!=0{t.Fatal("warm persisted path fetched again",gets)}
    t.Logf("limit=%d pair=%d stack=%t cold=%t cpu=%d wall=%d alloc=%d mallocs=%d stack_inuse_before=%d stack_inuse_after=%d wire=%d gets=%d writes=%d misses=%d hits=%d",lim,pair,stack,cold,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,a.StackInuse,b.StackInuse,wire,gets,writes,st.DiskMisses-startStats.DiskMisses,st.DiskHits-startStats.DiskHits)
    srv.Close();mustOK(t,s.Close());closeRemoteStore(root)
   }
  })
 }}}
}

func TestMA1204ProbeOwnership(t *testing.T){
 c:=openRemoteDiskCache(t.TempDir(),32<<20,new(remoteStats));if c==nil{t.Fatal("cache open")}
 defer c.close()
 const name="slots.rpc"
 a,b:=genRandomBytes(1204,int(remotePageBytes)),genRandomBytes(204,911)
 c.put(name,1,a);c.put(name,8,b)
 var work []byte
 if _,ok:=c.getWithScratch(name,0,len(a),&work);ok||cap(work)<len(a)+8{t.Fatal("expected scratch on disk hole")}
 previous,ok:=c.getWithScratch(name,1,len(a),&work)
 if !ok||work!=nil||!bytes.Equal(previous,a){t.Fatal("full slot ownership")}
 if _,ok:=c.getWithScratch(name,7,len(a),&work);ok{t.Fatal("read disk hole")}
 got,ok:=c.getWithScratch(name,8,len(b),&work)
 if !ok||work!=nil||!bytes.Equal(got,b)||!bytes.Equal(previous,a){t.Fatal("short slot or prior hit changed")}
}
