package main
import("fmt";"math/rand/v2";"runtime";"sync/atomic";"testing";"time")
var ma1160Mode atomic.Int32

func TestMA1160LegacyJSONGuard(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_COMPACT","off")
 defer ma1160Mode.Store(0)
 for _,n:=range []int{600,1800}{
 for _,long:=range []bool{false,true}{
  t.Run(fmt.Sprintf("%d/%v",n,long),func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   var keys []string
   for i:=0;i<40;i++{
    k:=fmt.Sprintf("dir-%04d/k-%02d",i%3,i)
    if long{k+=fmt.Sprintf("/%0180d",i)}
    keys=append(keys,k)
   }
   rng:=rand.New(rand.NewPCG(69,4))
   types:=[]string{"text/plain","application/json",""}
   for i:=0;i<n;i++{
    k:=keys[rng.IntN(len(keys))]
    if rng.IntN(5)==0 {_=s.DeleteObject("b",k);continue}
    _,e:=s.PutObject("b",k,[]byte(fmt.Sprint("v",i)),types[i%3],nil)
    mustOK(t,e)
   }
   s.mu.Lock();want:=df69Dump(t,s,keys);s.mu.Unlock()
   mustOK(t,s.Close())
   for round,order:=range [4][4]int32{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2}}{
    for _,candidate:=range order{
     ma1160Mode.Store(candidate)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     start:=time.Now()
     s,e:=openStore(dir,false,false)
     dt:=time.Since(start)
     mustOK(t,e)
     runtime.ReadMemStats(&b)
     s.mu.Lock();got:=df69Dump(t,s,keys);s.mu.Unlock()
     mustOK(t,s.Close())
     if got!=want{t.Fatal("namespace or history replay differs",candidate)}
     t.Logf("records_setup=%d long=%v round=%d variant=%d elapsed=%d alloc=%d malloc=%d",n,long,round,candidate,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
  })
 }
 }
}
