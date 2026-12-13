package main
import(
 "context"
 "encoding/binary"
 "sync"
 "testing"
)

func ma2525Vals(n int,tag byte)[][32]byte{
 rows:=make([][32]byte,n)
 for i:=range rows{rows[i][0]=tag;binary.LittleEndian.PutUint64(rows[i][24:],uint64(i))}
 return rows
}
func ma2525List(ids [][32]byte)[]nativeStreamRecord{
 out:=make([]nativeStreamRecord,len(ids))
 for i,d:=range ids{out[i]=nativeStreamRecord{sum:d,logical:8192,wire:8192}}
 return out
}
func ma2525Run(arm int,f *nativeStreamFlights,ctx context.Context,q [][32]byte)error{
 if arm<2{return ma2525Stock(f,ctx,q)}
 return f.await(ctx,q)
}
func TestMA2525ExactRegistry(t *testing.T){
 for arm:=range 3{
  f:=&nativeStreamFlights{}
  contextOrDone,cancel:=context.WithCancel(context.Background());cancel()
  ids:=ma2525Vals(8,8); other:=ma2525Vals(8,7)
  d,ok:=f.start(ma2525List(ids));if !ok{t.Fatal("slot not opened")}
  side,ok:=f.start(ma2525List(other));if !ok{t.Fatal("slot not opened")}
  if e:=ma2525Run(arm,f,contextOrDone,ids[:1]);e==nil{t.Fatal("forgot active identity")}
  d()
  if e:=ma2525Run(arm,f,contextOrDone,ids[:1]);e!=nil{t.Fatalf("waited on unrelated stream: %v",e)}
  side()
  if e:=ma2525Run(arm,f,contextOrDone,other);e!=nil{t.Fatal(e)}
  var g sync.WaitGroup
  for range 4{
   g.Add(1);go func(){defer g.Done();for range 60{
    closeFlight,ok:=f.start(ma2525List(ids));if !ok{t.Error("unexpected capacity");return}
    if e:=ma2525Run(arm,f,contextOrDone,other);e!=nil{t.Error(e)}
    closeFlight()
   }}()
  }
  g.Wait()
 }
}
func TestMA2525IdleAndPressure(t *testing.T){
 for _,lane:=range []struct{name string;flights,n,query int}{
  {"idle",0,0,32},{"few",1,16,1},{"wide",6,128,256},
 }{
  t.Run(lane.name,func(t *testing.T){
   f:=&nativeStreamFlights{}
   for i:=range lane.flights{closeFlight,ok:=f.start(ma2525List(ma2525Vals(lane.n,byte(i))));if !ok{t.Fatal("unexpected capacity")};defer closeFlight()}
   ctx:=context.Background();q:=ma2525Vals(lane.query,255)
   for rep:=range 3{
    for j:=range 3{
     arm:=(j+rep)%3
     timing:=testing.Benchmark(func(b *testing.B){
      b.SetParallelism(2)
      b.RunParallel(func(pb *testing.PB){for pb.Next(){if e:=ma2525Run(arm,f,ctx,q);e!=nil{b.Error(e);return}}})
     })
     t.Logf("MA2525 lane=%s rep=%d arm=%d ns=%d allocs=%d bytes=%d",lane.name,rep,arm,timing.NsPerOp(),timing.AllocsPerOp(),timing.AllocedBytesPerOp())
    }
   }
  })
 }
}
