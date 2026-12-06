package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestLR103LooseExactIO(t *testing.T){
 dir:=t.TempDir()
 for _,row:=range []struct{size,want int}{{0,0},{1,1},{4096,4096},{4096,8192},{8192,4096},{262144,262144},{262143,262144}}{
  path:=filepath.Join(dir,fmt.Sprintf("body-%d-%d",row.size,row.want))
  data:=fixture102("random",row.size,int64(row.size+row.want))
  if e:=os.WriteFile(path,data,0600);e!=nil{t.Fatal(e)}
  want,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
  scratch:=&packDataScratch165{limit:cdcMaxChunkSize}
  for _,a:=range []uint32{1,2}{
   got,e:=readLooseScratch103(path,&packHandles{data165:scratch,expected103:int64(row.want),readMode103:a})
   if e!=nil||!bytes.Equal(got,want){t.Fatalf("mode %d size=%d hint=%d: %v",a,row.size,row.want,e)}
  }
 }
 for _,path:=range []string{dir,filepath.Join(dir,"absent")}{
  _,want:=os.ReadFile(path)
  for _,a:=range []uint32{1,2}{
   _,e:=readLooseScratch103(path,&packHandles{data165:&packDataScratch165{limit:cdcMaxChunkSize},expected103:4096,readMode103:a})
   if e==nil||e.Error()!=want.Error(){t.Fatalf("mode %d path=%s: %v / %v",a,path,e,want)}
  }
 }
}

func TestLR103MixedNativeCompletion(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 oldDirect,oldSmall,oldPipe:=directPackMinBytes,smallObjectSegments,ingestAblate.noPipe
 defer func(){directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=oldDirect,oldSmall,oldPipe}()
 s.writeMultipartAdopt=false
 if e=s.CreateBucket("mix");e!=nil{t.Fatal(e)}
 input:=[][]byte{
  fixture102("random",int(minMultipartPartSize)+3117,8701),
  fixture102("random",int(minMultipartPartSize)+8129,8801),
  fixture102("periodic",341383,8901),
 }
 refSHA:=sha256.New();for _,b:=range input{refSHA.Write(b)}
 expected:=hex.EncodeToString(refSHA.Sum(nil))
 var first []chunkRef
 var etag string
 for rep:=range 9 {
  for j:=range 3 {
   mode:=(rep+j)%3
   id,e:=s.CreateMultipartUpload("mix","native","text/plain",nil);if e!=nil{t.Fatal(e)}
   var parts []completedPart
   for i,b:=range input {
    directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=oldDirect,oldSmall,oldPipe
    if i==1{directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=math.MaxInt64,false,true}
    et,e:=s.UploadPart("mix","native",id,i+1,b);if e!=nil{t.Fatal(e)}
    parts=append(parts,completedPart{PartNumber:i+1,ETag:et})
   }
   directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=oldDirect,oldSmall,oldPipe
   s.sealSegments()
   if rep==0&&j==0{
    committed,e:=s.ListParts("mix","native",id);if e!=nil{t.Fatal(e)}
    packed,loose:=0,0
    for _,p:=range committed{for _,r:=range p.chunks{d,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};if _,ok:=s.packLookup(d);ok{packed++}else{loose++}}}
    fmt.Printf("LR103PLACEMENT %d %d\n",packed,loose)
    if packed==0||loose==0{t.Fatal("expected real mixed layout")}
   }
   partMode102.Store(uint32(mode))
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
   l0:=looseHits103.Load()
   now:=time.Now()
   _,m,e:=s.CompleteMultipartUpload("mix","native",id,parts)
   elapsed:=time.Since(now).Nanoseconds()
   runtime.ReadMemStats(&b)
   if e!=nil||m.ObjectSHA256!=expected{t.Fatal("native mismatch",e)}
   if first==nil{first=slices.Clone(m.Chunks);etag=m.ETag}else if !slices.Equal(first,m.Chunks)||etag!=m.ETag{t.Fatal("canonical layout changed")}
   fmt.Printf("LR103MIX %d %d %d %d %d\n",rep,mode,elapsed,b.TotalAlloc-a.TotalAlloc,looseHits103.Load()-l0)
  }
 }
}
