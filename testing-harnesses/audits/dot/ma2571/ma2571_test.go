package main
import("fmt";"maps";"reflect";"runtime";"slices";"sync";"testing";"time")
func TestMA2571NativeOrdinalEncoding(t *testing.T){
 old:=smallObjectSegments;smallObjectSegments=false
 t.Cleanup(func(){smallObjectSegments=old})
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 for i:=range 96{
  data:=genRandomBytes(int64(257100+i),2*cdcMaxChunkSize+199)
  _,e=s.PutObject("b",fmt.Sprintf("p-%03d",i),data,"application/octet-stream",nil);mustOK(t,e)
 }
 rr,e:=s.reachabilityScanOpts(reachOpts{deep:true,keepManifests:true});mustOK(t,e)
 mask:=makeWholeProofInvalid(rr.tbl.len(),rr.invalidChunks)
 var scratch []uint32;var ms []wholeMember
 for i,id:=range slices.Sorted(maps.Keys(rr.manifests)){
  var issues []VerifyIssue
  ms=s.wholeCollect(&rr,mask,id,i,&scratch,&issues,ms)
  if len(issues)>0{t.Fatal("unexpected whole collection issues",issues)}
 }
 if len(ms)!=96{t.Fatal("missing native roots")}
 withRepeat:=append(slices.Clone(ms),ms[0])
 small:=ms[:1]
 for _,lane:=range []struct{name string;members []wholeMember;compact bool}{{"unique",ms,true},{"reused",withRepeat,false},{"small",small,false}}{
  for _,budget:=range []int64{0,64<<20}{
   at:=s.wholeOrder(rr.tbl,lane.members)
   stock:=planWhole(rr.tbl,lane.members,at,budget)
   for rep:=range 3{
    for j:=range 3{
     arm:=(rep+j)%3
     var a,b runtime.MemStats
     runtime.GC();runtime.ReadMemStats(&a);start:=time.Now()
     got:=planWholeOrdinals(rr.tbl,lane.members,at,budget,arm==2)
     elapsed:=time.Since(start);runtime.ReadMemStats(&b)
     if got.implicitOrdinals!=(arm==2&&lane.compact){t.Fatal("guard disagrees",lane.name,arm,len(got.reads))}
     if got.implicitOrdinals {
      if got.seqR!=nil||got.uses!=nil||len(got.seqM)!=len(got.reads){t.Fatal("implicit plan kept dense identity arrays")}
      copyPlan:=*got;copyPlan.implicitOrdinals=false
      copyPlan.seqR=make([]int32,len(got.seqM));copyPlan.uses=make([]int32,len(got.reads))
      for k:=range copyPlan.seqR{copyPlan.seqR[k]=got.readOrdinal(k);copyPlan.uses[k]++}
      if !reflect.DeepEqual(stock,&copyPlan){t.Fatal("implicit plan expands differently")}
      for _,w:=range []int{1,3}{
       var issues []VerifyIssue;var mu sync.Mutex
       s.runWhole(rr.tbl,lane.members,got,w,func(_ int,kind,detail string){mu.Lock();issues=append(issues,VerifyIssue{Kind:kind,Detail:detail});mu.Unlock()})
       if len(issues)!=0{t.Fatal("unexpected whole proof issues",issues)}
      }
     }else if !reflect.DeepEqual(stock,got){t.Fatal("ordinary plan changed")}
     t.Logf("MA2571 lane=%s refs=%d budget=%d rep=%d arm=%d implicit=%t ns=%d bytes=%d",lane.name,len(got.seqM),budget,rep,arm,got.implicitOrdinals,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
    }
   }
  }
 }
}
