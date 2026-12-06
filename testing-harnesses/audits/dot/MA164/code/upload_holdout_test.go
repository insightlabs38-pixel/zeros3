package main

import (
 "fmt"
 "math/rand"
 "runtime"
 "slices"
 "testing"
 "time"
)
func equalUploads164(a,b listMultipartUploadsPage)bool{
 return a.truncated==b.truncated&&a.nextKeyMarker==b.nextKeyMarker&&a.nextUploadIDMarker==b.nextUploadIDMarker&&slices.Equal(a.uploads,b.uploads)&&slices.Equal(a.commonPrefixes,b.commonPrefixes)
}
func TestMA164UploadPages(t *testing.T){
 dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 const bucket="uploads-main"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 if e=s.CreateBucket("unrelated");e!=nil{t.Fatal(e)}
 var sameID string
 for _,i:=range rand.New(rand.NewSource(5171)).Perm(16900){
  b:=bucket;if i%7==0{b="unrelated"}
  var k string
  switch i%5{
  case 0:k=fmt.Sprintf("batch/multi::group-%04d",i%11)
  case 1:k=fmt.Sprintf("batch/sub/%04d",i%173)
  default:k=fmt.Sprintf("batch/flat-%05d",i)
  }
  if id,err:=s.CreateMultipartUpload(b,k,"text/plain",nil);err!=nil{t.Fatal(err)}else if k=="batch/multi::group-0003"&&b==bucket&&sameID==""{sameID=id}
 }
 if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close()
 for _,q:=range []struct{label,prefix,delim,marker,id string;k int}{
  {"early-small","batch/","","","",16},
  {"early-wide","batch/","","","",1000},
  {"late-small","batch/","","batch/flat-11000","",16},
  {"near-end","batch/flat-","","batch/flat-16880","",16},
  {"same-key","batch/multi::group-0003","","batch/multi::group-0003",sameID,11},
  {"delimited","batch/","/","","",16},
  {"multi-delim","batch/","::","batch/multi::group-0004","",27},
  {"missing","not-present/","","","",100},
  {"zero","batch/","","","",0},
 }{
  uploadsMode164.Store(0)
  want,e:=s.ListMultipartUploads(bucket,q.prefix,q.delim,q.marker,q.id,q.k);if e!=nil{t.Fatal(e)}
  for rep:=range 13{
   for j:=range 6{
    mode:=(rep+j)%6;uploadsMode164.Store(int32(mode))
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    now:=time.Now()
    got,e:=s.ListMultipartUploads(bucket,q.prefix,q.delim,q.marker,q.id,q.k)
    ns:=time.Since(now).Nanoseconds();runtime.ReadMemStats(&b)
    if e!=nil||!equalUploads164(want,got){t.Fatalf("mode %d source %s: %v",mode,q.label,e)}
    fmt.Printf("MA164UP %s %d %d %d %d %d %t\n",q.label,rep,mode,ns,b.TotalAlloc-a.TotalAlloc,len(got.uploads)+len(got.commonPrefixes),got.truncated)
   }
  }
 }
 uploadsMode164.Store(0)
}
