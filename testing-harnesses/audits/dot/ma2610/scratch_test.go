package main
import(
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA2610ReuseDenseScratch(t *testing.T){
 for _,n:=range []int{1<<12,1<<20,1<<22}{
  tbl:=&digestTable{n:n}
  ms:=make([]wholeMember,2048)
  at:=make([]packLoc,len(ms))
  for i:=range ms{
   at[i]=packLoc{uint32(i%7),uint64(i/7)}
   for j:=range 4{ms[i].refs=append(ms[i].refs,uint32((i*177+j*413)%n))}
   if i&7!=3{ms[i].refs=append(ms[i].refs,uint32(i%128))}
  }
  want:=stockGroups(tbl,ms,at)
  for rep:=range 5{for k:=range 3{
   arm:=(rep+k)%3
   var a,b runtime.MemStats; runtime.GC(); runtime.ReadMemStats(&a);start:=time.Now()
   var got [][]int32
   var scratch []int32
   if arm<2{got=stockGroups(tbl,ms,at);scratch=wholeScratch(tbl)}else{scratch=wholeScratch(tbl);got=wholeGroupsInto(ms,at,scratch)}
   wall:=time.Since(start);runtime.ReadMemStats(&b)
   if !reflect.DeepEqual(got,want){t.Fatal("changed ordered groups")}
   for _,v:=range scratch{if v != -1{t.Fatal("stale owner position")}}
   t.Logf("MA2610 table=%d groups=%d rep=%d arm=%d ns=%d alloc=%d",n,len(got),rep,arm,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
  }}
 }
}
