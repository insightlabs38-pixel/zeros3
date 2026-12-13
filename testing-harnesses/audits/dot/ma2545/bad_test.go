package main
import(
 "slices"
 "sort"
 "testing"
)
var ma2545Hits int
func ma2545Membership(n int, invalid, requested []int,arm int)int{
 var flags []bool
 var bits []uint64
 var sorted []int
 switch arm{
 case 0,1:flags=make([]bool,n)
 case 2:if len(invalid)>0{flags=make([]bool,n)}
 case 3:if len(invalid)>0{bits=make([]uint64,(n-1)/64+1)}
 case 4:sorted=slices.Clone(invalid);slices.Sort(sorted)
 }
 for _,id:=range invalid{
  if flags!=nil{flags[id]=true}
  if bits!=nil{bits[id>>6]|=1<<uint(id&63)}
 }
 var count int
 for _,id:=range requested{
  switch arm{
  case 0,1:if flags[id]{count++}
  case 2:if flags!=nil&&flags[id]{count++}
  case 3:if bits!=nil&&bits[id>>6]&(1<<uint(id&63))!=0{count++}
  case 4:
   if len(sorted)>0{p:=sort.SearchInts(sorted,id);if p<len(sorted)&&sorted[p]==id{count++}}
  }
 }
 return count
}
func TestMA2545InvalidMembership(t *testing.T){
 const n=1<<20
 const q=1<<17
 requested:=make([]int,q)
 for i:=range requested{requested[i]=(i*156091)&(n-1)}
 for _,caseData:=range []struct{name string;size int}{{"clean",0},{"rare",3},{"sparse",500},{"dense",32768}}{
  var invalid []int
  for i:=range caseData.size{invalid=append(invalid,(i*57419)&(n-1))}
  want:=ma2545Membership(n,invalid,requested,0)
  for arm:=1;arm<5;arm++{if got:=ma2545Membership(n,invalid,requested,arm);got!=want{t.Fatal(caseData.name,arm,want,got)}}
  for rep:=range 3{
   for j:=range 5{
    arm:=(rep+j)%5
    b:=testing.Benchmark(func(b *testing.B){for b.Loop(){ma2545Hits=ma2545Membership(n,invalid,requested,arm)}})
    t.Logf("MA2545 lane=%s invalid=%d hits=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",caseData.name,len(invalid),want,rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }
  }
 }
}
