package main
import("bytes";"cmp";"fmt";"io";"net/http/httptest";"os";"slices";"sync/atomic";"testing";"time")
var ma1210Mode,ma1210Joined,ma1210BudgetReject atomic.Int64
var ma1210Capture atomic.Bool
type ma1210Key struct{root,key,sha string;size int64}
func ma1210Intervals(in [][2]int64, size,gap int64)[][2]int64 {
 in=slices.Clone(in)
 slices.SortFunc(in,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
 if len(in)==0{return nil}
 out:=make([][2]int64,0,len(in));lo,hi:=in[0][0],in[0][1]
 emit:=func(){if lo,hi:=max(0,lo),min(size,hi);lo<hi{out=append(out,[2]int64{lo/remotePageBytes*remotePageBytes,min(size,(1+(hi-1)/remotePageBytes)*remotePageBytes)})}}
 for _,r:=range in[1:]{if r[0]<=hi+gap{hi=max(hi,r[1])}else{emit();lo,hi=r[0],r[1]}}
 emit();return out
}
func ma1210Flush(m map[*remoteBody][][2]int64,mode int64)bool{
 groups:=map[ma1210Key][]*remoteBody{}
 joined:=false
 for b:=range m{
  k:=ma1210Key{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
  groups[k]=append(groups[k],b)
  joined=joined||len(groups[k])>1
 }
 if !joined{return false}
 if mode==3{
  total:=map[*remoteStore]int64{}
  for k,bs:=range groups{
   st,e:=remoteStoreFor(k.root)
   if e!=nil||st.ahead.Load()!=0{ma1210BudgetReject.Add(1);return false}
   var spans [][2]int64
   for _,b:=range bs{spans=append(spans,ma1210Intervals(m[b],k.size,st.gapBytes())...)}
   for _,r:=range ma1210Intervals(spans,k.size,0){total[st]+=((r[1]-r[0]+remotePageBytes-1)/remotePageBytes)*remotePageBytes}
   if total[st]>remoteCacheBytes/2{ma1210BudgetReject.Add(1);return false}
  }
 }
 for k,bs:=range groups{
  st,e:=remoteStoreFor(k.root);if e!=nil{for _,b:=range bs{delete(m,b)};continue}
  st.noteObject(bs[0].side)
  if len(bs)==1{
   st.prefetch(k.key,k.size,m[bs[0]])
  }else{
   var union [][2]int64;gap:=st.gapBytes()
   for _,b:=range bs{
    if mode>=2{union=append(union,ma1210Intervals(m[b],k.size,gap)...)}else{union=append(union,m[b]...)}
   }
   if mode>=2{
    gap=0
    if ma1210Capture.Load(){fmt.Printf("ma1210_geometry size=%d piece=%d windows=",k.size,max(remotePageBytes,st.pieceBytes()/remotePageBytes*remotePageBytes));for _,r:=range union{fmt.Printf("%d:%d,",r[0],r[1])};fmt.Println()}
   }
   ma1210Joined.Add(1);st.ma1210PrefetchGap(k.key,k.size,union,gap)
  }
  for _,b:=range bs{delete(m,b)}
 }
 return true
}
func TestMA1210RemotePlanGeometry(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,corpus:=range []struct{path,name string}{{"../../lr430/inputs/curl-8.14.1.tar.gz","curl"},{"../../lr442/inputs/pingora-0.6.0.tar.gz","pingora"},{"../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz","sqlite"}}{
  for _,bundle:=range []bool{false,true}{
   for _,capBytes:=range []int64{2<<20,64<<20}{t.Run(fmt.Sprintf("%s/%t/%d",corpus.name,bundle,capBytes),func(t *testing.T){
    old:=remoteCacheBytes;remoteCacheBytes=capBytes;t.Cleanup(func(){remoteCacheBytes=old})
    body,e:=os.ReadFile(corpus.path);mustOK(t,e)
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","archive",body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
    reach,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    rep,e:=s.repack(reach,repackOptions{TargetBytes:384<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    mustOK(t,s.Close())
    moved,e:=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    if moved.PacksMoved<2{t.Fatal("fixture not split",moved.PacksMoved,rep)}
    backend:=newDF22Remote(t);df22Init(t,root,backend,"ma1210")
    remoteDiskCacheBytes=0
    s,e=OpenStore(root);mustOK(t,e)
    o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
    if bundle{o.BundleBelow=2<<20;o.BundleTarget=3<<20}
    off,e:=s.remoteOffload(o);mustOK(t,e);mustOK(t,s.Close());closeRemoteStore(root)
    if bundle&&off.Bundles==0{t.Fatal("bundle treatment not exercised",off)}
    for repeat:=0;repeat<6;repeat++{for slot:=0;slot<3;slot++{
    mode:=[]int64{0,2,3}[(repeat+slot)%3]
    for _,view:=range []string{"whole","middle","prefix"}{
     s,e=OpenStore(root);mustOK(t,e)
     rs,e:=remoteStoreFor(root);mustOK(t,e);before:=rs.snapshot()
     ma1210Mode.Store(mode);ma1210Joined.Store(0);ma1210BudgetReject.Store(0);ma1210Capture.Store(false)
     a,b:=0,len(body)
     if view=="middle"{a,b=len(body)/3,len(body)/3+768<<10}
     if view=="prefix"{b=384<<10}
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
     head:=map[string]string(nil);code:=200
     if view!="whole"{head=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,b-1)};code=206}
     res:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/archive",nil,head)
     got,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e);srv.Close()
     if res.StatusCode!=code||!bytes.Equal(got,body[a:b]){t.Fatal("signed response changed",res.StatusCode,a,b)}
     deadline:=time.Now().Add(5*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("prefetch failed to settle")}
     after:=rs.snapshot()
     t.Logf("corpus=%s bundled=%t view=%s mode=%d repeat=%d joined=%d wire=%d gets=%d cap=%d budget_reject=%d",corpus.name,bundle,view,mode,repeat,ma1210Joined.Load(),after.GetBytes-before.GetBytes,after.Gets-before.Gets,capBytes,ma1210BudgetReject.Load())
     if !bundle&&ma1210Joined.Load()!=0{t.Fatal("unbundled control merged unrelated sources")}

     mustOK(t,s.Close());closeRemoteStore(root)
    }}}
   })}
  }
 }
}
