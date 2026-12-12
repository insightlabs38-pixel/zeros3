package main
import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "testing"
 "time"
)
func ma2449Fixture(t testing.TB,n int)(*Store,[2]snapshotDescriptorV1,[2][]byte){
 root:=t.TempDir()
 s,e:=openStoreWithFeatures(root,true,true,false,false,false,storeResearch{snapshotPages:true})
 if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){if e:=s.Close();e!=nil{t.Error(e)}})
 fixed:=sha256.Sum256([]byte("MA2449 explicit test-only deterministic seed"))
 if e:=os.WriteFile(filepath.Join(root,"journal","metadata-page-key"),fixed[:],0600);e!=nil{t.Fatal(e)}
 rows:=make([]snapshotEntryV1,n)
 for i:=range rows{
  k:=fmt.Sprintf("prefix/%08d",i)
  sha:=sha256.Sum256([]byte(k))
  rows[i]=snapshotEntryV1{Key:k,ManifestUUID:"019ab000-0000-7000-8000-000000000001",ManifestSHA256:hex.EncodeToString(sha[:]),Size:65536+int64(i%17),ETag:"0123456789abcdef",ContentType:"application/octet-stream"}
 }
 var desc [2]snapshotDescriptorV1
 desc[0]=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:"019ab000-0000-7000-8000-000000000002",SourceBucket:"b",SourcePrefix:"prefix/",CreatedAt:time.Unix(1700000000,123456000).UTC(),Entries:rows}
 desc[1]=desc[0]
 desc[1].Entries=slices.Clone(rows)
 for i:=0;i<len(desc[1].Entries);i+=1301{desc[1].Entries[i].Size++}
 desc[1].SnapshotID="019ab000-0000-7000-8000-000000000003"
 var wire [2][]byte
 for i,d:=range desc{
  w,e:=encodeSnapshotDescriptor(d);if e!=nil{t.Fatal(e)};wire[i]=w
  if _,e:=s.buildSnapshotPages(d,w);e!=nil{t.Fatal(e)}
 }
 return s,desc,wire
}
func TestMA2449WarmSnapshotPageBytes(t *testing.T){
 for _,n:=range []int{360,8203}{
  s,d,w:=ma2449Fixture(t,n)
  for j:=range d{
   a,e:=s.buildSnapshotPages(d[j],w[j]);mustOK(t,e)
   b,e:=s.ma2449BuildSnapshotPages(d[j],w[j]);mustOK(t,e)
   if !bytes.Equal(a,b){t.Fatal("snapshot index changed",n,j)}
   if !bytes.HasPrefix(b,[]byte(snapshotPagesMagic)){t.Fatal("did not exercise paged snapshot")}
   got,raw,e:=s.decodeStoredSnapshot(b,nil);mustOK(t,e)
   if !slices.Equal(got.Entries,d[j].Entries)||!bytes.Equal(raw,w[j]){t.Fatal("stored snapshot changed",n,j)}
  }
 }
}
var ma2449Wire []byte
func BenchmarkMA2449(b *testing.B){
 for _,size:=range []int{512,8192,32768}{
  for _,work:=range []string{"identical","sparse-pair"}{
   for _,mode:=range []string{"stock","reuse"}{
    b.Run(fmt.Sprintf("%d/%s/%s",size,work,mode),func(b *testing.B){
     s,d,w:=ma2449Fixture(b,size)
     pos:=0;build:=s.buildSnapshotPages;if mode=="reuse"{build=s.ma2449BuildSnapshotPages}
     ref:=[2][]byte{}
     for i:=range ref{out,e:=s.buildSnapshotPages(d[i],w[i]);if e!=nil{b.Fatal(e)};ref[i]=out}
     b.ReportAllocs()
     for b.Loop(){
      var e error
      ma2449Wire,e=build(d[pos],w[pos]);if e!=nil||!bytes.Equal(ma2449Wire,ref[pos]){b.Fatal("page bytes changed",e)}
      if work=="sparse-pair"{pos^=1}
     }
     ma2449Wire=nil
    })
   }
  }
 }
}
