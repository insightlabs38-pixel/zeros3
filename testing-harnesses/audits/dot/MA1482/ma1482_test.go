package main

import (
  "fmt"
  "runtime"
  "sync/atomic"
  "testing"
)

func BenchmarkMA1482CachedDictionary(b *testing.B){
 old:=runtime.GOMAXPROCS(0)
 defer runtime.GOMAXPROCS(old)
 for _,procs:=range []int{1,2,4}{
  runtime.GOMAXPROCS(procs)
  for _,width:=range []int{1,32,64}{
   for _,parallel:=range []int{1,4}{
    b.Run(fmt.Sprintf("p%d/s%d/w%d",procs,width,parallel),func(b *testing.B){
      st:=&packState{packs:make([]packInfo,width)}
      fn:=make([]packDictFunc,width)
      want:=make([][]byte,width)
      packDicts.Lock()
      clear(packDicts.m);packDicts.order=nil
      for i:=range fn{
        path:=fmt.Sprintf("ma1482-calibration/not-read-%03d",i)
        st.packs[i].path=path
        want[i]=[]byte{byte(i),byte(i^173)}
        k:=packDictKey{path,[32]byte{}}
        packDicts.m[k]=packDictValue{data:want[i]}
        packDicts.order=append(packDicts.order,k)
        fn[i]=st.dictFor(int32(i))
      }
      packDicts.Unlock()
      b.Cleanup(func(){
        packDicts.Lock();clear(packDicts.m);packDicts.order=nil;packDicts.Unlock()
      })
      for i,look:=range fn{
        d,e:=look([32]byte{});if e!=nil||len(d.data)!=2||d.data[1]!=want[i][1]{b.Fatal("warm dictionary lost")}
      }
      var n atomic.Uint64
      var bad atomic.Bool
      b.ReportAllocs()
      b.SetParallelism(parallel)
      b.ResetTimer()
      b.RunParallel(func(pb *testing.PB){
        i:=int(n.Add(1))%width
        for pb.Next(){
           d,e:=fn[i]([32]byte{});
           if e!=nil||len(d.data)!=2||&d.data[0]!=&want[i][0]{bad.Store(true)}
           i=(i+1)%width
        }
      })
      b.StopTimer()
      if bad.Load(){b.Fatal("dictionary returned wrong value")}
    })
   }
  }
 }
}
