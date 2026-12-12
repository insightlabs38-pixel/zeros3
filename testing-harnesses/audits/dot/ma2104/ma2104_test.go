package main

import (
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "reflect"
 "runtime"
 "testing"
)

func ma2102Key(i int) [32]byte { return sha256.Sum256(binary.AppendUvarint(nil,uint64(i))) }

func TestMA2104SegmentedNativeHistories(t *testing.T) {
 defer ma2102Mode.Store(0)
 type result struct { seq []bool; stats xdProgCacheStats; retained int; generation uint64 }
 replay:=func(m int32) result {
   ma2102Mode.Store(m)
   c:=newXDProgCache(1<<20)
   var seq []bool
   for phase:=0;phase<3;phase++ {
    for i:=0;i<10000;i++ {
      n:=i
      if i%3==2 { n=(i*167)%(1+i) }
      sha:=ma2102Key(n)
      seq=append(seq,c.continues(sha,int64(i),int64(i+1)),c.continues(sha,int64(i+1),int64(i+2)))
      k:=xdProgKey{prog:sha,frame:int32(n)}
      got,e:=c.load(k,i%17==0,func()(*xdProg,error){return &xdProg{rel:[]uint32{3}},nil})
      if e!=nil || got!=nil && got.rel[0]!=3 { t.Fatal("cache result",e) }
      seq=append(seq,got!=nil)
    }
    if phase==0 {c.purge()}
    if phase==1 {c.dropTagged(nil,0)}
   }
   return result{seq,c.stats(),len(c.ghost)+len(c.next),c.generation()}
 }
 stock:=replay(0)
 for _,m:=range []int32{3} {
   if cand:=replay(m);!reflect.DeepEqual(stock,cand) { t.Fatal("history, exact outputs, or counters differed",m,stock.stats,cand.stats,stock.retained,cand.retained) }
 }
 for _,n:=range []int{0,1,16,64,512,1024,4096,8192} {
   for trial:=0;trial<5;trial++ {
    for arm:=0;arm<2;arm++ {
     m:=[]int32{0,3}[(arm+trial)%2]
     ma2102Mode.Store(m)
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     cs:=make([]*xdProgCache,64)
     for i:=range cs {cs[i]=newXDProgCache(16<<20)}
     for _,c:=range cs {
        for j:=0;j<n;j++ {
          k:=ma2102Key(j)
          c.continues(k,0,1)
          _,e:=c.load(xdProgKey{prog:k},false,func()(*xdProg,error){t.Fatal("unique inputs should not compile");return nil,nil})
          if e!=nil{t.Fatal(e)}
        }
     }
     runtime.GC()
     runtime.ReadMemStats(&b)
     runtime.KeepAlive(cs)
     t.Logf("MA2104 row distinct=%d trial=%d mode=%d per_store_heap=%d per_store_traffic=%d per_store_allocs=%d",n,trial,m,(int64(b.HeapAlloc)-int64(a.HeapAlloc))/64,(b.TotalAlloc-a.TotalAlloc)/64,(b.Mallocs-a.Mallocs)/64)
    }
   }
 }
 t.Log(fmt.Sprintf("exact decisions=%d",len(stock.seq)))
}
