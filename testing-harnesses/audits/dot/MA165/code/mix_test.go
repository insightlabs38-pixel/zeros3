package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "runtime"
 "sync"
 "testing"
 "time"
)
func TestMA165ParallelOwnedReaders(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 const bucket="parallel-parts"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 s.writeMultipartAdopt=false
 input:=[][]byte{
  fixture102("random",int(minMultipartPartSize)+7887,1502),
  fixture102("periodic",int(minMultipartPartSize)+6409,1503),
  fixture102("repeated",273277,1504),
 }
 h:=sha256.New();for _,b:=range input{h.Write(b)};expected:=hex.EncodeToString(h.Sum(nil))
 type req165 struct{key,id string;parts []completedPart}
 for _,workers:=range []int{2,6}{
  for rep:=range 4{
   for j:=range 2{
    mode:=uint32((rep+rep/2+j)%2*4)
    rs:=make([]req165,workers)
    for i:=range rs{
     rs[i].key=fmt.Sprintf("keys/%d-%d-%d-%d",workers,rep,mode,i)
     rs[i].id,e=s.CreateMultipartUpload(bucket,rs[i].key,"text/plain",nil);if e!=nil{t.Fatal(e)}
     for k,b:=range input{
      tag,e:=s.UploadPart(bucket,rs[i].key,rs[i].id,k+1,b);if e!=nil{t.Fatal(e)}
      rs[i].parts=append(rs[i].parts,completedPart{PartNumber:k+1,ETag:tag})
     }
    }
    s.sealSegments();partMode102.Store(mode)
    var g sync.WaitGroup
    start:=make(chan struct{})
    errors:=make([]error,workers)
    for i,r:=range rs{
     g.Go(func(){
      <-start
      _,m,e:=s.CompleteMultipartUpload(bucket,r.key,r.id,r.parts)
      if e!=nil||m.ObjectSHA256!=expected{errors[i]=fmt.Errorf("completion %d: %v, %s",i,e,m.ObjectSHA256)}
     })
    }
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    now:=time.Now();close(start);g.Wait();ns:=time.Since(now).Nanoseconds()
    runtime.ReadMemStats(&b)
    for _,e:=range errors{if e!=nil{t.Fatal(e)}}
    fmt.Printf("MA165MIX %d %d %d %d %d\n",workers,rep,mode,ns,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
}
