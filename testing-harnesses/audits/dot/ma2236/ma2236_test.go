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

func TestMA2236BoundedSingletonOffloadExact(t *testing.T) {
 g1CDCSpecific(t,"layout")
 matrix:=[]struct{n int;size,part int64;ok bool}{
  {1,2<<20,16<<20,true},{1,2<<20+1,16<<20,false},{2,2<<20,16<<20,false},{1,1<<20,1<<19,false},{1,0,16<<20,false},
 }
 for _,x:=range matrix{if remoteCanBufferSingleton(x.n,x.size,x.part)!=x.ok{t.Fatal("bounded singleton guard",x)}}
 for _,lane:=range []string{"raw","native","bundled","oversize"}{
  t.Run(lane,func(t *testing.T){
   var dir string
   var bodies map[string][]byte
   if lane=="oversize"{dir,bodies=df22Store(t,8,2_900_000)}else if lane!="native"{dir,bodies=df22Store(t,12,1_100_000)}else{
    dir,bodies=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }
   var image map[string][32]byte
   var report RemoteOffloadReport
   for rep:=range 2{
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
     eligible,oversize:=0,0
     for _,p:=range s.packSnap().packs{
      if b:=remoteBodyAt(p.path);b!=nil{
       if b.side.Size==b.side.ObjectSize {
        if remoteCanBufferSingleton(1,b.side.Size,remotePartBytes){eligible++}
        if b.side.Size>remoteSingletonProofMax{oversize++}
       }
       for _,name:=range []string{p.path,remoteSidecarPath(p.path)}{
        data,e:=os.ReadFile(name);mustOK(t,e);out[filepath.Base(name)]=sha256.Sum256(data)
       }
      }
     }
     if lane=="oversize"&&oversize==0||lane!="oversize"&&eligible==0{t.Fatal("fixture did not exercise the intended size branch",lane,eligible,oversize)}
     if rep==0{image,report=out,got}
     if !maps.Equal(image,out)||report.Packs!=got.Packs||report.Objects!=got.Objects||report.VerifyBytes!=got.VerifyBytes{t.Fatal("exact verified publication changed",lane,rep)}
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
     t.Logf("MA2236 row lane=%s rep=%d packs=%d objects=%d eligible=%d oversized=%d verified=%d get_bytes=%d alloc=%d wall=%d",lane,rep,got.Packs,got.Objects,eligible,oversize,got.VerifyBytes,got.Remote.GetBytes,after.TotalAlloc-before.TotalAlloc,wall.Nanoseconds())
   }
  })
 }
}
