package main
import("fmt";"maps";"reflect";"runtime";"slices";"testing";"time")
func TestMA2564ReadPlacement(t *testing.T){
 forEachLayout(t,func(t *testing.T){
  s:=df87Fixture(t)
  rr:=df87Scan(t,s)
  var members []wholeMember
  var scratch []uint32
  mask:=makeWholeProofInvalid(rr.tbl.len(),rr.invalidChunks)
  for j,id:=range slices.Sorted(maps.Keys(rr.manifests)){
   var issues []VerifyIssue
   members=s.wholeCollect(&rr,mask,id,j,&scratch,&issues,members)
   if len(issues)!=0{t.Fatal(issues)}
  }
  if len(members)<8{t.Fatal("need actual multichunk members")}
  aliases:=make([]wholeMember,2048)
  for j:=range aliases{aliases[j]=members[0];aliases[j].k=int32(j)}
  for _,lane:=range []struct{name string;ms []wholeMember; wantLookup int}{{"native",members,len(members)},{"same-group",aliases,0}}{
   st:=s.packSnap()
   for _,budget:=range df87Budgets{
    control:=ma2564StockPlan(rr.tbl,lane.ms,s.wholeOrder(rr.tbl,lane.ms),budget)
    const reps=3
    for rep:=range reps{
     for j:=range 3{
      arm:=(rep+j)%3
      var a,z runtime.MemStats
      runtime.GC();runtime.ReadMemStats(&a); start:=time.Now()
      var got *wholePlan
      hits,packed:=0,0
      if arm<2 {
       got=ma2564StockPlan(rr.tbl,lane.ms,s.wholeOrder(rr.tbl,lane.ms),budget)
      }else{
       got=planWholeLocate(rr.tbl,lane.ms,func(j int)(int32,uint64){
        hits++
        if loc,ok:=st.lookup(rr.tbl.keys[lane.ms[j].refs[0]]);ok{packed++;return loc.pack+1,loc.off}
        return 0,0
       },budget)
      }
      elapsed:=time.Since(start);runtime.ReadMemStats(&z)
      if !reflect.DeepEqual(control,got)||(arm==2&&hits!=lane.wantLookup){t.Fatal(fmt.Errorf("plan or lookup count changed for %s budget %d got %d",lane.name,budget,hits))}
      t.Logf("MA2564 lane=%s budget=%d roots=%d rep=%d arm=%d ns=%d bytes=%d locs=%d packed=%d",lane.name,budget,len(lane.ms),rep,arm,elapsed.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,hits,packed)
     }
    }
   }
  }
 })
}
