package main

import (
 "bytes"
 "errors"
 "io"
 "math/rand"
 "os"
 "testing"
)
func TestMA165ReadSlicesAreOwned(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 const bucket,key="copy-ownership","parts/item"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
 rng:=rand.New(rand.NewSource(71109))
 var wanted []byte
 for i,n:=range []int{98371,152314,87612,243323,63129}{
  b:=make([]byte,n)
  _,_=rng.Read(b)
  wanted=append(wanted,b...)
  if _,e=s.UploadPart(bucket,key,id,i+1,b);e!=nil{t.Fatal(e)}
 }
 s.sealSegments()
 parts,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
 packCount:=0
 for _,part:=range parts{for _,r:=range part.chunks{sum,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};if _,ok:=s.packLookup(sum);ok{packCount++}}}
 if packCount<2{t.Fatal("expected fixture to exercise scratch reuse")}
 m:=&multipartReader{s:s,parts:parts}
 m.handles.ordinary165=true
 m.handles.data165=&packDataScratch165{limit:cdcMaxChunkSize}
 defer m.handles.close()
 var slicesOut [][]byte
 for i:=0;i<len(wanted);{
  b:=make([]byte,min(19231,len(wanted)-i))
  n,e:=io.ReadFull(m,b);if e!=nil||n!=len(b){t.Fatalf("read %d: %v",n,e)}
  i+=n
  slicesOut=append(slicesOut,b)
 }
 if _,e=m.Read(make([]byte,1));e!=io.EOF{t.Fatal("missing exact EOF",e)}
 if !bytes.Equal(bytes.Join(slicesOut,nil),wanted){t.Fatal("prior returned bytes changed across later scratch use")}
}
func TestMA165UnavailablePackLeavesUpload(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 s.writeMultipartAdopt=false
 const bucket,key="private-read","target"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
 b:=make([]byte,int(minMultipartPartSize)+1217)
 _,_=rand.New(rand.NewSource(3481)).Read(b)
 var rq []completedPart
 for i,v:=range [][]byte{b,[]byte("tail")} {
  tag,e:=s.UploadPart(bucket,key,id,i+1,v);if e!=nil{t.Fatal(e)}
  rq=append(rq,completedPart{PartNumber:i+1,ETag:tag})
 }
 s.sealSegments()
 p,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
 d,e:=decodeHexSHA256(p[0].chunks[0].SHA256);if e!=nil{t.Fatal(e)}
 snap:=s.packSnap();loc,ok:=snap.lookup(d);if !ok{t.Fatal("expected packed chunk")}
 if e=os.Remove(snap.packs[loc.pack].path);e!=nil{t.Fatal(e)}
 if _,_,e=s.CompleteMultipartUpload(bucket,key,id,rq);e==nil{t.Fatal("unreadable input was accepted")}
 if _,e=s.lookupObject(bucket,key);!errors.Is(e,errNoSuchKey){t.Fatal("failed operation changed visible object",e)}
 tail,e:=s.ListParts(bucket,key,id);if e!=nil||len(tail)!=len(p)||tail[0]!=p[0]||tail[1]!=p[1]{t.Fatal("failed operation changed upload",e)}
}
