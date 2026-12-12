package main

import(
 "bytes"
 "fmt"
 "os"
 "net/http"
 "net/http/httptest"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func lr560CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
func TestLR560ShareMaintenanceEvidence(t *testing.T){
 old:=smallObjectSegments
 defer func(){smallObjectSegments=old}()
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 for _,packed:=range []bool{false,true}{
  t.Run(fmt.Sprint(packed),func(t *testing.T){
   smallObjectSegments=packed
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   const width=128<<10
   first,e:=os.ReadFile("../tmp/rev0.zip");mustOK(t,e)
   last,e:=os.ReadFile("../tmp/rev2.zip");mustOK(t,e)
   put:=func(release []byte){
    for i,start:=0,0;start<len(release);i,start=i+1,start+width{
     _,e:=s.PutObject("b",fmt.Sprintf("release/part-%03d",i),release[start:min(len(release),start+width)],"application/zip",nil);mustOK(t,e)
    }
   }
   put(first)
   entries,e:=s.captureSnapshotEntries("b","release");mustOK(t,e)
   if len(entries)!=(len(first)+width-1)/width{t.Fatalf("snapshot includes %d entries",len(entries))}
   mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}))
   put(last)
   for i:=range 192{
      off:=i*8191%(len(last)-16384)
      _,e=s.PutObject("b",fmt.Sprintf("slices/part-%03d",i),last[off:off+16384],"application/octet-stream",nil);mustOK(t,e)
   }
   up,e:=s.CreateMultipartUpload("b","incoming.zip","application/zip",nil);mustOK(t,e)
   ing,e:=s.ingestStream(bytes.NewReader(first[:512<<10]),true,ingestOptions{});mustOK(t,e)
   _,e=s.commitPart("b","incoming.zip",up,1,ing);mustOK(t,e)
   s.sealSegments();mustOK(t,s.nsConsolidate(true))
   type result struct{G GCResult; T TierStatusResult}
   plan:=func(mode int)(result,int,int,error){
    var r result
    scans,usages:=0,0
    scan:=func()(reachabilityResult,error){scans++;return s.reachabilityScan(false,nil)}
    rr,e:=scan()
    if e!=nil{return r,scans,usages,e}
    usage:=func(rr reachabilityResult)func()[]packUsage{return func()[]packUsage{usages++;return s.packUsagesLive(rr.liveSet())}}
    used:=usage(rr)
    var u []packUsage
    if mode==2{u=used();used=func()[]packUsage{return u}}
    var totals *fileScanTotals
    if mode==2{totals=&fileScanTotals{}}
    r.G,e=s.auditGCReport(false,rr,used,totals)
    if e!=nil{return r,scans,usages,e}
    if mode==0{rr,e=scan();if e!=nil{return r,scans,usages,e};used=usage(rr)}
    r.T,e=s.auditTierStatus(rr,used,totals)
    return r,scans,usages,e
   }
   want,_,_,e:=plan(0);mustOK(t,e)
   if !(want.G.LiveSetOK&&want.T.LiveSetOK&&want.G.HistoricalRootCount>0&&want.G.SnapshotRootCount>0&&want.G.MultipartRootCount>0){t.Fatalf("invalid inputs: gc=%v tier=%v history=%d snapshot=%d multipart=%d issues=%+v",want.G.LiveSetOK,want.T.LiveSetOK,want.G.HistoricalRootCount,want.G.SnapshotRootCount,want.G.MultipartRootCount,want.G.Issues)}
   h,signer:=newTestServerAndSignerFor(t,s)
   for pair:=range 7{
    for step:=range 3{
     arm:=(pair+step)%3
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);cpu,wall:=lr560CPU(t),time.Now()
     got,scans,usages,e:=plan(arm);ns,elapsed:=lr560CPU(t)-cpu,time.Since(wall).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e);if !reflect.DeepEqual(want,got){t.Fatal("exact tier report differs",arm)}
     uri:="/b/release/part-000"
     q:=httptest.NewRequest(http.MethodGet,uri,nil);signTestRequest(t,q,signer,uri,"",nil,time.Now(),nil)
     w:=httptest.NewRecorder();h.ServeHTTP(w,q)
     if w.Code!=200||!bytes.Equal(w.Body.Bytes(),last[:width]){t.Fatal("exact local read changed",w.Code)}
     if scans!=[3]int{2,1,1}[arm]||usages!=[3]int{2,2,1}[arm]{t.Fatalf("suppression of repeated stage not exercised: %d %d",scans,usages)}
     t.Logf("LR560 row packed=%v pair=%d arm=%d scans=%d usages=%d alloc=%d count=%d cpu_ns=%d wall_ns=%d",packed,pair,arm,scans,usages,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ns,elapsed)
    }
   }
   _,e=s.PutObject("b","fresh-mutation",[]byte("a new reachability root between audits"),"application/octet-stream",nil);mustOK(t,e)
   s.sealSegments()
   fresh,_,_,e:=plan(0);mustOK(t,e)
   shared,_,_,e:=plan(2);mustOK(t,e)
   if fresh.G.CurrentRootCount!=want.G.CurrentRootCount+1||!reflect.DeepEqual(fresh,shared){t.Fatal("fresh audit did not observe the changed namespace")}
  })
 }
}
