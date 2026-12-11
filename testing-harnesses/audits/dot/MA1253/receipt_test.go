package main

import(
 "bytes"
 "encoding/json"
 "fmt"
 "maps"
 "os"
 "runtime"
 "sync/atomic"
 "testing"
)
var ma1239Mode atomic.Int64
func TestMA1253ManifestDensity(t *testing.T){
 g1CDCSpecific(t,"layout")
 df21Resident(t,128)
 dir:=t.TempDir()
 backend:=newDF22Remote(t)
 s,e:=openStoreWith(dir,true,true,true);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 release,e:=os.ReadFile("../../lr430/inputs/nginx-1.28.0.tar.gz");mustOK(t,e)
 _,e=s.PutObject("b","nginx",release,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
 for i:=range 9{
  d:=genRandomBytes(int64(125310+i),4<<20)
  _,e=s.PutObject("b",fmt.Sprintf("wide-%d",i),d,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
 }
 small:=0
 for _,want:=range []int{8,24,48,96,192,384}{
  for small<want{
   data:=genRandomBytes(int64(125350+small),(5+small%7)<<10)
   _,e=s.PutObject("b",fmt.Sprintf("short-%03d",small),data,"application/octet-stream",nil);mustOK(t,e);small++
  }
  s.sealSegments();s.locMergeWait();mustOK(t,s.Close());closeRemoteStore(dir)
  _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  if want==8{df22Init(t,dir,backend,"ma1253")}
  s=df21Open(t,dir);ls:=s.LocatorStats()
  if ls.Runs==0{t.Fatal("file-backed control absent",want)}
  rr,e:=s.reachabilityScan(false,nil);mustOK(t,e);if !rr.OK(){t.Fatal(rr.Issues)}
  lhs,rhs:=ma1239ManifestPacks(s,&rr,1),ma1239ManifestPacks(s,&rr,2)
  if len(lhs)==0||!maps.Equal(lhs,rhs){t.Fatal("manifest flag changed at density",want)}
  n,c:=rr.manTbl.len(),rr.tbl.len()
  guard:=n<=4096&&n<=c/16
  opt:=DefaultRemoteOffloadOptions();opt.Apply=false
  ma1239Mode.Store(1)
  original,e:=s.remoteOffload(opt);mustOK(t,e);ref,e:=json.Marshal(original);mustOK(t,e)
  if original.Packs<2||original.KeptMetadata==0{t.Fatal("cold or metadata control not exercised",original)}
  for pair:=range 5{for arm:=range 2{
   mode:=int64(1+(pair+arm)%2);ma1239Mode.Store(mode)
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=fb13CPU()
   var result RemoteOffloadReport
   for range 8{result,e=s.remoteOffload(opt);mustOK(t,e)}
   cpu:=fb13CPU()-start;runtime.ReadMemStats(&b)
   got,e:=json.Marshal(result);mustOK(t,e)
   if !bytes.Equal(ref,got){t.Fatal("complete plan differs",want,mode)}
   t.Logf("small=%d manifests=%d chunks=%d guard=%t runs=%d pair=%d mode=%d cpu=%d alloc=%d packs=%d kept=%d",
    want,n,c,guard,ls.Runs,pair,mode,cpu,b.TotalAlloc-a.TotalAlloc,result.Packs,result.KeptMetadata)
  }}
 }
 mustOK(t,s.Close());closeRemoteStore(dir)
}
