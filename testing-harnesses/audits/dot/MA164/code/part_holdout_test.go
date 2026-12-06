package main

import (
 "fmt"
 "math/rand"
 "runtime"
 "testing"
 "time"
)
func equalPage101(a,b listPartsPage)bool{
 if a.truncated!=b.truncated||a.nextPartNumberMarker!=b.nextPartNumberMarker||len(a.parts)!=len(b.parts){return false}
 for i,r:=range a.parts{if r!=b.parts[i]{return false}}
 return true
}
func TestMA164PartHoldout(t *testing.T){
 for _,c:=range []struct{name string;n int;lo int;spread bool}{
  {"small-48",48,1,true},{"edge-64",64,1,true},{"small-96",96,1,true},{"mid-1600",1600,1,true},{"dense-5000",5000,1,false},{"cluster-high",2400,7601,false},
 }{
  t.Run(c.name,func(t *testing.T){
   root:=t.TempDir()
   s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
   const bucket,key="parts-panel","large/item"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
   rng:=rand.New(rand.NewSource(126041))
   span:=c.n;if c.spread{span=maxPartNumber}
   for i,x:=range rng.Perm(span)[:c.n]{
    n:=c.lo+x
    if _,e=s.UploadPart(bucket,key,id,n,[]byte("small committed part"));e!=nil{t.Fatal(i,n,e)}
   }
   if e=s.Close();e!=nil{t.Fatal(e)}
   s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
   queries:=[]struct{label string; marker,k int}{
    {"head16",0,16},{"middle16",4900,16},{"tail16",9980,16},{"head-page",0,1000},{"late-page",8250,1000},{"final",10000,1000},{"zero",0,0},{"probe48",3100,48},{"bounded49",3100,49},{"head-single",0,1},
   }
   for _,q:=range queries{
    partsMode101.Store(0)
    old,e:=s.ListPartsPage(bucket,key,id,q.marker,q.k);if e!=nil{t.Fatal(e)}
    for rep:=range 12{
     for j:=range 3{
      a:=(rep+j)%3
      partsMode101.Store(int32(a))
      var m0,m1 runtime.MemStats;runtime.GC();runtime.ReadMemStats(&m0)
      now:=time.Now()
      for range 12{
       got,e:=s.ListPartsPage(bucket,key,id,q.marker,q.k);if e!=nil||!equalPage101(old,got){t.Fatalf("mismatch %s mode %d: %v",q.label,a,e)}
      }
      ns:=time.Since(now).Nanoseconds()
      runtime.ReadMemStats(&m1)
      fmt.Printf("MA164PART %s %s %d %d %d %d %d %t\n",c.name,q.label,rep,a,ns,m1.TotalAlloc-m0.TotalAlloc,len(old.parts),old.truncated)
     }
    }
   }
   partsMode101.Store(0)
  })
 }
}
