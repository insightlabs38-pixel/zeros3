//go:build linux

package main

import (
 "fmt"
 "math/rand/v2"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2189CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2189RemoteIndexExactLRUHits(t *testing.T) {
 defer ma2189Mode.Store(0)
 c:=&remoteReadIndexes
 c.Lock()
 oldMap,oldOrder,oldUsed:=c.m,c.order,c.used
 c.Unlock()
 defer func(){c.Lock();c.m,c.order,c.used=oldMap,oldOrder,oldUsed;c.Unlock()}()
 for _,n:=range []int{1,16,128,1024}{
  for _,shape:=range []string{"mru","alternating","uniform"}{
   t.Run(fmt.Sprintf("%d-%s",n,shape),func(t *testing.T){
    b:=&remoteBody{side:remoteSidecar{ReadIndexBytes:1,ReadIndexSHA256:"test-owned-cache-key"}}
    m:=make(map[remoteReadIndexKey]*remoteReadIndex,n)
    order:=make([]remoteReadIndexKey,n)
    expected:=make([]*remoteReadIndex,n)
    for i:=range n{
     order[i]=remoteReadIndexKey{path:fmt.Sprintf("observed-metadata/%d",i),sha:b.side.ReadIndexSHA256}
     expected[i]=&remoteReadIndex{bytes:int64(i+1)}
     m[order[i]]=expected[i]
    }
    keys:=make([]int,16000)
    rng:=rand.New(rand.NewPCG(8891,uint64(n)))
    for i:=range keys{
      switch shape{
      case "mru": keys[i]=n-1
      case "alternating":keys[i]=max(0,n-1-i%2)
      default:keys[i]=rng.IntN(n)
      }
    }
    var want []remoteReadIndexKey
    for rep:=range 7{
     for arm:=range 3{
      mode:=(rep+arm)%3
      ma2189Mode.Store(int32(mode))
      c.Lock();c.m,c.order,c.used=m,slices.Clone(order),int64(n);c.Unlock()
      runtime.GC()
      var a,bm runtime.MemStats
      runtime.ReadMemStats(&a)
      ts,c0:=time.Now(),ma2189CPU(t)
      for _,i:=range keys {
        if got:=b.readIndex(order[i].path);got!=expected[i] {t.Fatal("same cached object",i,mode)}
      }
      wall,cpu:=time.Since(ts).Nanoseconds(),ma2189CPU(t)-c0
      runtime.ReadMemStats(&bm)
      c.Lock()
      if rep==0&&mode==0{want=slices.Clone(c.order)}
      eq:=c.used==int64(n)&&slices.Equal(c.order,want)
      c.Unlock()
      if !eq {t.Fatal("exact terminal LRU order",mode)}
      t.Logf("MA2189 row n=%d shape=%s rep=%d mode=%d hits=%d alloc=%d cpu=%d wall=%d",n,shape,rep,mode,len(keys),bm.TotalAlloc-a.TotalAlloc,cpu,wall)
     }
    }
   })
  }
 }
}
