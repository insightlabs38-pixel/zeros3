//go:build linux

package main

import(
 "fmt"
 "compress/gzip"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2242BatchOffloadOwnerLookup(t *testing.T) {
 g1CDCSpecific(t,"layout")
 defer ma2242Batch.Store(false)
 defer ma2220Lookup.Store(false)
 defer func(){ma2220Trace,ma2220Metadata=nil,nil}()
 for _,lane:=range []string{"nginx","zstd"} {
  t.Run(lane,func(t *testing.T){
   ma2220Lookup.Store(lane=="zstd")
   old:=smallObjectSegments
   smallObjectSegments=false
   defer func(){smallObjectSegments=old}()
   if lane=="nginx"{df21Resident(t,0)}else{df21Resident(t,16)}
   r:=newDF22Remote(t)
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   globs,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
   slices.Sort(globs)
   if len(globs)<4{t.Fatal("missing pinned release inputs",lane)}
   for i,p:=range globs{
    f,e:=os.Open(p);mustOK(t,e)
    zr,e:=gzip.NewReader(f);mustOK(t,e)
    buf,e:=io.ReadAll(zr);mustOK(t,e)
    mustOK(t,zr.Close());mustOK(t,f.Close())
    for j:=range 3{
     off:=4096*j+113*i
     _,e=s.PutObject("b",fmt.Sprintf("tree/%d",j),buf[off:len(buf)-off],"application/x-tar",nil);mustOK(t,e)
    }
   }
   mustOK(t,s.Close())
   _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
   s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   s.locMergeWait()
   stats:=s.LocatorStats()
   if lane=="zstd"&&stats.Runs==0{t.Fatal("expected actual persisted locator levels",stats)}
   t.Logf("MA2242 locator lane=%s runs=%d resident=%d rows=%d",lane,stats.Runs,stats.ResidentRecords,stats.RunRows)
   opt:=DefaultRemoteOffloadOptions()
   var base RemoteOffloadReport
   var packs,meta []string
   for rep:=range 9 {
    for i:=range 2{
     mode:=(i+rep)%2
     ma2242Batch.Store(mode!=0);ma2242Scalar.Store(0);ma2242Vector.Store(0)
     ma2220Trace,ma2220Metadata=[]string{},[]string{}
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     diskBefore:=s.LocatorStats()
     now:=time.Now()
     got,e:=s.remoteOffload(opt);mustOK(t,e)
     wall:=time.Since(now)
     diskAfter:=s.LocatorStats()
     runtime.ReadMemStats(&b)
     if rep==0&&i==0{base,packs,meta=got,slices.Clone(ma2220Trace),slices.Clone(ma2220Metadata)}
     if got!=base||!slices.Equal(packs,ma2220Trace)||!slices.Equal(meta,ma2220Metadata){t.Fatal("metadata exclusion or exact dry plan changed",lane,mode)}
     if got.Packs<1||got.KeptMetadata!=0{t.Fatal("missing real offload or inline exclusion",lane,got)}
     if mode==1&&ma2242Vector.Load()==0{t.Fatal("no actual binary owner batch",lane)}
     t.Logf("MA2242 row lane=%s rep=%d mode=%d packs=%d kept=%d alloc=%d wall=%d rows_read=%d batches=%d scalar=%d vector=%d",lane,rep,mode,got.Packs,got.KeptMetadata,b.TotalAlloc-a.TotalAlloc,wall.Nanoseconds(),diskAfter.RowsRead-diskBefore.RowsRead,diskAfter.RowBatches-diskBefore.RowBatches,ma2242Scalar.Load(),ma2242Vector.Load())
    }
   }
  })
 }
}
