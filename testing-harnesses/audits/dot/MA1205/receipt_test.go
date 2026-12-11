package main
import("bytes";"cmp";"fmt";"io";"net/http";"net/http/httptest";"os";"slices";"sync/atomic";"testing";"time")
var ma1205Mode,ma1205Joined atomic.Int64
var ma1205Capture atomic.Bool
type ma1205Key struct{root,key,sha string;size int64}
func ma1205Intervals(in [][2]int64, size,gap int64)[][2]int64 {
 in=slices.Clone(in)
 slices.SortFunc(in,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
 if len(in)==0{return nil}
 out:=make([][2]int64,0,len(in));lo,hi:=in[0][0],in[0][1]
 emit:=func(){if lo,hi:=max(0,lo),min(size,hi);lo<hi{out=append(out,[2]int64{lo/remotePageBytes*remotePageBytes,min(size,(1+(hi-1)/remotePageBytes)*remotePageBytes)})}}
 for _,r:=range in[1:]{if r[0]<=hi+gap{hi=max(hi,r[1])}else{emit();lo,hi=r[0],r[1]}}
 emit();return out
}
func ma1205Flush(m map[*remoteBody][][2]int64,mode int64)bool{
 groups:=map[ma1205Key][]*remoteBody{}
 joined:=false
 for b:=range m{
  k:=ma1205Key{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
  groups[k]=append(groups[k],b)
  joined=joined||len(groups[k])>1
 }
 if !joined{return false}
 for k,bs:=range groups{
  st,e:=remoteStoreFor(k.root);if e!=nil{for _,b:=range bs{delete(m,b)};continue}
  st.noteObject(bs[0].side)
  if len(bs)==1{
   st.prefetch(k.key,k.size,m[bs[0]])
  }else{
   var union [][2]int64;gap:=st.gapBytes()
   for _,b:=range bs{
    if mode==2{union=append(union,ma1205Intervals(m[b],k.size,gap)...)}else{union=append(union,m[b]...)}
   }
   if mode==2{
    gap=0
    if ma1205Capture.Load(){fmt.Printf("ma1205_geometry size=%d piece=%d windows=",k.size,max(remotePageBytes,st.pieceBytes()/remotePageBytes*remotePageBytes));for _,r:=range union{fmt.Printf("%d:%d,",r[0],r[1])};fmt.Println()}
   }
   ma1205Joined.Add(1);st.ma1205PrefetchGap(k.key,k.size,union,gap)
  }
  for _,b:=range bs{delete(m,b)}
 }
 return true
}
func ma1205Backend(t *testing.T,width int,armed *atomic.Bool)*df22Remote{
 root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);t.Cleanup(func(){mustOK(t,s.Close())})
 const bucket="remote-packs"
 mustOK(t,s.CreateBucket(bucket))
 creds:=Credentials{AccessKeyID:"ma1205FixtureLocalKey",SecretAccessKey:"ma1205 fixture-only access secret"}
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
func TestMA1205BundleDelay(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,corpus:=range []struct{path,name string}{{"../../lr430/inputs/curl-8.14.1.tar.gz","curl"},{"../../lr442/inputs/pingora-0.6.0.tar.gz","pingora"},{"../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz","sqlite"}}{
  for _,bundle:=range []bool{false,true}{
   for _,width:=range []int{2,8}{t.Run(fmt.Sprintf("%s/%t/width%d",corpus.name,bundle,width),func(t *testing.T){
    body,e:=os.ReadFile(corpus.path);mustOK(t,e)
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","archive",body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
    reach,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    rep,e:=s.repack(reach,repackOptions{TargetBytes:384<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    mustOK(t,s.Close())
    moved,e:=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    if moved.PacksMoved<2{t.Fatal("fixture not split",moved.PacksMoved,rep)}
    var armed atomic.Bool;backend:=ma1205Backend(t,width,&armed);df22Init(t,root,backend,"ma1205")
    remoteDiskCacheBytes=0
    s,e=OpenStore(root);mustOK(t,e)
    o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
    if bundle{o.BundleBelow=2<<20;o.BundleTarget=3<<20}
    off,e:=s.remoteOffload(o);mustOK(t,e);mustOK(t,s.Close());closeRemoteStore(root)
    if bundle&&off.Bundles==0{t.Fatal("bundle treatment not exercised",off)}
    armed.Store(true)
    for repeat:=0;repeat<8;repeat++{for slot:=0;slot<2;slot++{
    mode:=2*int64((repeat+slot)%2)
    for _,view:=range []string{"whole","middle","prefix"}{
     s,e=OpenStore(root);mustOK(t,e)
     rs,e:=remoteStoreFor(root);mustOK(t,e);before:=rs.snapshot()
     ma1205Mode.Store(mode);ma1205Joined.Store(0);ma1205Capture.Store(false)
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
     t.Logf("corpus=%s bundled=%t view=%s mode=%d repeat=%d joined=%d wire=%d gets=%d width=%d first_ns=%d done_ns=%d",corpus.name,bundle,view,mode,repeat,ma1205Joined.Load(),after.GetBytes-before.GetBytes,after.Gets-before.Gets,width,first.Nanoseconds(),done.Nanoseconds())
     if !bundle&&ma1205Joined.Load()!=0{t.Fatal("unbundled control merged unrelated sources")}

     mustOK(t,s.Close());closeRemoteStore(root)
    }}}
   })}
  }
 }
}
