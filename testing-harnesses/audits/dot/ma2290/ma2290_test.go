//go:build linux

package main

import (
 "crypto/sha256"
 "runtime"
 "syscall"
 "testing"
)

func ma2290CPU() int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2290ContextScratchLifecycle(t *testing.T) {
 g1CDCSpecific(t,"layout")
 defer ma2290Reuse.Store(false)
 type fixture struct {
  batch []compactCandidate
  data map[[32]byte][]byte
 }
 makeFixture:=func(family string, seed uint64) fixture {
  ops:=df83Workload(t,family,seed)
  f:=fixture{data:make(map[[32]byte][]byte)}
  for _,op:=range ops[:1024] {
   d:=sha256.Sum256(op.body)
   if _,ok:=f.data[d];ok{continue}
   f.data[d]=op.body
   f.batch=append(f.batch,compactCandidate{sum:d,size:int64(len(op.body))})
  }
  return f
 }
 fixtures:=[]fixture{makeFixture("json",2290),makeFixture("json",2291),makeFixture("json",2292)}
 for _,lane:=range []string{"cold","warm"}{
  t.Run(lane,func(t *testing.T){
   var exact [][32]byte
   for rep:=range 6{
    for arm:=range 3{
     mode:=(rep+arm)%3;ma2290Reuse.Store(mode==1)
     c:=newPackCompressor()
     runtime.GC()
     var before,after,live runtime.MemStats; runtime.ReadMemStats(&before)
     n:=1
     if lane=="warm"{n=12}
     out:=make([][32]byte,n)
     var contexts int
     start:=ma2290CPU()
     for i:=range n{
      f:=fixtures[i%len(fixtures)]
      data:=func(d [32]byte)([]byte,error){return f.data[d],nil}
      ctx:=chooseSmallRecordContext(f.batch,data,c)
      if ctx!=nil{out[i]=sha256.Sum256(ctx.data);contexts++}
     }
     cpu:=ma2290CPU()-start;runtime.ReadMemStats(&after)
     runtime.GC();runtime.ReadMemStats(&live)
     runtime.KeepAlive(c)
     if contexts==0{t.Fatal("no real context selected")}
     if rep==0&&arm==0{exact=out}
     for i:=range out{if out[i]!=exact[i]{t.Fatal("context changed across calls",lane,i)}}
     t.Logf("MA2290 row lane=%s rep=%d mode=%d contexts=%d alloc=%d cpu=%d retained=%d",lane,rep,mode,contexts,after.TotalAlloc-before.TotalAlloc,cpu,int64(live.HeapAlloc)-int64(before.HeapAlloc))
    }
   }
  })
 }
}
