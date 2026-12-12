//go:build linux

package main

import (
 "bytes"
 "context"
 "fmt"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma2280CPU() int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2280QuietMaintenanceAttribution(t *testing.T){
 g1CDCSpecific(t,"layout")
 useLooseLayout(t,"exercise real maintenance over quiet loose shards")
 defer ma2280Candidate.Store(false)
 root:=os.Getenv("MA2280_FSROOT")
 if root==""{t.Fatal("missing ext4 test root")}
 var fs syscall.Statfs_t
 mustOK(t,syscall.Statfs(root,&fs))
 if uint64(fs.Type)!=0xef53{t.Fatal("fixture needs ext filesystem",fs.Type)}
 dir,e:=os.MkdirTemp(root,"z-");mustOK(t,e)
 t.Cleanup(func(){_ = os.RemoveAll(dir)})
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 var first []byte
 for i:=range 6144{
  d:=b4Body(2280000+i,2048+i%1024)
  _,e:=s.PutObject("b",fmt.Sprintf("key/%04d",i),d,"application/octet-stream",nil);mustOK(t,e)
  if i==0{first=d}
 }
 mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 df49Mark(t,s,true)
 _,graph:=df49Mark(t,s,true)
 if graph.GraphMark!="delta"{t.Fatal("actual graph delta required",graph.GraphMark)}
 o:=defaultMaintOptions()
 o.reuse=true
 o.GC=true
 o.Repack=false
 o.RecompressRaw=false
 o.Placement=false
 for rep:=range 9{
  for arm:=range 3{
   mode:=(rep+arm)%3
   ma2280Candidate.Store(mode==1)
   ma2280EnumerationNS.Store(0);ma2280Enumerated.Store(0)
   runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before)
   start,wall:=ma2280CPU(),time.Now()
   s.maintMu.Lock()
   got,e:=s.maintainPass(context.Background(),o)
   s.maintMu.Unlock()
   mustOK(t,e)
   elapsed,cpu:=time.Since(wall),ma2280CPU()-start
   runtime.ReadMemStats(&after)
   if !got.LiveSetOK||got.GraphMark!="delta"||ma2280Enumerated.Load()!=0||got.NetBytesReclaimed!=0||ma2280EnumerationNS.Load()==0{
    t.Fatal("quiet graph pass exercised a different scope",got,ma2280Enumerated.Load(),ma2280EnumerationNS.Load())
   }
   t.Logf("MA2280 row rep=%d mode=%d cpu=%d wall=%d enum_nanos=%d alloc=%d allocs=%d",rep,mode,cpu,elapsed.Nanoseconds(),ma2280EnumerationNS.Load(),after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
  }
 }
 _,got,e:=s.GetObject("b","key/0000");mustOK(t,e)
 if !bytes.Equal(got,first){t.Fatal("quiet pass changed live data")}
}
