package main

import (
 "fmt"
 "math/rand"
 "runtime"
 "slices"
 "sync"
 "testing"
 "time"
)
func TestLR101ConcurrentParts(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)}
 defer s.Close()
 const bucket,key="ordered-parts","large/item"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
 for _,x:=range rand.New(rand.NewSource(10370)).Perm(maxPartNumber){
  if _,e=s.UploadPart(bucket,key,id,x+1,[]byte("fixture"));e!=nil{t.Fatal(e)}
 }
 const readWorkers, width, cycles, writes = 8,16,24,48
 for rep:=range 7{
  for offset:=range 4{
   a:=(rep+offset)%4
   partsMode101.Store(int32(a))
   runtime.GC()
   var rolling sync.WaitGroup
   start:=make(chan struct{})
   rs:=make([]int64,readWorkers*cycles)
   ws:=make([]int64,writes)
   es:=make([]error,readWorkers+1)
   for r:=range readWorkers {
    rolling.Go(func(){
     <-start
     for i:=range cycles{
      // All parts exist; concurrent writes only replace immutable entries.
      marker:=(r*1049+i*389)%(maxPartNumber-width-1)
      t0:=time.Now()
      page,e:=s.ListPartsPage(bucket,key,id,marker,width)
      rs[r*cycles+i]=time.Since(t0).Nanoseconds()
      if e!=nil || len(page.parts)!=width || !page.truncated || page.nextPartNumberMarker!=marker+width{
       es[r]=fmt.Errorf("bad page marker %d: %v",marker,e);return
      }
      for j,v:=range page.parts{
       if v.partNumber!=marker+j+1{
        es[r]=fmt.Errorf("bad part number %d at marker %d offset %d",v.partNumber,marker,j);return
       }
      }
     }
    })
   }
   rolling.Go(func(){
    <-start
    for w:=range writes{
     n:=(w*1447+rep*77)%(maxPartNumber-1)+1
     now:=time.Now();_,e:=s.UploadPart(bucket,key,id,n,[]byte(fmt.Sprintf("updated-%d-%d",rep,w)))
     ws[w]=time.Since(now).Nanoseconds()
     if e!=nil{es[readWorkers]=e;return}
    }
   })
   then:=time.Now();close(start);rolling.Wait();ns:=time.Since(then).Nanoseconds()
   for _,e:=range es{if e!=nil{t.Fatal(e)}}
   slices.Sort(rs);slices.Sort(ws)
   fmt.Printf("LR101MIX %d %d %d %d %d %d %d\n",rep,a,ns,rs[len(rs)/2],rs[(len(rs)*95+99)/100-1],ws[len(ws)/2],ws[(len(ws)*95+99)/100-1])
  }
 }
 partsMode101.Store(0)
}
