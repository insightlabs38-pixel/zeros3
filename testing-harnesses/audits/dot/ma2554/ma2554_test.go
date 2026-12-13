package main
import(
 "fmt"
 "maps"
 "slices"
 "strings"
 "sync"
 "testing"
)
type ma2554Issue struct{ id int;kind,detail string }
func TestMA2554SparseReuseThroughRing(t *testing.T){
 oldSegments:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=oldSegments}()
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for i:=range 94{
  _,e=s.PutObject("b",fmt.Sprintf("obj%03d",i),genRandomBytes(int64(i+8431),2*cdcMaxChunkSize+19),"application/octet-stream",nil)
  mustOK(t,e)
 }
 for i:=range 3{
  _,_,e=s.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:"obj000",DstBucket:"b",DstKey:fmt.Sprintf("replica%d",i)});mustOK(t,e)
 }
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 uuids:=slices.Sorted(maps.Keys(rr.manifests))
 if !rr.ok()||len(uuids)!=97{t.Fatal("bad native fixture")}
 var ms []wholeMember
 var ref []uint32
 bad:=make([]bool,rr.tbl.len())
 for i,k:=range uuids{
  var issues []VerifyIssue
  ms=s.wholeCollect(&rr,bad,k,i,&ref,&issues,ms)
  if len(issues)!=0{t.Fatal("unexpected scan issue")}
 }
 plan:=planWhole(rr.tbl,ms,s.wholeOrder(rr.tbl,ms),verifyReuseBudget())
 var reused int
 pick:=-1
 for i,v:=range plan.uses{if v>1{reused++;pick=i}}
 if len(plan.reads)<256||reused==0||reused>len(plan.reads)/8||pick<0{t.Fatal("bad sparse reuse fixture",reused,len(plan.reads))}
 for _,mode:=range []string{"healthy","reused-late-removal"}{
  if mode!="healthy"{removeChunkAnyLayout(t,s,rr.tbl.keys[plan.reads[pick]])}
  for _,w:=range []int{1,3}{
   n,hybrid:=wholeRunReadSlots(plan,w)
   if !hybrid{
    t.Fatal("hybrid not active",w,n)
   }
   if (w==1&&n!=1)||(w>1&&n!=2*w){t.Fatal("wrong slot limit",w,n)}
   collect:=func(old bool)[]ma2554Issue{
    var mu sync.Mutex
    var issues []ma2554Issue
    report:=func(i int,k,d string){mu.Lock();issues=append(issues,ma2554Issue{i,k,d});mu.Unlock()}
    if old{ma2554OldRun(s,rr.tbl,ms,plan,w,report)}else{s.runWhole(rr.tbl,ms,plan,w,report)}
    slices.SortFunc(issues,func(a,b ma2554Issue)int{return a.id-b.id})
    return issues
   }
   old,candidate:=collect(true),collect(false)
   if !slices.Equal(old,candidate){t.Fatalf("report differed: %+v %+v",old,candidate)}
   if mode=="healthy"&&len(candidate)!=0{t.Fatal("unexpected report")}
   if mode!="healthy"{
    for _,v:=range candidate{if !strings.Contains(v.detail,"could not be re-read"){t.Fatal("wrong error detail",v)}}
    if len(candidate)<2{t.Fatal("failed to exercise reuse of a read error")}
   }
   t.Logf("MA2554 lane=%s workers=%d reads=%d reused=%d slots=%d issues=%d",mode,w,len(plan.reads),reused,n,len(candidate))
  }
 }
}

func TestMA2554DenseFallback(t *testing.T){
 const n=512
 plan:=&wholePlan{reads:make([]uint32,n),uses:make([]int32,n)}
 for i:=range n{plan.uses[i]=2;plan.seqR=append(plan.seqR,int32(i),int32(i))}
 slots,ok:=wholeRunReadSlots(plan,4)
 if ok||slots!=n{t.Fatal("dense reuse unexpectedly selected sparse slots")}
}
