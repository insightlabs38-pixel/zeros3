//go:build linux

package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2277CPU() int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2277ReadOnlyNativeGCEnumeration(t *testing.T){
 g1CDCSpecific(t,"layout")
 useLooseLayout(t,"exercise live and expired files in the loose trees")
 root:=os.Getenv("MA2277_FSROOT")
 if root==""{t.Fatal("missing ext4 test root")}
 var fs syscall.Statfs_t
 mustOK(t,syscall.Statfs(root,&fs))
 if uint64(fs.Type)!=0xef53{t.Fatal("test root is not ext filesystem",fs.Type)}
 dir,e:=os.MkdirTemp(root,"z-");mustOK(t,e)
 t.Cleanup(func(){_ = os.RemoveAll(dir)})
 s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 put:=func(i,gen int){
  d:=b4Body(2277000+gen*8192+i,2048+i%1024)
  _,e:=s.PutObject("b",fmt.Sprintf("key/%04d",i),d,"application/octet-stream",nil);mustOK(t,e)
 }
 for i:=range 6144{put(i,0)}
 mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 for _,lane:=range []string{"quiet","expired-all","expired-budget"} {
  t.Run(lane,func(t *testing.T){
   if lane=="expired-all"{
    for i:=0;i<6144;i+=12{put(i,1)}
    keep:=0
    pp,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&pp))
   }
   df49Mark(t,s,true)
   rr,repGraph:=df49Mark(t,s,true)
   if !rr.OK(){t.Fatal("native live set incomplete")}
   live:=rr.liveSet()
   if live.g==nil||repGraph.GraphMark!="delta"{t.Fatal("graph delta not actually active",repGraph.GraphMark)}
   t.Logf("MA2277 graph lane=%s mark=%s root_path_bytes=%d",lane,repGraph.GraphMark,len(dir))
   ep:=&maintEpoch{t0:time.Now().Add(time.Second)}
   budget:=1<<20
   if lane=="expired-budget"{budget=32}
   var base []doomedFile
   for rep:=range 9{
    for arm:=range 3{
     mode:=(rep+arm)%3
     runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
     now:=ma2277CPU()
     var files []doomedFile
     if mode!=1{files,e=s.maintDeadFiles(ep,&rr,live,budget)}else{files,e=s.ma2273CandidateDeadFiles(ep,&rr,live,budget)}
     mustOK(t,e);cpu:=ma2277CPU()-now;runtime.ReadMemStats(&after)
     if rep==0&&arm==0{base=slices.Clone(files)}
     if !slices.Equal(base,files){t.Fatal("read-only candidate set, ordering, or sizes changed",lane,rep,mode)}
     if lane=="expired-all"&&len(files)<64||lane=="expired-budget"&&len(files)!=32{t.Fatal("expected real expired candidates",lane,len(files))}
     h:=sha256.New()
     for _,f:=range files{h.Write(fmt.Append(nil,f))}
     t.Logf("MA2277 row lane=%s rep=%d mode=%d candidates=%d cpu=%d alloc=%d allocs=%d digest=%x",lane,rep,mode,len(files),cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,h.Sum(nil))
    }
   }
  })
 }
}
