package main

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA165EncodedPackedCompletion(t *testing.T){
 for _,c:=range []struct{name string;block uint8}{
  {"deflate",0},{"blocked",15},
 }{
  t.Run(c.name,func(t *testing.T){
   root:=t.TempDir()
   s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
   const bucket,key="encoded","multipart/fixture"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   input:=[][]byte{
    fixture102("periodic",int(minMultipartPartSize)+1173,178),
    fixture102("periodic",int(minMultipartPartSize)+11843,179),
    fixture102("periodic",198811,180),
   }
   h:=sha256.New()
   for j:=range input{h.Write(input[j])}
   expected:=hex.EncodeToString(h.Sum(nil))
   prep:=func(s *Store)(string,[]completedPart){
    id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
    req:=make([]completedPart,len(input))
    for i,b:=range input{tag,e:=s.UploadPart(bucket,key,id,i+1,b);if e!=nil{t.Fatal(e)};req[i]=completedPart{PartNumber:i+1,ETag:tag}}
    return id,req
   }
   seed,_:=prep(s)
   s.sealSegments()
   if e=s.Close();e!=nil{t.Fatal(e)}
   opt:=repackOptions{TargetBytes:2<<20,MaxLivePercent:100,Compress:true,Recompress:true,BlockLog:c.block}
   if _,e=repackStore(root,opt);e!=nil{t.Fatal(e)}
   s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
   s.writeMultipartAdopt=false
   seedParts,e:=s.ListParts(bucket,key,seed);if e!=nil{t.Fatal(e)}
   codec:=map[byte]int{}
   for _,part:=range seedParts{
    for _,r:=range part.chunks{
     sum,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)}
     loc,ok:=s.packLookup(sum);if !ok{continue}
     codec[loc.codec]++
     if len(codec)<2{
      var handles packHandles
      e=s.casProofH(sum,nil,&handles);handles.close()
      if e!=nil{t.Fatal(e)}
     }
    }
   }
   matched:=0
   for k,v:=range codec{
    if c.block==0&&k==packCodecDeflate||c.block!=0&&isBlockedCodec(k){matched+=v}
   }
   fmt.Printf("MA165CODEC %s %v %d\n",c.name,codec,matched)
   if matched==0{t.Fatalf("repack did not produce %s records",c.name)}
   var canonical []chunkRef
   var etag string
   for rep:=range 5{
    for j:=range 4{
     mode:=(rep+j)%4
     id,req:=prep(s)
     partMode102.Store(uint32(mode))
     runtime.GC()
     var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
     opened:=partOpens102.Load()
     now:=time.Now()
     _,out,e:=s.CompleteMultipartUpload(bucket,key,id,req)
     ns:=time.Since(now).Nanoseconds()
     runtime.ReadMemStats(&m1)
     if e!=nil||out.ObjectSHA256!=expected{t.Fatalf("completion %d: %v",mode,e)}
     if canonical==nil{canonical=slices.Clone(out.Chunks);etag=out.ETag}
     if !slices.Equal(out.Chunks,canonical)||out.ETag!=etag{t.Fatal("canonical layout changed")}
     fmt.Printf("MA165ENC %s %d %d %d %d %d %d\n",c.name,rep,mode,ns,m1.TotalAlloc-m0.TotalAlloc,partOpens102.Load()-opened,len(canonical))
    }
   }
  })
 }
}
