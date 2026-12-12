//go:build linux

package main

import(
 "crypto/sha256"
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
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

func TestMA2261VerifiedSmallBundleExact(t *testing.T) {
 g1CDCSpecific(t,"layout")
 for _,lane:=range []string{"nginx","zstd","curl"}{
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
   fixture,e:=OpenStore(dir);mustOK(t,e)
   qualified:=false
   for _,p:=range fixture.packSnap().packs{
    if p.open||p.tier!=tierCold{continue}
    body,e:=os.ReadFile(p.path);mustOK(t,e)
    members:=[]remoteBundleMember{{ID:p.id,Size:int64(len(body))}}
    for _,off:=range []int64{0,838849}{
     want,e:=buildRemoteReadIndex(bytes.NewReader(body),int64(len(body)),p.id,off);mustOK(t,e)
     got,e:=buildRemoteReadIndexWithBuffer(bytes.NewReader(body),int64(len(body)),p.id,off,body);mustOK(t,e)
     if !bytes.Equal(want,got){t.Fatal("raw direct lookup index changed",lane,off)}
    }
    proof,e:=remotePreparePackProofs(body,members,remoteBundleProofMemory);mustOK(t,e)
    if len(proof)!=1||len(proof[0].index)==0{continue}
    dropped,e:=remotePreparePackProofs(body,members,1);mustOK(t,e)
    if dropped!=nil{t.Fatal("retained proof exceeded forced fixture memory cap")}
    qualified=true;break
   }
   mustOK(t,fixture.Close())
   if !qualified{t.Fatal("no native valid fixture for retained proof fallback",lane)}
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
     o.BundleBelow,o.BundleTarget=3<<20,4<<20
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     now:=time.Now()
     got,e:=s.remoteOffload(o);mustOK(t,e)
     wall:=time.Since(now)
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
     if rep==0{image,report=out,got}
     if !maps.Equal(image,out)||report.Packs!=got.Packs||report.Objects!=got.Objects||report.VerifyBytes!=got.VerifyBytes{t.Fatal("exact verified publication changed",lane,rep)}
     counts:=map[string]int{}
     sizes:=map[string]int64{}
     for _,p:=range s.packSnap().packs{if b:=remoteBodyAt(p.path);b!=nil{counts[b.side.Key]++;sizes[b.side.Key]=b.side.ObjectSize}}
     eligibleMulti:=0
     for key,n:=range counts{if n>1&&remoteCanBufferGroup(n,sizes[key],remotePartBytes){eligibleMulti++}}
     if lane=="nginx"&&eligibleMulti==0{t.Fatal("expected a real eligible pinned bundle")}
     if lane=="zstd"&&eligibleMulti!=0{t.Fatal("expected no eligible pinned bundles")}
     var newlyEligible,oversize int
     for key,n:=range counts{
      if n!=1{continue}
      size:=sizes[key]
      if size>2<<20&&remoteCanBufferGroup(n,size,remotePartBytes){newlyEligible++}
      if size>4<<20&&!remoteCanBufferGroup(n,size,remotePartBytes){oversize++}
     }
     if lane=="zstd"&&(newlyEligible!=4||oversize!=0){t.Fatal("zstd did not prove the wider singleton boundary",newlyEligible,oversize)}
     if lane=="curl"&&(newlyEligible!=3||oversize!=1){t.Fatal("curl requires three wider singletons and one ordinary fallback",newlyEligible,oversize)}
     mustOK(t,s.Close())
     s,e=OpenStore(dst);mustOK(t,e)
     df22ReadAll(t,s,bodies)
     ma2261SignedRanges(t,s,latest)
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
     t.Logf("MA2261 row lane=%s rep=%d packs=%d bundles=%d eligible_groups=%d verified=%d wall=%d alloc=%d",lane,rep,got.Packs,got.Bundles,eligibleMulti,got.VerifyBytes,wall.Nanoseconds(),after.TotalAlloc-before.TotalAlloc)
   }

  })
 }
}

func ma2261SignedRanges(t *testing.T,s *Store,want []byte){
 t.Helper()
 creds:=Credentials{AccessKeyID:"ma2261-fixture-client",SecretAccessKey:"ma2261-local-fixture-secret-only"}
 server:=httptest.NewServer(NewServer(s,creds,"us-east-1"))
 defer server.Close()
 for i:=range 32{
  pos:=i*(len(want)-4096)/31
  q,e:=http.NewRequest(http.MethodGet,server.URL+"/b/release",nil);mustOK(t,e)
  q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",pos,pos+4095))
  mustOK(t,signSigV4Request(q,creds,"us-east-1",emptySHA256Hex,time.Now()))
  res,e:=server.Client().Do(q);mustOK(t,e)
  got,e:=io.ReadAll(res.Body);mustOK(t,e);mustOK(t,res.Body.Close())
  if res.StatusCode!=http.StatusPartialContent||!bytes.Equal(got,want[pos:pos+4096]){
   t.Fatalf("signed range %d mismatch: status=%d bytes=%d",i,res.StatusCode,len(got))
  }
 }
}
