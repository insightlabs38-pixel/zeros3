package main

import (
 "bytes"
 "crypto/sha256"
 "errors"
 "fmt"
 "hash"
 "io"
 "os"
 "slices"
 "testing"
 "time"
)
func TestLR102DelayContrast(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 s.writeMultipartAdopt=false
 if e=s.CreateBucket("check");e!=nil{t.Fatal(e)}
 inputs:=[][]byte{fixture102("random",int(minMultipartPartSize)+313,81091),fixture102("random",int(minMultipartPartSize)+511,81097),fixture102("random",382173,81099)}
 for _,shape:=range []string{"open","record"}{
  for rep:=range 4{
   var canonical []chunkRef
   var digest string
   for j:=range 2{
    mode:=(rep+j)%2
    id,e:=s.CreateMultipartUpload("check","asset","text/plain",nil);if e!=nil{t.Fatal(e)}
    var req []completedPart
    for i,b:=range inputs{
     tag,e:=s.UploadPart("check","asset",id,i+1,b);if e!=nil{t.Fatal(e)}
     req=append(req,completedPart{PartNumber:i+1,ETag:tag})
    }
    s.sealSegments()
    partMode102.Store(uint32(mode))
    o0,r0:=partOpens102.Load(),partFetches102.Load()
    shapeOpens102.Store(shape=="open")
    shapeReads102.Store(shape=="record")
    now:=time.Now()
    _,m,e:=s.CompleteMultipartUpload("check","asset",id,req)
    elapsed:=time.Since(now).Nanoseconds()
    shapeOpens102.Store(false)
    shapeReads102.Store(false)
    if e!=nil{t.Fatal(e)}
    if j==0{digest=m.ObjectSHA256;canonical=slices.Clone(m.Chunks)}
    if m.ObjectSHA256!=digest||!slices.Equal(m.Chunks,canonical){t.Fatal("changed canonical assembly")}
    fmt.Printf("LR102SHAPE %s %d %d %d %d %d\n",shape,rep,mode,elapsed,partOpens102.Load()-o0,partFetches102.Load()-r0)
   }
  }
 }
}

func TestLR102ReaderErrorParity(t *testing.T){
 old:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=old}()
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 if e=s.CreateBucket("parts");e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload("parts","body","text/plain",nil);if e!=nil{t.Fatal(e)}
 var wanted bytes.Buffer
 for i,body:=range [][]byte{[]byte("first payload"),[]byte("unavailable payload"),[]byte("last payload")}{
  if _,e=s.UploadPart("parts","body",id,i+1,body);e!=nil{t.Fatal(e)}
  if i==0{wanted.Write(body)}
 }
 parts,e:=s.ListParts("parts","body",id);if e!=nil{t.Fatal(e)}
 missing,e:=decodeHexSHA256(parts[1].chunks[0].SHA256);if e!=nil{t.Fatal(e)}
 if e=os.Remove(s.chunkPath(missing));e!=nil{t.Fatal(e)}
 var baseline error
 for mode:=range uint32(4){
  m:=&multipartReader{s:s,parts:parts,mode:mode}
  // io.Copy observes each variant's byte segment boundaries independently.
  var h hash.Hash=sha256.New()
  n,e:=io.Copy(h,m)
  m.handle.close()
  if mode==0{baseline=e}
  if baseline==nil||e==nil||e.Error()!=baseline.Error()||!errors.Is(e,os.ErrNotExist){t.Fatalf("mode=%d error changed: %v / %v",mode,e,baseline)}
  sum:=sha256.Sum256(wanted.Bytes())
  if n!=int64(wanted.Len())||!bytes.Equal(sum[:],h.Sum(nil)){t.Fatal("missing bytes before error")}
 }
}
