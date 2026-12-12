//go:build linux

package main

import(
 "crypto/sha256"
 "maps"
 "io"
 "slices"
 "os"
 "os/exec"
 "runtime"
 "path/filepath"
 "testing"
 "time"
)

func TestMA2247WiderSingletonReleaseProofs(t *testing.T) {
 g1CDCSpecific(t,"layout")
 defer ma2237Mode.Store(0)
 defer func(){testHook=nil;ma2244Retain=nil}()
 defer ma2237RetentionLimit.Store(0)
 for _,lane:=range []string{"zstd","curl"}{
  t.Run(lane,func(t *testing.T){
   dir:=t.TempDir()
   seed,e:=OpenStore(dir);mustOK(t,e)
   mustOK(t,seed.CreateBucket("b"))
   sources,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
   slices.Sort(sources)
   if len(sources)<4{t.Fatal("missing pinned release archives",lane)}
   pinned:=map[[32]byte]int{}
   var latest []byte
   for _,p:=range sources{
    input,e:=os.ReadFile(p);mustOK(t,e)
    _,e=seed.PutObject("b","release",input,"application/gzip",nil);mustOK(t,e)
    pinned[sha256.Sum256(input)]++
    latest=input
   }
   mustOK(t,seed.Close())
   _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   bodies:=map[string][]byte{"release":latest}
   pinned[sha256.Sum256(latest)]--
   var image map[string][32]byte
   var report RemoteOffloadReport
   r:=ma2247StartOrigin(t)
   reps:=3
   for rep:=range reps{
    for arm:=range 3{
     mode:=[]int{2,3,5}[(rep+arm)%3]
     ma2237Mode.Store(int32(mode));ma2237Buffered.Store(0);ma2237PreparedPeak.Store(0);ma2237Dropped.Store(0)
     ma2237RetentionLimit.Store(0)
     for i:=range ma2231Bytes{ma2231Bytes[i].Store(0);ma2231Reads[i].Store(0)}
     dst:=filepath.Join(t.TempDir(),"clone")
     if out,e:=exec.Command("cp","-a",dir,dst).CombinedOutput();e!=nil{t.Fatalf("clone: %v %s",e,out)}
     _=os.Remove(filepath.Join(dst,"LOCK"))
     mustOK(t,RemoteInit(dst,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
     s,e:=OpenStore(dst);mustOK(t,e)
     o:=DefaultRemoteOffloadOptions();o.Apply=true
     o.BundleBelow,o.BundleTarget=3<<20,4<<20
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     now:=time.Now()
     var uploaded,afterVerify int64
     var uploads,verifies int
     testHook=func(point string){
      if point!=hookRemoteAfterUpload&&point!=hookRemoteVerified{return}
      runtime.GC()
      var h runtime.MemStats
      runtime.ReadMemStats(&h)
      live:=int64(h.HeapAlloc)-int64(before.HeapAlloc)
      if point==hookRemoteAfterUpload{if uploads==0||live>uploaded{uploaded=live};uploads++}else{if verifies==0||live>afterVerify{afterVerify=live};verifies++}
     }
     got,e:=s.remoteOffload(o)
     testHook=nil
     mustOK(t,e)
     if uploads!=got.Objects||verifies!=got.Objects{t.Fatal("missing per-object GC checkpoints",uploads,verifies,got.Objects)}
     wall:=time.Since(now)
     runtime.GC()
     runtime.ReadMemStats(&after)
     if got.Packs==0||got.VerifyBytes!=got.ObjectBytes{t.Fatal("expected verified original and real control geometry",got)}
     out:=map[string][32]byte{}
     for _,p:=range s.packSnap().packs{
      if b:=remoteBodyAt(p.path);b!=nil{
       for _,name:=range []string{p.path,remoteSidecarPath(p.path)}{
        data,e:=os.ReadFile(name);mustOK(t,e);out[filepath.Base(name)]=sha256.Sum256(data)
       }
      }
     }
     if rep==0&&arm==0{image,report=out,got}
     if !maps.Equal(image,out)||report.Packs!=got.Packs||report.Objects!=got.Objects||report.VerifyBytes!=got.VerifyBytes{t.Fatal("exact verified publication changed",lane,mode)}
     n:=ma2237Buffered.Load()
     if lane=="zstd" && mode==3 && n==0{t.Fatal("wider singleton guard did not exercise a pinned archive")}
     var readBytes,calls int64
     for i:=range ma2231Bytes {readBytes+=ma2231Bytes[i].Load();calls+=ma2231Reads[i].Load()}
     mustOK(t,s.Close())
     s,e=OpenStore(dst);mustOK(t,e)
     df22ReadAll(t,s,bodies)
     expected:=maps.Clone(pinned)
     vs,_,e:=s.ListVersions("b","release");mustOK(t,e)
     for _,v:=range vs{
      sm,e:=s.servedManifest(v.manifestUUID,v.manifestSHA256);mustOK(t,e)
      rd:=s.openServedReader(sm,byteRange{0,v.size-1})
      h:=sha256.New()
      for {d,e:=rd.next();if e==io.EOF{break};mustOK(t,e);h.Write(d)}
      rd.close()
      digest:=[32]byte(h.Sum(nil))
      if expected[digest]<=0{t.Fatal("history differs from the pinned archive",lane)}
      expected[digest]--
     }
     for _,n:=range expected{if n!=0{t.Fatal("pinned history was lost",lane,n)}}
     mustOK(t,s.Close())
     t.Logf("MA2247 row lane=%s rep=%d mode=%d packs=%d objects=%d bundles=%d buffered=%d local_calls=%d local_bytes=%d verified=%d get_bytes=%d alloc=%d heap_delta=%d cached_index_peak=%d cached_index_drop=%d wall_with_gc_not_comparable=%d live_after_put_max=%d live_after_verify_max=%d",lane,rep,mode,got.Packs,got.Objects,got.Bundles,n,calls,readBytes,got.VerifyBytes,got.Remote.GetBytes,after.TotalAlloc-before.TotalAlloc,int64(after.HeapAlloc)-int64(before.HeapAlloc),ma2237PreparedPeak.Load(),ma2237Dropped.Load(),wall.Nanoseconds(),uploaded,afterVerify)
    }
   }
  })
 }
}
