package main
import("bytes";"cmp";"fmt";"io";"net/http/httptest";"os";"slices";"sync/atomic";"testing";"time")
var ma1199Watching atomic.Bool
var ma1199Plans,ma1199Multi,ma1199Split,ma1199Join,ma1199ProjectedSplit,ma1199ProjectedJoin atomic.Int64
type ma1199Key struct{root,key,sha string;size int64}
func ma1199Windows(in [][2]int64, size, gap, piece int64)(wire,gets int64){
 in=slices.Clone(in)
 slices.SortFunc(in,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])})
 count:=func(lo,hi int64){
  lo,hi=max(0,lo),min(size,hi)
  if lo>=hi{return}
  first,last:=lo/remotePageBytes,(hi-1)/remotePageBytes
  n:=last-first+1
  wire+=min(size,(last+1)*remotePageBytes)-first*remotePageBytes
  gets+=(n+piece-1)/piece
 }
 if len(in)==0{return}
 lo,hi:=in[0][0],in[0][1]
 for _,r:=range in[1:]{if r[0]<=hi+gap{hi=max(hi,r[1])}else{count(lo,hi);lo,hi=r[0],r[1]}}
 count(lo,hi);return
}
func ma1199Observe(m map[*remoteBody][][2]int64){
 if len(m)==0{return}
 ma1199Plans.Add(1)
 type group struct{r [][2]int64; packs int; gap,piece int64}
 g:=map[ma1199Key]group{}
 for b,rs:=range m{
  st,e:=remoteStoreFor(b.root);if e!=nil{continue}
  side:=b.side
  k:=ma1199Key{b.root,side.Key,side.ObjectSHA256,side.ObjectSize}
  spot:=g[k];spot.r=append(spot.r,rs...);spot.packs++;spot.gap,spot.piece=st.gapBytes(),max(1,st.pieceBytes()/remotePageBytes)
  g[k]=spot
  n,j:=ma1199Windows(rs,k.size,spot.gap,spot.piece)
  ma1199Split.Add(n);ma1199ProjectedSplit.Add(j)
 }
 for k,spot:=range g{
  if spot.packs>1{ma1199Multi.Add(1)}
  n,j:=ma1199Windows(spot.r,k.size,spot.gap,spot.piece)
  ma1199Join.Add(n);ma1199ProjectedJoin.Add(j)
 }
}
func TestMA1199RemotePlanGeometry(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,corpus:=range []struct{path,name string}{{"../../lr430/inputs/curl-8.14.1.tar.gz","curl"},{"../../lr442/inputs/pingora-0.6.0.tar.gz","pingora"}}{
  for _,bundle:=range []bool{false,true}{
   t.Run(fmt.Sprintf("%s/%t",corpus.name,bundle),func(t *testing.T){
    body,e:=os.ReadFile(corpus.path);mustOK(t,e)
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    _,e=s.PutObject("b","archive",body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
    reach,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    rep,e:=s.repack(reach,repackOptions{TargetBytes:384<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    mustOK(t,s.Close())
    moved,e:=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    if moved.PacksMoved<2{t.Fatal("fixture not split",moved.PacksMoved,rep)}
    backend:=newDF22Remote(t);df22Init(t,root,backend,"ma1199")
    remoteDiskCacheBytes=0
    s,e=OpenStore(root);mustOK(t,e)
    o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
    if bundle{o.BundleBelow=2<<20;o.BundleTarget=3<<20}
    off,e:=s.remoteOffload(o);mustOK(t,e);mustOK(t,s.Close());closeRemoteStore(root)
    if bundle&&off.Bundles==0{t.Fatal("bundle treatment not exercised",off)}
    for _,view:=range []string{"whole","middle","prefix"}{
     s,e=OpenStore(root);mustOK(t,e)
     rs,e:=remoteStoreFor(root);mustOK(t,e);before:=rs.snapshot()
     for _,p:=range []*atomic.Int64{&ma1199Plans,&ma1199Multi,&ma1199Split,&ma1199Join,&ma1199ProjectedSplit,&ma1199ProjectedJoin}{p.Store(0)}
     a,b:=0,len(body)
     if view=="middle"{a,b=len(body)/3,len(body)/3+768<<10}
     if view=="prefix"{b=384<<10}
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
     ma1199Watching.Store(true)
     head:=map[string]string(nil);code:=200
     if view!="whole"{head=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,b-1)};code=206}
     res:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/archive",nil,head)
     got,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e);srv.Close()
     if res.StatusCode!=code||!bytes.Equal(got,body[a:b]){t.Fatal("signed response changed",res.StatusCode,a,b)}
     deadline:=time.Now().Add(5*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("prefetch failed to settle")}
     ma1199Watching.Store(false)
     after:=rs.snapshot()
     t.Logf("corpus=%s bundled=%t view=%s packs=%d remote_objects=%d plan_calls=%d multi_pack_keys=%d projected_split_wire=%d projected_join_wire=%d projected_split_gets=%d projected_join_gets=%d native_wire=%d native_gets=%d",corpus.name,bundle,view,off.Packs,off.Objects,ma1199Plans.Load(),ma1199Multi.Load(),ma1199Split.Load(),ma1199Join.Load(),ma1199ProjectedSplit.Load(),ma1199ProjectedJoin.Load(),after.GetBytes-before.GetBytes,after.Gets-before.Gets)
     mustOK(t,s.Close());closeRemoteStore(root)
    }
   })
  }
 }
}
