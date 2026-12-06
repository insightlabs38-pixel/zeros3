package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "math/rand"
 "runtime"
 "slices"
 "testing"
 "time"
)

func fixture102(kind string,n int, seed int64) []byte{
 b:=make([]byte,n)
 if kind=="repeated"||kind=="periodic"{
  unit:=make([]byte,128<<10)
  _,_=rand.New(rand.NewSource(seed)).Read(unit)
  if kind=="periodic"{for i:=range unit{unit[i]=byte((i/97+i/4096)%11)}}
  for at:=0;at<len(b);{at+=copy(b[at:],unit)}
 }else{_,_=rand.New(rand.NewSource(seed)).Read(b)}
 return b
}

func TestLR103LooseCompletion(t *testing.T){
 cases:=[]struct{name,kind string;loose bool; parts int}{
  {"loose-random","random",true,3},{"loose-periodic","periodic",true,3},{"loose-repeated","repeated",true,3},
 }
 for _,c:=range cases {
  t.Run(c.name,func(t *testing.T){
   old:=smallObjectSegments
   smallObjectSegments=!c.loose
   defer func(){smallObjectSegments=old}()
   if c.loose{t.Setenv("ZEROS3_DIRECT_PACK_MIB","0")}
   s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
   s.writeMultipartAdopt=false
   const bucket,key="native-complete","multipart/object"
   if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
   inputs:=make([][]byte,c.parts+1)
   h:=sha256.New()
   for i:=range inputs{
    n:=int(minMultipartPartSize)+93+i*10019
    if i==len(inputs)-1{n=438341}
    seed:=int64(6049+i*97)
    if c.kind=="repeated"{seed=6049}
    inputs[i]=fixture102(c.kind,n,seed)
    h.Write(inputs[i])
   }
   expected:=hex.EncodeToString(h.Sum(nil))
   var first []chunkRef
   var etag string
   for rep:=range 9{
    for off:=range 3{
     mode:=(rep+off)%3
     id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
     requested:=make([]completedPart,len(inputs))
     for i,data:=range inputs{
      eTag,e:=s.UploadPart(bucket,key,id,i+1,data);if e!=nil{t.Fatal(e)}
      requested[i]=completedPart{PartNumber:i+1,ETag:eTag}
     }
     s.sealSegments()
     if rep==0&&off==0{
      parts,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
      packed,total:=0,0
      for _,pt:=range parts{for _,ref:=range pt.chunks{d,e:=decodeHexSHA256(ref.SHA256);if e!=nil{t.Fatal(e)};if _,ok:=s.packLookup(d);ok{packed++};total++}}
      fmt.Printf("LR103FIX %s %d %d\n",c.name,packed,total);if packed!=0{t.Fatal("fixture needs true loose records")}
     }
     partMode102.Store(uint32(mode));runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     o0,r0,f0:=partOpens102.Load(),partReads102.Load(),partFetches102.Load();l0,x0:=looseHits103.Load(),looseFallback103.Load()
     now:=time.Now()
     _,out,e:=s.CompleteMultipartUpload(bucket,key,id,requested)
     ns:=time.Since(now).Nanoseconds()
     opens,reads,fetches:=partOpens102.Load()-o0,partReads102.Load()-r0,partFetches102.Load()-f0
     runtime.ReadMemStats(&b)
     if e!=nil{t.Fatal(e)}
     if out.ObjectSHA256!=expected||fetches==0{t.Fatalf("changed output or no fallback payload: %s %d",out.ObjectSHA256,fetches)}
     if first==nil{first=slices.Clone(out.Chunks);etag=out.ETag}else if !slices.Equal(first,out.Chunks)||out.ETag!=etag{t.Fatal("changed CDC or ETag")}
     fmt.Printf("LR103COMP %s %d %d %d %d %d %d %d %d %d %d\n",c.name,rep,mode,ns,b.TotalAlloc-a.TotalAlloc,opens,reads,fetches,len(first),looseHits103.Load()-l0,looseFallback103.Load()-x0)
     if rep==0{
      obj,e:=s.lookupObject(bucket,key);if e!=nil{t.Fatal(e)}
      data,e:=s.readVerifiedManifest(obj.manifestUUID,obj.manifestSHA256);if e!=nil{t.Fatal(e)}
      rdr:=s.openObjectReader(data,byteRange{start:0,end:obj.size-1})
      h:=sha256.New()
      var n int64
      for {
       piece,err:=rdr.next()
       if err==io.EOF{break}
       if err!=nil{rdr.close();t.Fatal(err)}
       h.Write(piece);n+=int64(len(piece))
      }
      rdr.close()
      if n!=obj.size||hex.EncodeToString(h.Sum(nil))!=expected||data.ObjectSHA256!=expected||!bytes.Equal([]byte(data.ETag),[]byte(etag)){t.Fatal("committed bytes or manifest changed")}
     }
    }
   }
  })
 }
}
