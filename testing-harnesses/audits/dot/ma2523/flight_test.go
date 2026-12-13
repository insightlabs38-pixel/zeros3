package main
import(
 "context"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "os"
 "slices"
 "sync"
 "testing"
 "time"
)

type ma2523Flight struct {done chan struct{};records []nativeStreamRecord}
func ma2523Await(f *nativeStreamFlights,ctx context.Context,sums [][32]byte,tiny bool) error {
 var snapshot [32]ma2523Flight // start() caps the set at 32; records are immutable
 f.mu.Lock()
 count:=0
 for done,records:=range f.active {
  snapshot[count]=ma2523Flight{done,records};count++
 }
 f.mu.Unlock()
 if count==0{return nil}
 var want map[[32]byte]bool
 if !tiny||len(sums)>4{
  want=make(map[[32]byte]bool,len(sums))
  for _,sum:=range sums{want[sum]=true}
 }
 var waits [32]chan struct{}
 n:=0
 for _,f:=range snapshot[:count] {
  if slices.ContainsFunc(f.records,func(r nativeStreamRecord)bool{
   if want==nil{return slices.Contains(sums,r.sum)}
   return want[r.sum]
  }){
   waits[n]=f.done;n++
  }
 }
 if n==0{return nil}
 ctx,cancel:=context.WithTimeout(ctx,2*time.Second);defer cancel()
 for _,done:=range waits[:n]{
  select{case <-done:case <-ctx.Done():return fmt.Errorf("an authenticated stream may still be publishing these records")}
 }
 return nil
}

func ma2523Digests(t *testing.T)[][32]byte{
 raw,e:=os.ReadFile(os.Getenv("MA2523_REFS"));if e!=nil||len(raw)%36!=0{t.Fatal(e)}
 out:=make([][32]byte,0,len(raw)/36)
 for i:=0;i<len(raw);i+=36{var sum [32]byte;copy(sum[:],raw[i:i+32]);out=append(out,sum)}
 if len(out)<640{t.Fatal(len(out))}
 return out
}
func ma2523Sums(refs [][32]byte,n int,other bool) [][32]byte{
 sums:=make([][32]byte,n)
 for i:=range sums{
  sums[i]=refs[i%len(refs)]
  if other{for j:=0;j<4;j++{sums[i][j]^=255};binary.LittleEndian.PutUint32(sums[i][28:],uint32(i))}
 }
 return sums
}
func ma2523Records(refs [][32]byte,m int)[]nativeStreamRecord{
 r:=make([]nativeStreamRecord,m)
 for i:=range r{r[i]=nativeStreamRecord{sum:refs[i%len(refs)],logical:512,wire:512}}
 return r
}
func invoke2523(f *nativeStreamFlights,ctx context.Context,s [][32]byte,arm int)error{
 if arm<2{return f.await(ctx,s)}
 return ma2523Await(f,ctx,s,arm==3)
}
func TestMA2523FlightExact(t *testing.T){
 refs:=ma2523Digests(t)
 for arm:=range 4{
  f:=&nativeStreamFlights{}
  stop,ok:=f.start(ma2523Records(refs[5:],16));if !ok{t.Fatal("could not start")}
  ctx,cancel:=context.WithCancel(context.Background());cancel()
  if e:=invoke2523(f,ctx,refs[5:7],arm);e==nil{t.Fatal("active overlap not observed",arm,hex.EncodeToString(refs[5][:]))}
  if e:=invoke2523(f,ctx,ma2523Sums(refs,16,true),arm);e!=nil{t.Fatal(e)}
  stop()
  if e:=invoke2523(f,ctx,refs[5:7],arm);e!=nil{t.Fatal("retired flight still observed",arm)}
  var g sync.WaitGroup
  for range 3{
   g.Add(1)
   go func(){
    defer g.Done()
    s:=ma2523Sums(refs,16,true)
    for range 80 {
     done,ok:=f.start(ma2523Records(refs,16));if !ok{t.Error("small fixture overflow");return}
     if e:=invoke2523(f,ctx,s,arm);e!=nil{t.Error(e)}
     done()
    }
   }()
  }
  g.Wait()
 }
}
func TestMA2523FlightMethods(t *testing.T){
 refs:=ma2523Digests(t)
 for _,mode:=range []struct{name string;flights,rows,q int}{
  {"idle",0,0,32},{"few",1,16,1},{"overlap-pressure",4,128,256},{"deep",16,256,1024},
 }{
  t.Run(mode.name,func(t *testing.T){
   f:=&nativeStreamFlights{}
   for i:=range mode.flights{
    done,ok:=f.start(ma2523Records(refs[i:],mode.rows));if !ok{t.Fatal("unexpected capacity")};defer done()
   }
   queries:=ma2523Sums(refs,mode.q,true)
   c:=context.Background()
   for rep:=range 3{
    for j:=range 4{
     arm:=(rep+j)%4
     q:=testing.Benchmark(func(b *testing.B){
      b.SetParallelism(2)
      b.RunParallel(func(pb *testing.PB){for pb.Next(){
       if e:=invoke2523(f,c,queries,arm);e!=nil{b.Error(e);return}
      }})
     })
     t.Logf("MA2523 lane=%s rep=%d arm=%d ns=%d bytes=%d allocs=%d",mode.name,rep,arm,q.NsPerOp(),q.AllocedBytesPerOp(),q.AllocsPerOp())
    }
   }
  })
 }
}
