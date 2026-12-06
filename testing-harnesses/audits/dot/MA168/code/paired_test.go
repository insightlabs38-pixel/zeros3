package main

import (
 "encoding/hex"
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA168SteadyRecordWrite(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 for _,shape:=range []string{"random","repeated","periodic"}{
  t.Run(shape,func(t *testing.T){
   root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
   const bucket,key="bound-cost","target"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   var refs []ingestResult
   for j:=range 3{
    n:=fmt.Sprintf("seed-%d",j)
    id,e:=s.CreateMultipartUpload(bucket,n,"text/plain",nil);if e!=nil{t.Fatal(e)}
    if _,e=s.UploadPart(bucket,n,id,1,body168(shape,j+19));e!=nil{t.Fatal(e)}
    pp,e:=s.ListParts(bucket,n,id);if e!=nil||len(pp)!=1{t.Fatal(e)}
    r:=pp[0];g:=ingestResult{chunks:r.chunks,size:r.size}
    b,e:=hex.DecodeString(r.etag);if e!=nil{t.Fatal(e)};copy(g.etagMD5[:],b)
    refs=append(refs,g)
   }
   id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
   // Price steady-state commits separately from the first fence write.
   if e=s.ensureFeature(partRefsFeature168);e!=nil{t.Fatal(e)}
   for rep:=range 8{
    for j:=range 3{
     arm:=(rep+j)%3
     s.writePartRefs168=arm!=0
     studyPartMode168.Store(uint32(arm))
     runtime.GC()
     var a,b runtime.MemStats
     size,allocated,e:=bytes168(root);if e!=nil{t.Fatal(e)}
     runtime.ReadMemStats(&a)
     now:=time.Now()
     for i:=range 48{
      if _,e=s.commitPart(bucket,key,id,i%12+1,refs[i%3]);e!=nil{t.Fatal(e)}
     }
     elapsed:=time.Since(now).Nanoseconds()
     runtime.ReadMemStats(&b)
     x,y,e:=bytes168(root);if e!=nil{t.Fatal(e)}
     fmt.Printf("MA168PAIR %s %d %d %d %d %d %d\n",shape,rep,arm,x-size,y-allocated,elapsed,b.TotalAlloc-a.TotalAlloc)
    }
   }
   if e=s.Close();e!=nil{t.Fatal(e)}
   v,e:=OpenStoreShared(root);if e!=nil{t.Fatal(e)};defer v.Close()
   result,e:=v.ListParts(bucket,key,id);if e!=nil||len(result)!=12{t.Fatal(e)}
   for n,part:=range result{if !slices.Equal(part.chunks,refs[n%3].chunks){t.Fatal("paired mixed journal changed recipe")}}
  })
 }
}
