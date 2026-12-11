package main
import("bytes";"fmt";"io";"net/http";"net/http/httptest";"os";"sync";"sync/atomic";"testing";"time")
func ma1219Backend(t *testing.T,width int,armed *atomic.Bool)*df22Remote{
 root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);t.Cleanup(func(){mustOK(t,s.Close())})
 const bucket="remote-packs"
 mustOK(t,s.CreateBucket(bucket))
 creds:=Credentials{AccessKeyID:"ma1219FixtureLocalKey",SecretAccessKey:"ma1219 fixture-only access secret"}
 t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID",creds.AccessKeyID)
 t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY",creds.SecretAccessKey)
 sem:=make(chan struct{},width);h:=NewServer(s,creds,"us-east-1")
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method=="GET"&&armed.Load(){
   select{case sem<-struct{}{}:case <-r.Context().Done():return}
   defer func(){<-sem}()
   clock:=time.NewTimer(8*time.Millisecond);defer clock.Stop()
   select{case <-clock.C:case <-r.Context().Done():return}
  }
  h.ServeHTTP(w,r)
 }))
 t.Cleanup(srv.Close)
 return &df22Remote{url:srv.URL,store:s,bucket:bucket}
}

func TestMA1219BusySignedBundle(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,capBytes:=range []int64{2<<20,64<<20}{t.Run(fmt.Sprint(capBytes),func(t *testing.T){
  old:=remoteCacheBytes;remoteCacheBytes=capBytes;t.Cleanup(func(){remoteCacheBytes=old})
  oldDisk:=remoteDiskCacheBytes;remoteDiskCacheBytes=0;t.Cleanup(func(){remoteDiskCacheBytes=oldDisk})
  body,e:=os.ReadFile("../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz");mustOK(t,e)
  root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
  _,e=s.PutObject("b","archive",body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
  _,e=s.repack(rr,repackOptions{TargetBytes:384<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
  mustOK(t,s.Close())
  moved,e:=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  if moved.PacksMoved<2{t.Fatal("not multiple packs")}
  var armed atomic.Bool;be:=ma1219Backend(t,2,&armed);df22Init(t,root,be,"ma1219")
  s,e=OpenStore(root);mustOK(t,e)
  opt:=DefaultRemoteOffloadOptions();opt.Apply=true;opt.BundleBelow=2<<20;opt.BundleTarget=3<<20
  r,e:=s.remoteOffload(opt);mustOK(t,e)
  if r.Bundles==0||r.VerifyBytes!=r.ObjectBytes{t.Fatal("bundle and exact upload not exercised",r)}
  mustOK(t,s.Close());closeRemoteStore(root)
  armed.Store(true)
  for pass:=0;pass<4;pass++{
   s,e=OpenStore(root);mustOK(t,e)
   rs,e:=remoteStoreFor(root);mustOK(t,e)
   var frozen remotePlan
   for _,p:=range s.packSnap().packs{
    if b:=remoteBodyAt(p.path);b!=nil&&b.side.Size<b.side.ObjectSize{
     frozen.add(b,packHeaderSize,min(b.side.Size,packHeaderSize+64<<10))
    }
   }
   first:=rs.snapshot()
   rs.ahead.Store(remotePageBytes)
   grouped:=frozen.prefetchBundles()
   if grouped{t.Fatal("busy plan unexpectedly dispatched")}
   rs.ahead.Store(0)
   if now:=rs.snapshot();now.Gets!=first.Gets{t.Fatal("busy fall-through made GET")}
   h,signer:=newTestServerAndSignerFor(t,s);usr:=httptest.NewServer(h)
   var wg sync.WaitGroup;ready:=make(chan struct{})
   for reader:=0;reader<3;reader++{wg.Go(func(){
    <-ready
    lo,hi:=0,len(body);code:=200;headers:=map[string]string(nil)
    if reader==1{lo=len(body)/3+pass*19711;hi=lo+4096;code=206}
    if reader==2{lo=pass*1666;hi=lo+384<<10;code=206}
    if code==206{headers=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,hi-1)}}
    res:=doSignedRequest(t,usr.Client(),usr.URL,signer,"GET","/b/archive",nil,headers)
    got,e:=io.ReadAll(res.Body);res.Body.Close()
    if e!=nil||res.StatusCode!=code||!bytes.Equal(got,body[lo:hi]){t.Errorf("reader %d changed in pass %d: %v",reader,pass,e)}
   })}
   close(ready);wg.Wait();usr.Close()
   deadline:=time.Now().Add(5*time.Second)
   for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
   if rs.ahead.Load()!=0{t.Fatal("unsettled")}
   after:=rs.snapshot()
   t.Logf("cap=%d pass=%d wire=%d gets=%d pending_waits=%d signed=3",capBytes,pass,after.GetBytes-first.GetBytes,after.Gets-first.Gets,after.Waits-first.Waits)
   mustOK(t,s.Close());closeRemoteStore(root)
  }
 })}
}
