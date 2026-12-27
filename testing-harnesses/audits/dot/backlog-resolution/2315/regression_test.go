package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestBacklogNativeRetirementOrder2315(t *testing.T) {
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 for _,pins:=range []int{256,1024}{
  var expected *AuthRevertReport
  for _,arm:=range []int{0,1}{
   s,e:=OpenStore(t.TempDir());must(e)
   must(s.CreateBucket("revert"));must(s.KeepVersions("revert"))
   type saved struct{m manifestV1;sha [32]byte}
   var all []saved
   put:=func(key string,p []byte)manifestV1{ o,e:=s.PutObject("revert",key,p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(o.manifestUUID,o.manifestSHA256);must(e);all=append(all,saved{m,sha256.Sum256(p)});return m }
   for i:=0;i<4;i++{
    at:=i*117903
    p:=bytes.Clone(raw[at:at+(512<<10)])
    k:=fmt.Sprintf("history/%d",i)
    put(k,p)
    for v:=0;v<2;v++{p=bytes.Clone(p);for j:=v*257;j<len(p);j+=4096{p[j]^=byte(v+1)};put(k,p)}
   }
   _,e=s.AuthorityMigrate(AuthPolicy{Bucket:"revert",Prefix:"history/",Apply:true,AllowDelta:true,MinSaving:.001,MinObject:32768,MaxDepth:2,MaxBases:1,Candidates:4,Workers:2,Order:"oldest"});must(e)
   for i:=0;i<pins;i++{
    at:=i*7937%(len(raw)-4096);p:=append(bytes.Clone(raw[at:at+4096]),[]byte(fmt.Sprintf("pin/%d",i))...)
    m:=put(fmt.Sprintf("pin/%d",i),p);must(s.authEnsurePin(&authObj{sha:sha256.Sum256(p),man:m}))
   }
   files,e:=s.authFiles();must(e)
   var counts [authHardDepth+1]int
   for _,id:=range files{r,e:=s.authLoad(id);must(e);if r!=nil{counts[r.Depth]++}}
   if len(files)<pins||counts[0]==len(files){t.Fatal("actual mixed authority fixture not attained",counts)}
   v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
   runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now()
   var r AuthRevertReport
   if arm==0{r,e=s.stockAuthorityRevertAll2315()}else{r,e=s.AuthorityRevertAll()};must(e)
   elapsed:=time.Since(start);runtime.ReadMemStats(&after)
   if expected==nil{expected=&r}else if *expected!=r{t.Fatal("stock/candidate report differs",*expected,r)}
   if r.Records!=len(files)||r.Retired!=len(files){t.Fatal("incomplete",r)}
   remain,e:=s.authFiles();must(e);if len(remain)!=0{t.Fatal("records remain")}
   for _,x:=range all{p,e:=s.manifestBytes(x.m);must(e);if sha256.Sum256(p)!=x.sha{t.Fatal("retained or current bytes changed")}}
   v,e=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
   t.Logf("pins=%d arm=%d actual_depths=%v checked_bodies=%d report=%+v alloc=%d wall=%s",pins,arm,counts,len(all),r,after.TotalAlloc-before.TotalAlloc,elapsed)
   must(s.Close())
  }
 }
}
