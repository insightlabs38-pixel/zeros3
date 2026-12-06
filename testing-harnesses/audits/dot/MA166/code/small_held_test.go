package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math/rand"
 "os"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA166SmallHeld(t *testing.T){
 loose:=os.Getenv("MA166_LOOSE")=="yes"
 prior:=smallObjectSegments
 if loose{smallObjectSegments=false}
 defer func(){smallObjectSegments=prior}()
 root:=t.TempDir()
 s,e:=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
 s.writeMultipartAdopt=false
 if e=s.CreateBucket("held");e!=nil{t.Fatal(e)}
 for _,size:=range []int{0,13,4096,45883,151373,351211,1101043}{
  t.Run(fmt.Sprint(size),func(t *testing.T){
   key:=fmt.Sprint(size)
   data:=make([]byte,size);_,_=rand.New(rand.NewSource(int64(71933+size))).Read(data)
   sum:=sha256.Sum256(data);want:=hex.EncodeToString(sum[:])
   var canon []chunkRef
   var firstTag string
   var known bool
   for rep:=range 8{
    for shift:=range 3{
     arm:=(rep+shift)%3
     var ids []string
     var tags []string
     for range 8{
      id,e:=s.CreateMultipartUpload("held",key,"text/plain",nil);if e!=nil{t.Fatal(e)}
      tag,e:=s.UploadPart("held",key,id,1,data);if e!=nil{t.Fatal(e)}
      ids=append(ids,id);tags=append(tags,tag)
     }
     if rep==0&&shift==0{
      p,e:=s.ListParts("held",key,ids[0]);if e!=nil{t.Fatal(e)}
      packed:=0
      for _,r:=range p[0].chunks{h,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};if _,ok:=s.packLookup(h);ok{packed++}}
      if loose&&packed!=0{t.Fatal("pure loose control still packed")}
      fmt.Printf("MA166HELD_FIX %d %d %d %t\n",size,packed,len(p[0].chunks),loose)
     }
     partMode102.Store(uint32(arm))
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     hits:=looseHits103.Load()
     now:=time.Now()
     for i,id:=range ids{
      _,m,e:=s.CompleteMultipartUpload("held",key,id,[]completedPart{{PartNumber:1,ETag:tags[i]}})
      if e!=nil||m.ObjectSHA256!=want{t.Fatal("output did not match",e)}
      if !known{canon=slices.Clone(m.Chunks);firstTag=m.ETag;known=true}
      if !slices.Equal(m.Chunks,canon)||m.ETag!=firstTag{t.Fatal("changed canonical layout")}
     }
     n:=time.Since(now).Nanoseconds()
     runtime.ReadMemStats(&b)
     fmt.Printf("MA166HELD %d %d %d %d %d %d\n",size,rep,arm,n,b.TotalAlloc-a.TotalAlloc,looseHits103.Load()-hits)
    }
   }
  })
 }
}
