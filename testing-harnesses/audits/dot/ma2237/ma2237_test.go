//go:build linux

package main

import(
 "crypto/sha256"
 "maps"
 "io"
 "fmt"
 "os"
 "os/exec"
 "runtime"
 "path/filepath"
 "testing"
 "time"
)

func TestMA2237BoundedBundleOffloadReadReuse(t *testing.T) {
 g1CDCSpecific(t,"layout")
 defer ma2237Mode.Store(0)
 defer ma2237RetentionLimit.Store(0)
 for _,lane:=range []string{"raw","native","bundled"}{
  t.Run(lane,func(t *testing.T){
   var dir string
   var bodies map[string][]byte
   if lane!="native"{dir,bodies=df22Store(t,12,1_100_000)}else{
    dir,bodies=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }
   var image map[string][32]byte
   var report RemoteOffloadReport
   for rep:=range 5{
    for arm:=range 4{
     mode:=(rep+arm)%4
     ma2237Mode.Store(int32(mode));ma2237Buffered.Store(0);ma2237PreparedPeak.Store(0);ma2237Dropped.Store(0)
     ma2237RetentionLimit.Store(0);if mode==3{ma2237RetentionLimit.Store(2<<10)}
     for i:=range ma2231Bytes{ma2231Bytes[i].Store(0);ma2231Reads[i].Store(0)}
     r:=newDF22Remote(t)
     dst:=filepath.Join(t.TempDir(),"clone")
     if out,e:=exec.Command("cp","-a",dir,dst).CombinedOutput();e!=nil{t.Fatalf("clone: %v %s",e,out)}
     _=os.Remove(filepath.Join(dst,"LOCK"))
     mustOK(t,RemoteInit(dst,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
     s,e:=OpenStore(dst);mustOK(t,e)
     o:=DefaultRemoteOffloadOptions();o.Apply=true
     if lane=="bundled"{o.BundleBelow,o.BundleTarget=2<<20,8<<20}else{o.BundleBelow=0}
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     now:=time.Now()
     got,e:=s.remoteOffload(o);mustOK(t,e)
     wall:=time.Since(now)
     runtime.ReadMemStats(&after)
     if got.Packs==0||got.VerifyBytes!=got.ObjectBytes||lane=="bundled"&&got.Bundles==0{t.Fatal("expected verified original and real control geometry",got)}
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
     if mode==3&&(ma2237Dropped.Load()==0||ma2237PreparedPeak.Load()>2<<10){t.Fatal("retained-index overflow fallback was not exercised",lane,ma2237Dropped.Load(),ma2237PreparedPeak.Load())}
     if mode==2&&lane=="bundled"&&n<=int64(got.Objects-got.Bundles){t.Fatal("no actual multi-pack objects on buffered path",n,got)}
     if mode==1&&lane!="bundled"&&n!=int64(got.Objects){t.Fatal("eligible singleton path not exercised",lane,n,got)}
     var readBytes,calls int64
     for i:=range ma2231Bytes {readBytes+=ma2231Bytes[i].Load();calls+=ma2231Reads[i].Load()}
     mustOK(t,s.Close())
     s,e=OpenStore(dst);mustOK(t,e)
     df22ReadAll(t,s,bodies)
     if lane=="native"{
      for i:=range 3{
       key:=fmt.Sprintf("k%d",i)
       vs,_,e:=s.ListVersions("b",key);mustOK(t,e)
       if len(vs)!=1{t.Fatal("history count changed")}
       v:=vs[0]
       sm,e:=s.servedManifest(v.manifestUUID,v.manifestSHA256);mustOK(t,e)
       rd:=s.openServedReader(sm,byteRange{0,v.size-1})
       h:=sha256.New()
       for {
        d,e:=rd.next();if e==io.EOF{break};mustOK(t,e);h.Write(d)
       }
       rd.close()
       if [32]byte(h.Sum(nil))!=sha256.Sum256(b5Text(uint64(80+i),1500<<10)){t.Fatal("exact native offloaded history does not match",key)}
      }
     }
     mustOK(t,s.Close())
     t.Logf("MA2237 row lane=%s rep=%d mode=%d packs=%d objects=%d buffered=%d local_calls=%d local_bytes=%d verified=%d get_bytes=%d alloc=%d heap_delta=%d cached_index_peak=%d cached_index_drop=%d wall=%d",lane,rep,mode,got.Packs,got.Objects,n,calls,readBytes,got.VerifyBytes,got.Remote.GetBytes,after.TotalAlloc-before.TotalAlloc,int64(after.HeapAlloc)-int64(before.HeapAlloc),ma2237PreparedPeak.Load(),ma2237Dropped.Load(),wall.Nanoseconds())
    }
   }
  })
 }
}
