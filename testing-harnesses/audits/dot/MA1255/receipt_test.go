package main
import(
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "net/http/httptest"
 "os"
 "runtime"
 "slices"
 "sync/atomic"
 "testing"
)
type ma1255Owner struct{first string;many map[string]struct{}}
var ma1255Use atomic.Bool
var ma1255Observe func([][]offloadMember,map[int32]map[string]struct{},map[int32]ma1255Owner)
func TestMA1255OrdinaryCohorts(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false
 t.Cleanup(func(){smallObjectSegments=old;ma1255Observe=nil})
 for _,aliases:=range []int{0,80}{t.Run(fmt.Sprint(aliases),func(t *testing.T){
  root:=t.TempDir()
  s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
  release,e:=os.ReadFile("../../lr430/inputs/nginx-1.28.0.tar.gz");mustOK(t,e)
  _,e=s.PutObject("b","heldout",release,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  for i:=range 15{
   d:=genRandomBytes(int64(125510+i),2<<20)
   _,e=s.PutObject("b",fmt.Sprintf("root-%02d",i),d,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  }
  for i:=range aliases{_,e=s.PutObject("b",fmt.Sprintf("alias-%02d",i),release,"application/octet-stream",nil);mustOK(t,e)}
  s.sealSegments()
  rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
  _,e=s.repack(rr,repackOptions{MaxLivePercent:100,TargetBytes:256<<10,ConsolidateBelow:5<<20,ConsolidateMin:2});mustOK(t,e)
  mustOK(t,s.Close())
  _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  be:=newDF22Remote(t);df22Init(t,root,be,"ma1255")
  s,e=OpenStore(root);mustOK(t,e);defer s.Close()
  o:=DefaultRemoteOffloadOptions()
  var stamps []string
  count:=[4]int{}
  observe:=func(gr [][]offloadMember,orig map[int32]map[string]struct{},alt map[int32]ma1255Owner){
   stamps=nil;count=[4]int{}
   // Ownership counts exclude metadata packs not present in planned groups.
   pk:=s.packSnap();indices:=map[string]int32{}
   for i,p:=range pk.packs{indices[p.id]=int32(i)}
   for _,g:=range gr{
    stamps=append(stamps,"start")
    for _,p:=range g{
     stamps=append(stamps,p.info.id,p.cohort)
     idx:=indices[p.info.id]
     n:=len(orig[idx])
     if v:=alt[idx];v.many!=nil{n=len(v.many)}else if v.first!=""{n=1}
     switch{case n==0:count[0]++;case n==1:count[1]++;case n<=remoteCohortKeys:count[2]++;default:count[3]++}
    }
   }
  }
  ma1255Use.Store(false);ma1255Observe=observe
  old,e:=s.remoteOffload(o);mustOK(t,e)
  if old.Packs<48||old.Bundles<1{t.Fatal("wide safe fixture did not exercise bundle membership",old)}
  wantOrder,wantCounts:=slices.Clone(stamps),count
  want,e:=json.Marshal(old);mustOK(t,e)
  ma1255Use.Store(true)
  pos,e:=s.remoteOffload(o);mustOK(t,e);got,e:=json.Marshal(pos);mustOK(t,e)
  if !bytes.Equal(want,got)||!slices.Equal(wantOrder,stamps)||count!=wantCounts{t.Fatal("ordered cohort plan differs",wantCounts,count)}
  if aliases>0&&count[3]==0{t.Fatal("shared cap was not exercised")}
  ma1255Observe=nil
  t.Logf("aliases=%d packs=%d none=%d single=%d many=%d shared=%d bundled=%d",aliases,old.Packs,count[0],count[1],count[2],count[3],old.Bundles)
  for pair:=range 5{for arm:=range 2{
   mode:=(pair+arm)%2;ma1255Use.Store(mode!=0);runtime.GC()
   var x,y runtime.MemStats;runtime.ReadMemStats(&x);start:=fb13CPU()
   var p RemoteOffloadReport
   for range 8{p,e=s.remoteOffload(o);mustOK(t,e)}
   cpu:=fb13CPU()-start;runtime.ReadMemStats(&y)
   b,e:=json.Marshal(p);mustOK(t,e)
   if !bytes.Equal(want,b){t.Fatal("dry report differs under timed replay")}
   t.Logf("aliases=%d pair=%d mode=%d cpu=%d alloc=%d",aliases,pair,mode,cpu,y.TotalAlloc-x.TotalAlloc)
  }}
  o.Apply=true;ma1255Use.Store(true)
  app,e:=s.remoteOffload(o);mustOK(t,e)
  if app.Packs!=old.Packs||app.Bundles!=old.Bundles||app.VerifyBytes!=app.ObjectBytes{t.Fatal("applied plan mismatch",app)}
  h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h);defer srv.Close()
  for _,lo:=range []int{19,len(release)/2,len(release)-4096}{
   r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/heldout",nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+4095)})
   got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
   if r.StatusCode!=206||!bytes.Equal(got,release[lo:lo+4096]){t.Fatal("signed bundle readback changed")}
  }
  deep,e:=s.Verify(true);mustOK(t,e);if !deep.OK(){t.Fatal(deep.Issues)}
 })}
}
