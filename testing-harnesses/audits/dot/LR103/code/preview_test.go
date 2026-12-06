package main

import (
 "bytes"
 "fmt"
 "math/rand"
 "io"
 "os"
 "path/filepath"
 "testing"
)
func TestLR103LooseExactIO(t *testing.T){
 dir:=t.TempDir()
 for _,row:=range []struct{size,want int}{{0,0},{1,1},{4096,4096},{4096,8192},{8192,4096},{262144,262144},{262143,262144}}{
  path:=filepath.Join(dir,fmt.Sprintf("body-%d-%d",row.size,row.want))
  data:=make([]byte,row.size);_,_=rand.New(rand.NewSource(int64(row.size+row.want))).Read(data)
  if e:=os.WriteFile(path,data,0600);e!=nil{t.Fatal(e)}
  want,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
  scratch:=&packDataScratch165{limit:cdcMaxChunkSize}
  for _,a:=range []uint32{1}{
   got,e:=readLooseScratch103(path,&packHandles{data165:scratch,expected103:int64(row.want)})
   if e!=nil||!bytes.Equal(got,want){t.Fatalf("mode %d size=%d hint=%d: %v",a,row.size,row.want,e)}
  }
 }
 for _,path:=range []string{dir,filepath.Join(dir,"absent")}{
  _,want:=os.ReadFile(path)
  for _,a:=range []uint32{1}{
   _,e:=readLooseScratch103(path,&packHandles{data165:&packDataScratch165{limit:cdcMaxChunkSize},expected103:4096})
   if e==nil||e.Error()!=want.Error(){t.Fatalf("mode %d path=%s: %v / %v",a,path,e,want)}
  }
 }
}


func TestLR103PreviewReadsCopyAcrossLooseAndPacked(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 const bucket,key="stream-own","mixed"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"text/plain",nil);if e!=nil{t.Fatal(e)}
 beforeMin,beforeSeg,beforePipe:=directPackMinBytes,smallObjectSegments,ingestAblate.noPipe
 defer func(){directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=beforeMin,beforeSeg,beforePipe}()
 var want []byte
 for i,num:=range []int{279191,262400,335011,131183}{
  directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=beforeMin,beforeSeg,beforePipe
  if i%2==1{directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=1<<62,false,true}
  b:=make([]byte,num);_,_=rand.New(rand.NewSource(int64(46009+i))).Read(b)
  want=append(want,b...)
  if _,e=s.UploadPart(bucket,key,id,i+1,b);e!=nil{t.Fatal(e)}
 }
 s.sealSegments()
 parts,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
 r:=&multipartReader{s:s,parts:parts}
 r.handles.ordinary165=true
 r.handles.data165=&packDataScratch165{limit:cdcMaxChunkSize}
 defer r.handles.close()
 var got [][]byte
 for n:=len(want);n>0;{
  b:=make([]byte,min(n,11351))
  if _,e=io.ReadFull(r,b);e!=nil{t.Fatal(e)}
  got=append(got,b);n-=len(b)
 }
 if !bytes.Equal(want,bytes.Join(got,nil)){t.Fatal("copied output changed across reuse")}
}
