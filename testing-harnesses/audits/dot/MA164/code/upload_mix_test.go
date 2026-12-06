package main

import (
 "fmt"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)
func TestMA164UploadMix(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 for _,b:=range []string{"main","other"}{if e=s.CreateBucket(b);e!=nil{t.Fatal(e)}}
 for i:=0;i<10000;i++{
  if _,e=s.CreateMultipartUpload("main",fmt.Sprintf("batch/k-%05d",i),"text/plain",nil);e!=nil{t.Fatal(e)}
 }
 const clients, requests, writes=8,12,32
 for rep:=range 8 {
  for offset:=range 2{
   arm:=0
   if (rep+rep/2+offset)%2!=0{arm=5}
   uploadsMode164.Store(int32(arm));runtime.GC()
   start:=make(chan struct{})
   var wg sync.WaitGroup
   var readers [clients*requests]int64
   var writer [writes]int64
   var fail [clients+1]error
   for c:=range clients{
    wg.Go(func(){
     <-start
     for i:=range requests{
      marker:="";base:=0
      if c%2==1{marker="batch/k-09000";base=9001}
      now:=time.Now()
      got,e:=s.ListMultipartUploads("main","batch/","",marker,"",16)
      readers[c*requests+i]=time.Since(now).Nanoseconds()
      if e!=nil||len(got.uploads)!=16||!got.truncated||got.nextKeyMarker!=fmt.Sprintf("batch/k-%05d",base+15){fail[c]=fmt.Errorf("wrong list %s: %v",marker,e);return}
     }
    })
   }
   wg.Go(func(){
    <-start
    for i:=range writes{
     now:=time.Now()
     _,e:=s.CreateMultipartUpload("other",fmt.Sprintf("create-%d-%d-%d",rep,arm,i),"text/plain",nil)
     writer[i]=time.Since(now).Nanoseconds()
     if e!=nil{fail[clients]=e;return}
    }
   })
   now:=time.Now();close(start);wg.Wait();ns:=time.Since(now).Nanoseconds()
   for _,e:=range fail{if e!=nil{t.Fatal(e)}}
   slices.Sort(readers[:]);slices.Sort(writer[:])
   fmt.Printf("MA164MIX %d %d %d %d %d %d %d\n",rep,arm,ns,readers[len(readers)/2],readers[(len(readers)*95+99)/100-1],writer[len(writer)/2],writer[(len(writer)*95+99)/100-1])
  }
 }
 uploadsMode164.Store(0)
}
