package main
import (
 "bytes"
 "errors"
 "os"
 "path/filepath"
 "testing"
)
func TestLR100LogicalErrorOrder(t *testing.T){
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 const bucket="missing-locals"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 var entries []listedObject
 for _,k:=range []string{"a","b","c","d"}{
  v,e:=s.PutObject(bucket,k,[]byte(k),"text/plain",nil);if e!=nil{t.Fatal(e)}
  entries=append(entries,listedObject{key:k,entry:v})
 }
 for _,i:=range []int{1,3}{
  if e=os.Remove(filepath.Join(s.root,"manifests",entries[i].entry.manifestUUID+".json"));e!=nil{t.Fatal(e)}
 }
 for _,i:=range []int{0,1,2,3,4}{
  got,e:=manifestTimes100(s,entries,i)
  if got!=nil||!errors.Is(e,errManifestUnavailable)||!bytes.Contains([]byte(e.Error()),[]byte(entries[1].entry.manifestUUID)){t.Fatalf("mode=%d unexpected error %v",i,e)}
  for _,q:=range entries{if s.mcache.peek(q.entry.manifestSHA256,q.entry.manifestUUID)!=nil{t.Fatal("listing changed cache admission")}}
 }
}
