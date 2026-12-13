package main
import(
 "crypto/sha256"
 "encoding/binary"
 "hash"
 "slices"
 "testing"
)
type ma2558Step struct{ j int; done bool }
var ma2558Digest [32]byte
func ma2558HashStates(states []hash.Hash, results [][32]byte, order []ma2558Step, pool bool){
 var local hash.Hash
 var buf [256]byte
 var sum [32]byte // common per-worker scratch in both arms
 for i,x:=range order{
  h:=states[x.j]
  if h==nil{
   if pool&&local!=nil{h,local=local,nil;h.Reset()}else{h=sha256.New()}
   states[x.j]=h
  }
  binary.LittleEndian.PutUint64(buf[:],uint64(i))
  h.Write(buf[:])
  if x.done{
   results[x.j]=[32]byte(h.Sum(sum[:0]))
   states[x.j]=nil
   if pool&&local==nil{local=h}
  }
 }
}
func TestMA2558PerWorkerHashReuse(t *testing.T){
 const n=8192
 for _,width:=range []int{1,4,32,n}{
  var events []ma2558Step
  for j:=0;j<n;j+=width{
   for i:=j;i<j+width;i++{events=append(events,ma2558Step{i,false})}
   for i:=j;i<j+width;i++{events=append(events,ma2558Step{i,true})}
  }
  states:=make([]hash.Hash,n)
  original,candidate:=make([][32]byte,n),make([][32]byte,n)
  ma2558HashStates(states,original,events,false)
  ma2558HashStates(states,candidate,events,true)
  if !slices.Equal(original,candidate){t.Fatal("hash changed",width)}
  for rep:=range 3{
   for j:=range 3{
    arm:=(rep+j)%3
    b:=testing.Benchmark(func(b *testing.B){for b.Loop(){ma2558HashStates(states,candidate,events,arm==2);ma2558Digest=candidate[n-1]}})
    t.Logf("MA2558 width=%d roots=%d rep=%d arm=%d ns=%d bytes=%d allocs=%d",width,n,rep,arm,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }
  }
 }
}
