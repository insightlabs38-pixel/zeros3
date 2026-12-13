package main
import(
 "fmt"
 "maps"
 "slices"
 "sync"
 "strings"
 "testing"
 "time"
 "runtime"
)
type ma2552Issue struct{ j int; kind,detail string }
func TestMA2552NativeOneUseRing(t *testing.T){
 oldSegments:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=oldSegments}()
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 // Distinct actual multi-chunk objects, with enough reads to wrap the
 // prefetch-window ring many times.
 for i:=range 96{
  body:=genRandomBytes(int64(16201+i),2*cdcMaxChunkSize+18)
  _,e=s.PutObject("b",fmt.Sprintf("p%04d",i),body,"application/octet-stream",nil);mustOK(t,e)
 }
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 if !rr.ok()||len(rr.manifests)!=96{t.Fatal("bad native fixture")}
 uuids:=slices.Sorted(maps.Keys(rr.manifests))
 var ms []wholeMember
 bad:=make([]bool,rr.tbl.len())
 var scratch []uint32
 for i,id:=range uuids{
  var issues []VerifyIssue
  ms=s.wholeCollect(&rr,bad,id,i,&scratch,&issues,ms)
  if len(issues)!=0{t.Fatal("unexpected scan issue")}
 }
 p:=planWhole(rr.tbl,ms,s.wholeOrder(rr.tbl,ms),verifyReuseBudget())
 if len(ms)!=96||len(p.reads)<256||len(p.seqR)!=len(p.reads){t.Fatal("fixture does not use the ring",len(ms),len(p.reads))}
 cmpIssues:=func(a,b ma2552Issue)int{return a.j-b.j}
 for _,mode:=range []string{"healthy","logical-mismatch","late-removal"}{
  switch mode{
  case "logical-mismatch":ms[5].want[0]^=1
  case "late-removal":removeChunkAnyLayout(t,s,rr.tbl.keys[p.reads[7]])
  }
  for _,workers:=range []int{1,3}{
   wantSlots:=1
   if workers>1{wantSlots=2*workers}
   gotSlots,ok:=wholeRunReadSlots(p,workers)
   if !ok||gotSlots!=wantSlots{t.Fatal("bounded slot calculation wrong")}
   run:=func(old bool)[]ma2552Issue{
    var issues []ma2552Issue
    var mu sync.Mutex
    emit:=func(j int,k,d string){mu.Lock();issues=append(issues,ma2552Issue{j,k,d});mu.Unlock()}
    if old{ma2552OldRun(s,rr.tbl,ms,p,workers,emit)}else{s.runWhole(rr.tbl,ms,p,workers,emit)}
    slices.SortFunc(issues,cmpIssues)
    return issues
   }
   a,b:=run(true),run(false)
   if !slices.Equal(a,b)||(mode=="healthy"&&len(b)!=0)||(mode!="healthy"&&len(b)==0){
    t.Fatalf("%s/%d proof mismatch: %+v / %+v",mode,workers,a,b)
   }
   if mode=="logical-mismatch"&&(len(b)!=1||!strings.Contains(b[0].detail,"whole-object sha256")){
    t.Fatal("expected one logical failure",b)
   }
   if mode=="late-removal"{
    noticed:=false
    for _,v:=range b{noticed=noticed||strings.Contains(v.detail,"could not be re-read")}
    if !noticed{t.Fatal("expected actual late removal failure",b)}
   }
   t.Logf("MA2552 lane=%s workers=%d reads=%d slots=%d issues=%d",mode,workers,len(p.reads),gotSlots,len(b))
  }
 }
}

func TestMA2552ReusedScheduleControl(t *testing.T){
 const total=384
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 _,e=s.PutObject("b","anchor",genRandomBytes(9406,2*cdcMaxChunkSize+19),"application/octet-stream",nil);mustOK(t,e)
 for i:=range total{
  _,_,e=s.CopyObject(CopyObjectRequest{SrcBucket:"b",SrcKey:"anchor",DstBucket:"b",DstKey:fmt.Sprintf("copy%04d",i)});mustOK(t,e)
 }
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 if !rr.ok()||len(rr.manifests)!=total+1{t.Fatal("wrong reuse control")}
 uuids:=slices.Sorted(maps.Keys(rr.manifests))
 var ms []wholeMember
 bad:=make([]bool,rr.tbl.len())
 var ref []uint32
 for i,id:=range uuids{
  var issues []VerifyIssue
  ms=s.wholeCollect(&rr,bad,id,i,&ref,&issues,ms)
  if len(issues)>0{t.Fatal("setup reported issues")}
 }
 p:=planWhole(rr.tbl,ms,s.wholeOrder(rr.tbl,ms),verifyReuseBudget())
 if len(p.reads)==len(p.seqR){t.Fatal("expected reused reads")}
 if n,once:=wholeRunReadSlots(p,3);once||n!=len(p.reads){t.Fatal("reused schedule did not fall back")}
 if n,once:=wholeRunReadSlots(&wholePlan{reads:[]uint32{0,1},seqR:[]int32{0,1}},3);once||n!=2{t.Fatal("small schedule did not fall back")}
 emit:=func(_ int,k,d string){t.Errorf("unexpected proof issue: %s %s",k,d)}
 for rep:=range 3{
  for j:=range 3{
   arm:=(j+rep)%3
   var a,b runtime.MemStats
   runtime.GC()
   runtime.ReadMemStats(&a);started:=time.Now()
   if arm<2{ma2552OldRun(s,rr.tbl,ms,p,3,emit)}else{s.runWhole(rr.tbl,ms,p,3,emit)}
   ns:=time.Since(started).Nanoseconds();runtime.ReadMemStats(&b)
   t.Logf("MA2552 reuse-control refs=%d reads=%d rep=%d arm=%d ns=%d bytes=%d",len(p.seqR),len(p.reads),rep,arm,ns,b.TotalAlloc-a.TotalAlloc)
  }
 }
}
