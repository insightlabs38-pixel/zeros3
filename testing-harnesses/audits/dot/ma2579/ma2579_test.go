package main
import("fmt";"maps";"reflect";"runtime";"slices";"sync";"testing";"time")
func TestMA2579NativeNarrowMembers(t *testing.T){
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 body:=genRandomBytes(257901,4<<20)
 _,e=s.PutObject("b","anchor",body,"application/octet-stream",nil);mustOK(t,e)
 for i:=range 383{
  _,_,e=s.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:"anchor",DstBucket:"b",DstKey:fmt.Sprintf("p-%04d",i)});mustOK(t,e)
 }
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 if !rr.ok()||len(rr.manifests)!=384{t.Fatal("bad native history-alias fixture")}
 var ms []wholeMember;var scratch []uint32
 bad:=makeWholeProofInvalid(rr.tbl.len(),rr.invalidChunks)
 for i,id:=range slices.Sorted(maps.Keys(rr.manifests)){
  var issues []VerifyIssue
  ms=s.wholeCollect(&rr,bad,id,i,&scratch,&issues,ms)
  if len(issues)!=0{t.Fatal("unexpected collector issues")}
 }
 if len(ms)!=384{t.Fatal("fixture was not actually multichunk")}
 for _,lane:=range []struct{label string; n,bits int}{{"small",8,32},{"narrow8",256,8},{"narrow16",384,16}}{
  members:=ms[:lane.n]
  at:=s.wholeOrder(rr.tbl,members)
  want:=planWholeOrdinals(rr.tbl,members,at,64<<20,false)
  for rep:=range 3{
   for j:=range 3{
    arm:=(j+rep)%3
    var a,b runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&a);begin:=time.Now()
    got:=planWholeOrdinals(rr.tbl,members,at,64<<20,arm==2)
    took:=time.Since(begin);runtime.ReadMemStats(&b)
    width:=32;if got.member8!=nil{width=8}else if got.member16!=nil{width=16}
    expected:=32;if arm==2{expected=lane.bits}
    if width!=expected||got.implicitOrdinals||got.eventCount()!=len(want.seqM){t.Fatal("wrong planner guard",lane.label,width,expected)}
    expanded:=*got;expanded.member8,expanded.member16=nil,nil
    expanded.seqM=make([]uint32,got.eventCount())
    for q:=range expanded.seqM{expanded.seqM[q]=got.memberAt(q)}
    if !reflect.DeepEqual(want,&expanded){t.Fatal("column expansion changed exact plan")}
    if arm==2&&rep==0{
     var gotIssues []VerifyIssue;var mu sync.Mutex
     s.runWhole(rr.tbl,members,got,3,func(_ int,kind,detail string){
      mu.Lock();gotIssues=append(gotIssues,VerifyIssue{Kind:kind,Detail:detail});mu.Unlock()
     })
     if len(gotIssues)!=0{t.Fatal("real proof changed across compressed members",gotIssues)}
    }
    t.Logf("MA2579 lane=%s width=%d roots=%d refs=%d rep=%d arm=%d ns=%d bytes=%d",lane.label,width,lane.n,got.eventCount(),rep,arm,took.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
}
