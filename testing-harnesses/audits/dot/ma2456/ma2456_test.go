package main
import (
 "bytes"
 "fmt"
 "testing"
 "time"
)
type ma2456Chunk struct{sum [32]byte;bytes []byte;b *remoteBody;lo,hi int64}
func TestMA2456WholePrefetchBundlePageRuns(t *testing.T){
 g1CDCSpecific(t,"layout")
 oldSmall,oldPack,oldDisk,oldAhead:=smallObjectSegments,directPackTarget,remoteDiskCacheBytes,remoteReadahead
 smallObjectSegments=false;directPackTarget=256<<10;remoteDiskCacheBytes=0;remoteReadahead=true
 defer func(){smallObjectSegments=oldSmall;directPackTarget=oldPack;remoteDiskCacheBytes=oldDisk;remoteReadahead=oldAhead;ma2456Coalesce.Store(false)}()
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 const size=1_500_000
 var bodies [6][]byte
 for i:=range bodies{
  bodies[i]=b4Body(2456+i,size)
  _,e=s.PutObject("b",fmt.Sprintf("o-%d",i),bodies[i],"application/octet-stream",nil);mustOK(t,e)
 }
 s.sealSegments();mustOK(t,s.Close())
 m,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 if m.PacksMoved<4{t.Fatal("fixture lacked distinct pack members")}
 backend:=newDF22Remote(t)
 s=df23Offload(t,dir,backend,"");defer s.Close()
 st:=s.packSnap()
 var all []ma2456Chunk
 var near []ma2456Chunk
 for i,body:=range bodies{
  _,m,e:=s.headServed("b",fmt.Sprintf("o-%d",i));mustOK(t,e)
  var last ma2456Chunk
  for z:=range m.chunkCount(){
   id:=m.sum(z);loc,ok:=st.lookup(id)
   if !ok||int(loc.pack)>=len(st.packs){last=ma2456Chunk{};continue}
   pk:=&st.packs[loc.pack];b:=remoteBodyAt(pk.path)
   if b==nil{last=ma2456Chunk{};continue}
   start:=m.start(z)
   r:=ma2456Chunk{id,body[start:start+m.length(z)],b,b.side.Offset+int64(loc.off)-pk.recHdr(),b.side.Offset+int64(loc.off)+int64(loc.stored)}
   if near==nil&&last.b!=nil&&last.b!=r.b&&last.b.side.Key==r.b.side.Key&&last.b.side.ObjectSHA256==r.b.side.ObjectSHA256&&
     r.lo/remotePageBytes<=(last.hi-1)/remotePageBytes+1&&last.lo/remotePageBytes<=(r.hi-1)/remotePageBytes+1{
    near=[]ma2456Chunk{last,r}
   }
   all=append(all,r);last=r
  }
 }
 if near==nil{t.Fatal("fixture did not put adjacent record pages on separate members")}
 var foreign ma2456Chunk
 for _,x:=range all{if x.b.side.Key!=near[0].b.side.Key{foreign=x;break}}
 if foreign.b==nil{t.Fatal("missing other bundle control")}
 for _,lane:=range []struct{name string;seq []ma2456Chunk}{{"adjacent",near},{"one",near[:1]},{"foreign",[]ma2456Chunk{near[0],foreign}}}{
  t.Run(lane.name,func(t *testing.T){
   for rep:=range 4{for i:=range 2{
    modern:=(rep+i)%2==1;ma2456Coalesce.Store(modern)
    closeRemoteStore(dir)
    rr,e:=remoteStoreFor(dir);mustOK(t,e)
    tbl:=newDigestTable(len(lane.seq));plan:=&wholePlan{}
    for _,p:=range lane.seq{j,_:=tbl.add(p.sum,int64(len(p.bytes)));plan.reads=append(plan.reads,uint32(j))}
    pre:=s.newWholePrefetch()
    if pre==nil{t.Fatal("expected real remote prefetch")}
    before:=rr.snapshot()
    pre.at(tbl,plan,0)
    if pre.next!=len(plan.reads){t.Fatal("probe did not admit every requested chunk")}
    limit:=time.Now().Add(4*time.Second)
    for rr.ahead.Load()!=0&&time.Now().Before(limit){time.Sleep(time.Millisecond)}
    if rr.ahead.Load()!=0{t.Fatal("prefetch did not settle")}
    partial:=remoteStatsDelta(rr.snapshot(),before)
    for _,p:=range lane.seq{
     got,e:=s.casRead(p.sum);mustOK(t,e);if !bytes.Equal(got,p.bytes){t.Fatal("verified remote chunk bytes changed")}
    }
    result:=remoteStatsDelta(rr.snapshot(),before)
    t.Logf("MA2456 row lane=%s rep=%d object=%v pregets=%d prebytes=%d gets=%d bytes=%d",lane.name,rep,modern,partial.Gets,partial.GetBytes,result.Gets,result.GetBytes)
   }}
  })
 }
}
