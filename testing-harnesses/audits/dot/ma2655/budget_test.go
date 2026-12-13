package main

import(
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math/rand"
 "os"
 "runtime"
 "testing"
 "time"
)

func ma2655TextBound(s string)uint64{
 var n uint64
 for i:=0;i<len(s);i++{
  b:=s[i]
  switch {
  case b=='"'||b=='\\':n+=2
  case b<32||b>126||b=='<'||b=='>'||b=='&':n+=6
  default:n++
  }
 }
 return n
}

// Upper bound for already validated native chunk descriptors (64 lowercase
// hex bytes and a positive length at most 1 MiB). Strings/metadata can be
// arbitrary. Generic or unvalidated descriptor input is not accepted.
func ma2655CommitBound(items []syncCommitRequest)uint64 {
 const envelope=64 // fixed version, items key, delimiters
 const fields=512 // row field names, commas, quotes, braces, bools and integers
 const perChunk=98 // two field keys, hex digest, bounded decimal, separators
 var bound uint64=envelope
 for _,x:=range items{
  bound+=fields + uint64(len(x.Chunks))*perChunk
  bound+=ma2655TextBound(x.CDC)+ma2655TextBound(x.Hash)+ma2655TextBound(x.Bucket)+ma2655TextBound(x.Key)+ma2655TextBound(x.ContentType)+ma2655TextBound(x.ExpectedETag)+ma2655TextBound(x.ExpectedVersion)+ma2655TextBound(x.ObjectSHA256)
  for k,v:=range x.Metadata{bound+=8+ma2655TextBound(k)+ma2655TextBound(v)}
 }
 return bound
}
func ma2655Encode(items []syncCommitRequest)[]byte{
 b,e:=json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version:3,Items:items})
 if e!=nil{panic(e)}
 return b
}
func TestMA2655CommitSizingNeverUnderstatesCanonicalEncoding(t *testing.T){
 data,e:=os.ReadFile(os.Getenv("MA2655_REFS"));if e!=nil||len(data)%36!=0{t.Fatal("invalid captured refs",e)}
 r:=make([]syncChunkDescriptor,0,len(data)/36)
 for i:=0;i<len(data);i+=36{
  n:=binary.LittleEndian.Uint32(data[i+32:i+36]);if n==0||n>1<<20{t.Fatal("unvalidated lengths")}
  r=append(r,syncChunkDescriptor{SHA256:hex.EncodeToString(data[i:i+32]),Length:int64(n)})
 }
 rng:=rand.New(rand.NewSource(2655))
 str:=func()string{a:=make([]byte,rng.Intn(70));_,_=rng.Read(a);return string(a)}
 for trial:=range 640{
  items:=make([]syncCommitRequest,trial%8)
  for i:=range items{
   x:=syncCommitRequest{Protocol:rng.Int(),CDC:str(),Hash:str(),Bucket:str(),Key:str(),ContentType:str(),
    ExpectedETag:str(),ExpectedVersion:str(),ExpectedPublication:rng.Uint64(),ObjectSHA256:str(),
    IfUnchanged:trial%2==0,ExpectAbsent:trial%3==0,Metadata:map[string]string{str():str(),str():str()}}
   x.Chunks=r[:rng.Intn(len(r))]
   items[i]=x
  }
  b:=ma2655CommitBound(items)
  if actual:=len(ma2655Encode(items));b<uint64(actual){t.Fatal("understated randomized envelope",trial,b,actual)}
 }
 for _,n:=range []int{1,4,64,250,271,420}{
  items:=make([]syncCommitRequest,n)
  for i:=range items{
   items[i]=syncCommitRequest{Protocol:1,CDC:"gear-v1",Hash:"sha256",Bucket:"destination",Key:fmt.Sprintf("p/object-%03d",i),ContentType:"application/octet-stream",Chunks:r,ExpectAbsent:true}
  }
  wire:=len(ma2655Encode(items));bound:=ma2655CommitBound(items)
  if bound<uint64(wire){t.Fatal("understated native capture",n,wire,bound)}
  for rep:=range 5{
   for j:=range 3{
    arm:=(j+rep)%3
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now()
    if arm==2{if ma2655CommitBound(items)!=bound{t.Fatal("bound varied")}}else if len(ma2655Encode(items))!=wire{t.Fatal("wire varied")}
    ms:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
    t.Logf("MA2655 n=%d arm=%d rep=%d wire=%d bound=%d may_skip=%t alloc=%d ns=%d",n,arm,rep,wire,bound,bound<=16<<20,b.TotalAlloc-a.TotalAlloc,ms)
   }
  }
 }
}
