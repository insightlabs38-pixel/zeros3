package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math/rand"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA166SmallCompletion(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 s.writeMultipartAdopt=false
 if e=s.CreateBucket("small");e!=nil{t.Fatal(e)}
 for _,size:=range []int{0,9,4096,40927,130997,308991,901177}{
  t.Run(fmt.Sprint(size),func(t *testing.T){
   data:=make([]byte,size)
   _,_=rand.New(rand.NewSource(int64(4157+size))).Read(data)
   sha:=sha256.Sum256(data)
   expected:=hex.EncodeToString(sha[:])
   var first []chunkRef
   var etag string
   for rep:=range 12{
    for i:=range 3{
     mode:=(rep+i)%3
     id,e:=s.CreateMultipartUpload("small","target","text/plain",nil);if e!=nil{t.Fatal(e)}
     tag,e:=s.UploadPart("small","target",id,1,data);if e!=nil{t.Fatal(e)}
     if rep==0&&i==0{
      pp,e:=s.ListParts("small","target",id);if e!=nil||len(pp)!=1{t.Fatal(e)}
      packed:=0
      for _,r:=range pp[0].chunks {
       d,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)}
       if _,ok:=s.packLookup(d);ok{packed++}
      }
      fmt.Printf("MA166FIX %d %d %d\n",size,packed,len(pp[0].chunks))
     }
     partMode102.Store(uint32(mode))
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     copy0,fb0:=looseHits103.Load(),looseFallback103.Load()
     now:=time.Now();_,man,e:=s.CompleteMultipartUpload("small","target",id,[]completedPart{{PartNumber:1,ETag:tag}})
     ns:=time.Since(now).Nanoseconds();runtime.ReadMemStats(&b)
     if e!=nil||man.ObjectSHA256!=expected{t.Fatal("wrong digest",e)}
     if first==nil{first=slices.Clone(man.Chunks);etag=man.ETag}
     if !slices.Equal(first,man.Chunks)||!bytes.Equal([]byte(etag),[]byte(man.ETag)){t.Fatal("wrong boundary or ETag")}
     fmt.Printf("MA166SMALL %d %d %d %d %d %d %d\n",size,rep,mode,ns,b.TotalAlloc-a.TotalAlloc,looseHits103.Load()-copy0,looseFallback103.Load()-fb0)
    }
   }
  })
 }
}
