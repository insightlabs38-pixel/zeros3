//go:build linux
package main

import (
 "crypto/sha256"
 "encoding/binary"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma2111CPU(t *testing.T)int64{
 var s syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&s);e!=nil {t.Fatal(e)}
 return s.Utime.Nano()+s.Stime.Nano()
}
func TestMA2111HistoryCpuControls(t *testing.T){
 defer ma2102Mode.Store(0)
 n:=32<<10
 sums:=make([][32]byte,n)
 for i:=range sums {sums[i]=sha256.Sum256(binary.AppendUvarint(nil,uint64(i)))}
 compile:=func()(*xdProg,error){return &xdProg{rel:[]uint32{1}},nil}
 type shape struct {name string; width, iters, purge int}
 for _,c:=range []shape{
   {"mostly-hit",96,1<<18,0},
   {"saturated-loop",n,1<<18,0},
   {"short-lived",64,1<<17,1031},
   {"saturated-purge",n,1<<18,4099},
 } {
  t.Run(c.name,func(t *testing.T){
   var ref [9]xdProgCacheStats
   for pair:=range 9{
    for arm:=range 2 {
     mode:=[]int32{0,3}[(pair+arm)%2]
     ma2102Mode.Store(mode)
     runtime.GC()
     last:=uint64(0)
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     start,cpu0:=time.Now(),ma2111CPU(t)
     d:=newXDProgCache(16<<20)
     for i:=0;i<c.iters;i++ {
       idx:=(i*191)%c.width
       if c.width<=96 {idx=(i/2*191)%c.width}
       sha:=sums[idx]
       if i>0 && c.purge>0 && i%c.purge==0{d.purge()}
       if d.continues(sha,int64(i),int64(i+1)){last++}
       if _,e:=d.load(xdProgKey{prog:sha,frame:int32(idx)},false,compile);e!=nil {t.Fatal(e)}
     }
     cpu,wall:=ma2111CPU(t)-cpu0,time.Since(start).Nanoseconds()
     runtime.ReadMemStats(&b)
     st:=d.stats()
     if arm==0{ref[pair]=st}else if ref[pair]!=st{t.Fatal("native accounting changed",ref[pair],st)}
     t.Logf("MA2111 row case=%s pair=%d mode=%d requests=%d continued=%d hits=%d first=%d cpu=%d wall=%d alloc=%d",c.name,pair,mode,c.iters,last,st.Hits,st.First,cpu,wall,b.TotalAlloc-a.TotalAlloc)
    }
   }
  })
 }
}
