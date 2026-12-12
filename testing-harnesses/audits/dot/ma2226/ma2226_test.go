//go:build linux

package main

import(
 "fmt"
 "runtime"
 "encoding/binary"
 "math/rand/v2"
 "slices"
 "testing"
 "time"
)

func TestMA2226PersistedLocatorUniqueControl(t *testing.T){
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 g1CDCSpecific(t,"layout")
 defer ma2221Entries.Store(0)
 defer func(){ma2220Trace=nil}()
 for _,lane:=range []string{"shared","unique"} {
  t.Run(lane,func(t *testing.T){
   r:=newDF22Remote(t)
   df21Resident(t,16)
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   rng:=rand.New(rand.NewPCG(81,2219))
   const roots=128
   bases:=make([][]byte,8)
   for i:=range bases{
    buf:=make([]byte,384<<10)
    for j:=range buf{buf[j]=byte(rng.Uint32())}
    bases[i]=buf
   }
   generations:=3
   if lane=="unique"{generations=1}
   for generation:=range generations{
    for n:=range roots{
     part:=n%len(bases)
     if lane=="shared"{part=0}
     buf:=append([]byte(nil),bases[part]...)
     if lane=="unique"{for k:=range buf{buf[k]=byte(rng.Uint32())}}
     if lane=="shared"&&generation!=0 {
      for off:=len(buf)-3219;off<len(buf);off+=8{
       if off+8<=len(buf){binary.LittleEndian.PutUint64(buf[off:off+8],uint64(n)<<32|uint64(generation)<<24|uint64(off))}
      }
     }
     key:=fmt.Sprintf("tree/%04d",n)
     _,e=s.PutObject("b",key,buf,"application/octet-stream",nil);mustOK(t,e)
    }
    if generation==1 {
     entries,e:=s.captureSnapshotEntries("b","tree/");mustOK(t,e)
     desc:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",SourcePrefix:"tree/",Entries:entries}
     mustOK(t,s.publishSnapshot(desc))
    }
   }
   mustOK(t,s.Close())
   _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   b5Repack(t,dir,repackOptions{Tier:"cold",TargetBytes:2<<20})
   mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
   s,e=OpenStore(dir);mustOK(t,e)
   defer s.Close()
   s.locMergeWait()
   runs:=s.LocatorStats().Runs
   if runs<1 {t.Fatal("expected real persisted locator runs")}
   opt:=DefaultRemoteOffloadOptions();opt.BundleBelow=8<<20;opt.BundleTarget=20<<20
   ma2220Trace=make([]string,0)
   stock,e:=s.remoteOffload(opt);mustOK(t,e)
   reference:=slices.Clone(ma2220Trace)
   if stock.Packs<1||len(reference)<1{t.Fatal("nontrivial dry offload",stock)}
   for rep:=range 7 {
    for arm:=range 2 {
     mode:=(rep+arm)%2
     ma2221Entries.Store([]int32{0,512}[mode]);ma2221Hits.Store(0);ma2221Probes.Store(0)
     runtime.GC()
     ma2220Trace=make([]string,0)
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     now:=time.Now()
     got,e:=s.remoteOffload(opt);mustOK(t,e)
     wall:=time.Since(now)
     runtime.ReadMemStats(&after)
     if got!=stock||!slices.Equal(ma2220Trace,reference){t.Fatal("dry plan changed exact cohort membership or order",got,stock)}
     t.Logf("MA2226 row lane=%s rep=%d mode=%d packs=%d groups=%d alloc=%d wall=%d runs=%d probes=%d hits=%d",lane,rep,mode,got.Packs,len(ma2220Trace),after.TotalAlloc-before.TotalAlloc,wall.Nanoseconds(),runs,ma2221Probes.Load(),ma2221Hits.Load())
    }
   }
  })
 }
}
