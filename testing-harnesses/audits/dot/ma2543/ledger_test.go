package main
import(
 "fmt"
 "reflect"
 "slices"
 "sync"
 "testing"
)
type ma2543Issue struct { Kind, Subject, Detail string }
type ma2543Event struct { k int; issue ma2543Issue }
func ma2543Ledger(n int, metadata,hashed []ma2543Event,arm int)[]ma2543Issue{
 // The two stages are distinct. Events from each stage already preserve
 // per-root issue order and roots do not cross stages.
 var dense [][]ma2543Issue
 var once sync.Once
 var sparse []ma2543Event
 if arm<2{dense=make([][]ma2543Issue,n)}
 save:=func(e ma2543Event){
  if arm==3{sparse=append(sparse,e);return}
  if arm==2{once.Do(func(){dense=make([][]ma2543Issue,n)})}
  dense[e.k]=append(dense[e.k],e.issue)
 }
 for _,x:=range metadata{save(x)}
 for _,x:=range hashed{save(x)}
 var result []ma2543Issue
 if arm==3{
  slices.SortStableFunc(sparse,func(a,b ma2543Event)int{return a.k-b.k})
  for _,e:=range sparse{result=append(result,e.issue)}
 }else{
  for _,es:=range dense{for _,e:=range es{result=append(result,e)}}
 }
 return result
}
var ma2543Sink []ma2543Issue
func TestMA2543IssueLedger(t *testing.T){
 const roots=120000
 for _,lane:=range []struct{name string;count int}{
  {"clean",0},{"rare",3},{"sparse",480},{"dense",18000},
 }{
  t.Run(lane.name,func(t *testing.T){
   var meta,hash []ma2543Event
   for i:=range lane.count{
    k:=(i*49991)%roots
    evt:=ma2543Event{k,ma2543Issue{"corrupt",fmt.Sprint(k),"verification mismatch"}}
    if i%2==0{meta=append(meta,evt)}else{hash=append(hash,evt)}
   }
   before:=ma2543Ledger(roots,meta,hash,0)
   for arm:=1;arm<4;arm++{
    if !reflect.DeepEqual(before,ma2543Ledger(roots,meta,hash,arm)){t.Fatal("report order differs",arm)}
   }
   for rep:=range 3{
    for j:=range 4{
     arm:=(rep+j)%4
     b:=testing.Benchmark(func(b *testing.B){
      for b.Loop(){ma2543Sink=ma2543Ledger(roots,meta,hash,arm)}
     })
     t.Logf("MA2543 lane=%s roots=%d count=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",lane.name,roots,lane.count,rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
    }
   }
  })
 }
}
