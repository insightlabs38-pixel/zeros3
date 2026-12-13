package main
import(
 "os"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)
func TestLR760CompetingScans(t *testing.T) {
 paths:=[]string{os.Getenv("LR760_BIG"),os.Getenv("LR760_SMALL")}
 run:=func(path string,arm int)([]rescanned758,error){
  f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
  if arm<2{return stock758(f)}
  if arm==2{return pipeline759(f,2*cdcMaxChunkSize,2)}
  return pipeline759(f,2*cdcMaxChunkSize,3)
 }
 want:=make([][]rescanned758,len(paths))
 for i,p:=range paths{var e error;want[i],e=run(p,0);if e!=nil{t.Fatal(e)}}
 for _,width:=range []int{1,2,4}{
  for rep:=range 5{for k:=range 4{
   arm:=(rep+k)%4
   got:=make([][]rescanned758,width)
   es:=make([]error,width); elapsed:=make([]int64,width)
   runtime.GC()
   var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu:=cpu758();start:=time.Now()
   var wg sync.WaitGroup
   for i:=range width{
    wg.Go(func(){t0:=time.Now();got[i],es[i]=run(paths[i%len(paths)],arm);elapsed[i]=time.Since(t0).Nanoseconds()})
   }
   wg.Wait()
   wall:=time.Since(start).Nanoseconds();cpu=cpu758()-cpu;runtime.ReadMemStats(&b)
   for i,d:=range got{if es[i]!=nil||!slices.Equal(d,want[i%len(paths)]){t.Fatal("changed competing scan",es[i],i,width,arm)}}
   t.Logf("LR760 procs=%d width=%d rep=%d arm=%d wall_ns=%d cpu_ns=%d alloc=%d request_ns=%v",runtime.GOMAXPROCS(0),width,rep,arm,wall,cpu,b.TotalAlloc-a.TotalAlloc,elapsed)
  }}
 }
}
