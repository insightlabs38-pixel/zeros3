package main

import (
 "bytes"
 "crypto/md5"
 "crypto/sha256"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

func TestMA2871AppliedReopen(t *testing.T){
 if os.Getenv("MA2777_ARCHIVES")==""{t.Skip("release corpus absent")}
 useLooseLayout(t,"native full-reopen comparison on immutable packs")
 roots:=t.TempDir()
 s,e:=OpenStore(roots);mustOK(t,e)
 storeID:=s.formatSnapshot().StoreID
 mustOK(t,s.ensureFeature(packHeaderV2Feature))
 raw:=ma2777SourceCorpus(t,os.Getenv("MA2777_ARCHIVES"))
 dir:=tierPackDir(roots,tierHot);mustOK(t,os.MkdirAll(dir,0755))
 var refs []chunkRef
 const width=64
 const packs=4096
 const reuse=4
 want:=raw[:512*width]
 for i:=range packs{
  b,e:=s.newPackBuilder(tierHot,nil,reuse);mustOK(t,e)
  for j:=0;j<reuse;j++{
   k:=i*reuse+j
   p:=raw[k*width:(k+1)*width];h:=sha256.Sum256(p);b.Add(h,p)
   if k<512{refs=append(refs,chunkRef{SHA256:fmt.Sprintf("%x",h),Length:width})}
  }
  f,rows,e:=b.Finish();mustOK(t,e)
  if len(rows)!=reuse||!rows[0].v2{t.Fatal("wrong native pack mode")}
  mustOK(t,os.Rename(f,filepath.Join(dir,fmt.Sprintf("%x",b.sum)+packFileSuffix)))
 }
 mustOK(t,s.reloadPacks())
 mustOK(t,s.CreateBucket("audit"))
 m:=buildManifestV1FromRefs(refs,int64(len(want)),sha256.Sum256(want),fmt.Sprintf("%x",md5.Sum(want)),"application/octet-stream",nil)
 id,d,e:=s.publishManifest(m);mustOK(t,e)
 _,e=s.commitObjectRootChecked("audit","ranges",id,d,m,nil);mustOK(t,e)
 mustOK(t,s.Close())
 files,e:=listPackInventory(roots,storeFormatVersionTiers-1);mustOK(t,e)
 if len(files)!=packs{t.Fatal("wrong physical inventory",len(files))}
 for i:=range files{files[i].hint=reuse}
 expected:=hashTree(t,dir)
 seed:=newLocRunSet(roots,storeID,true)
 defer seed.close()
 mustOK(t,seed.build(files[:128]))
 small:=seed.man
 mustOK(t,seed.build(files[128:]))
 dense:=seed.man
 if len(small.Runs)!=1||len(dense.Runs)!=2{t.Fatal("wrong persisted run geometry")}
 for _,p:=range []struct{name string; m locRunManifest}{{"dense",dense}}{
  mustOK(t,seed.writeManifest(p.m))
  t.Run(p.name,func(t *testing.T){
   for pair:=range 7{
    for order:=range 4{
     lane:=(pair+order)%4
     ma2865Workers.Store([]int32{0,2,2,2}[lane]);ma2865ParallelCount.Store(0)
     ma2871Variant.Store([]int32{0,0,1,2}[lane])
     arm:=[]string{"fence","overlap2","presize","compact"}[lane]
     runtime.GC()
     var a,z runtime.MemStats;runtime.ReadMemStats(&a)
     c,w:=df72CPU(),time.Now()
     v,e:=openStore(roots,false,nsCheckpointDefault())
     cpu,wall:=df72CPU()-c,time.Since(w);runtime.ReadMemStats(&z)
     mustOK(t,e)
     if len(v.packSnap().packs)!=packs{t.Fatal("full reopen lost packs",len(v.packSnap().packs))}
     if got:=ma2865ParallelCount.Load();(got>0)!=(lane>0){t.Fatal("wrong native parallel scope",got,lane)}
     if pair==0{
      rr,e:=v.Verify(true);mustOK(t,e);if !rr.OK(){t.Fatal(rr.Issues)}
     }
     svr,signer:=newTestServerAndSignerFor(t,v)
     for i:=range 6{
      at:=(i*277+pair*311+41)%(len(want)-4096)
      req,p,q:=mustAuthTestRequest("GET","/audit/ranges",nil)
      req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",at,at+4095))
      signTestRequest(t,req,signer,p,q,nil,time.Now(),nil)
      r:=httptest.NewRecorder();svr.ServeHTTP(r,req)
      if r.Code!=http.StatusPartialContent||!bytes.Equal(r.Body.Bytes(),want[at:at+4096]){t.Fatalf("signed range mismatch %d %d",i,r.Code)}
     }
     mustOK(t,v.Close())
     t.Logf("MA2871 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d signed=6",p.name,pair,arm,cpu.Nanoseconds(),wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
    }
   }
  })
 }
 ma2865Workers.Store(0)
 ma2871Variant.Store(0)
 if got:=hashTree(t,dir);got!=expected{t.Fatal("read-only reopen changed physical packs",got,expected)}
 t.Logf("MA2871 complete signed=168 exact-pack-tree=%s",expected)
}
