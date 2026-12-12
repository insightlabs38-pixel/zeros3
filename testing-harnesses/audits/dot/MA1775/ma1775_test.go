package main

import(
 "bytes"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1775CombinedStorageStatsPaths(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old,oldW,oldT:=smallObjectSegments,agWanted,agTargetBytes
 smallObjectSegments,agWanted,agTargetBytes=false,true,32<<10
 defer func(){smallObjectSegments,agWanted,agTargetBytes,ma1775Mode=old,oldW,oldT,0}()
 body,e:=os.ReadFile("../tmp/ssa.tar");mustOK(t,e)
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 s.writeBinaryManifests=true;s.writeCompactManifests=true
 mustOK(t,s.CreateBucket("wide"));mustOK(t,s.CreateBucket("pins"))
 tar:=bytes.Clone(body)
 for i:=range 16{
  off:=1024+i*6877;copy(tar[off:],fmt.Sprintf("snapshot region %03d",i))
  _,e:=s.PutObject("wide",fmt.Sprintf("rev-%04d.tar",i),tar,"application/x-tar",nil);mustOK(t,e)
 }
 s.writeBinaryManifests=false
 for i:=range 768{
  k:=fmt.Sprintf("pin-%04d",i)
  _,e:=s.PutObject("pins",k,b5Text(uint64(870000+i),10<<10+(i%11)*1024),"application/octet-stream",nil);mustOK(t,e)
  _,m,e:=s.HeadObject("pins",k);mustOK(t,e)
  d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
  mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"pins",key:k}))
 }
 origin,e:=s.computeStatsLayout(statsScope{},false);mustOK(t,e)
 if origin.Authority==nil||origin.Authority.LiveByForm["pin"]!=768{t.Fatal("native authority count incomplete")}
 modes:=[]int{0,1,2,4,7}
 for pair:=range 9{
  for step:=range len(modes) {
   arm:=modes[(pair+step)%len(modes)]
   ma1775Mode=arm
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);ts:=time.Now()
   got,e:=s.computeStatsLayout(statsScope{},arm&1!=0)
   elapsed:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
   mustOK(t,e)
   if !reflect.DeepEqual(origin,got){t.Fatal("exact whole native report differed")}
   t.Logf("MA1775 row pair=%d arm=%d ns=%d alloc=%d allocations=%d current=%d authority=%d",pair,arm,elapsed,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,got.CurrentObjectCount,got.Authority.LiveByForm["pin"])
  }
 }
}
