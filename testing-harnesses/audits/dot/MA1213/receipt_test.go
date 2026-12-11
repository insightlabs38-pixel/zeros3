package main
import("bytes";"fmt";"io";"net/http";"net/http/httptest";"os";"sync/atomic";"testing";"time")
func ma1213Backend(t *testing.T,width int,armed *atomic.Bool)*df22Remote{
 root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);t.Cleanup(func(){mustOK(t,s.Close())})
 const bucket="remote-packs"
 mustOK(t,s.CreateBucket(bucket))
 creds:=Credentials{AccessKeyID:"ma1213FixtureLocalKey",SecretAccessKey:"ma1213 fixture-only access secret"}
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
func TestMA1213BundleExact(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,corpus:=range []struct{path,name string}{{"../../lr430/inputs/curl-8.14.1.tar.gz","curl"},{"../../lr442/inputs/pingora-0.6.0.tar.gz","pingora"},{"../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz","sqlite"}}{
  for _,bundle:=range []bool{false,true}{
   for _,capBytes:=range []int64{2<<20,8<<20,64<<20}{t.Run(fmt.Sprintf("%s/%t/cap%d",corpus.name,bundle,capBytes),func(t *testing.T){
    const width=2
    old:=remoteCacheBytes;remoteCacheBytes=capBytes;t.Cleanup(func(){remoteCacheBytes=old})
    body,e:=os.ReadFile(corpus.path);mustOK(t,e)
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","archive",body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
    reach,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    rep,e:=s.repack(reach,repackOptions{TargetBytes:384<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    mustOK(t,s.Close())
    moved,e:=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    if moved.PacksMoved<2{t.Fatal("fixture not split",moved.PacksMoved,rep)}
    var armed atomic.Bool;backend:=ma1213Backend(t,width,&armed);df22Init(t,root,backend,"ma1213")
    remoteDiskCacheBytes=0
    s,e=OpenStore(root);mustOK(t,e)
    o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
    if bundle{o.BundleBelow=2<<20;o.BundleTarget=3<<20}
    off,e:=s.remoteOffload(o);mustOK(t,e);mustOK(t,s.Close());closeRemoteStore(root)
    if bundle&&off.Bundles==0{t.Fatal("bundle treatment not exercised",off)}
    armed.Store(true)
    for repeat:=0;repeat<3;repeat++{
    for _,view:=range []string{"whole","middle","prefix"}{
     s,e=OpenStore(root);mustOK(t,e)
     rs,e:=remoteStoreFor(root);mustOK(t,e);before:=rs.snapshot()
     a,b:=0,len(body)
     if view=="middle"{a,b=len(body)/3,len(body)/3+768<<10}
     if view=="prefix"{b=384<<10}
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
     head:=map[string]string(nil);code:=200
     if view!="whole"{head=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,b-1)};code=206}
     start:=time.Now()
     res:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/archive",nil,head)
     var firstByte [1]byte
     _,e=io.ReadFull(res.Body,firstByte[:]);mustOK(t,e)
     first:=time.Since(start)
     got,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
     done:=time.Since(start);srv.Close();got=append(firstByte[:],got...)
     if res.StatusCode!=code||!bytes.Equal(got,body[a:b]){t.Fatal("signed response changed",res.StatusCode,a,b)}
     deadline:=time.Now().Add(5*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("prefetch failed to settle")}
     after:=rs.snapshot()
     t.Logf("corpus=%s bundled=%t view=%s repeat=%d wire=%d gets=%d cap=%d first_ns=%d done_ns=%d",corpus.name,bundle,view,repeat,after.GetBytes-before.GetBytes,after.Gets-before.Gets,capBytes,first.Nanoseconds(),done.Nanoseconds())
     if !bundle&&view=="prefix"&&after.Gets!=before.Gets{t.Fatal("local prefix fetched remotely")}
     mustOK(t,s.Close());closeRemoteStore(root)
    }}
   })}
  }
 }
}

func TestMA1213BundleWindowUnion(t *testing.T){
 rs:=[][2]int64{{33300,35000},{-7,16383},{16000,16389},{70000,80000}}
 first:=remoteBundleWindows(rs,42000,0)
 if len(first)!=2||first[0]!=[2]int64{0,32768}||first[1]!=[2]int64{32768,42000}{t.Fatal("aligned clipping",first)}
 joint:=remoteBundleWindows(first,42000,0)
 if len(joint)!=1||joint[0]!=[2]int64{0,42000}{t.Fatal("aligned touching union",joint)}
 separate:=remoteBundleWindows([][2]int64{{0,1000},{35000,36000}},42000,0)
 if len(separate)!=2||separate[0]!=[2]int64{0,16384}||separate[1]!=[2]int64{32768,42000}{t.Fatal("uncosted inter-pack gap",separate)}
}
