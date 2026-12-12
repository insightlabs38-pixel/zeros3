//go:build linux

package main

import (
 "crypto/sha256"
 "fmt"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2274CPU() int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2274ReadOnlyNativeGCEnumeration(t *testing.T){
 g1CDCSpecific(t,"layout")
 useLooseLayout(t,"exercise live and expired files in the loose trees")
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 put:=func(i,gen int){
  d:=b4Body(2274000+gen*4096+i,4096+i%1024)
  _,e:=s.PutObject("b",fmt.Sprintf("key/%04d",i),d,"application/octet-stream",nil);mustOK(t,e)
 }
 for i:=range 2048{put(i,0)}
 mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 for _,lane:=range []string{"quiet","expired-all","expired-budget"} {
  t.Run(lane,func(t *testing.T){
   if lane=="expired-all"{
    for i:=0;i<2048;i+=8{put(i,1)}
    keep:=0
    pp,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&pp))
   }
   rr,e:=s.computeReachability(false);mustOK(t,e)
   if !rr.OK(){t.Fatal("native live set incomplete")}
   live:=rr.liveSet()
   ep:=&maintEpoch{t0:time.Now().Add(time.Second)}
   budget:=1<<20
   if lane=="expired-budget"{budget=32}
   var base []doomedFile
   for rep:=range 7{
    for arm:=range 2{
     mode:=(rep+arm)%2
     runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     now:=ma2274CPU()
     var files []doomedFile
     if mode==0{files,e=s.maintDeadFiles(ep,&rr,live,budget)}else{files,e=s.ma2274CandidateDeadFiles(ep,&rr,live,budget)}
     mustOK(t,e);cpu:=ma2274CPU()-now;runtime.ReadMemStats(&after)
     if rep==0&&arm==0{base=slices.Clone(files)}
     if !slices.Equal(base,files){t.Fatal("read-only candidate set, ordering, or sizes changed",lane,rep,mode)}
     if lane=="expired-all"&&len(files)<64||lane=="expired-budget"&&len(files)!=32{t.Fatal("expected real expired candidates",lane,len(files))}
     h:=sha256.New()
     for _,f:=range files{h.Write(fmt.Append(nil,f))}
     t.Logf("MA2274 row lane=%s rep=%d mode=%d candidates=%d cpu=%d alloc=%d allocs=%d digest=%x",lane,rep,mode,len(files),cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,h.Sum(nil))
    }
   }
  })
 }
}
