package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath")
func TestHDF5VLenNative4531(t *testing.T){
 type value struct{Index int;Count,Object uint32;Heap int64;Offset *int64;Bytes int64;SHA string}
 var m struct{Rows []struct{File,FileSHA string;DescriptorOffset,DescriptorBytes int64;BaseElementBytes uint32;Kind byte;Heaps []struct{Offset,Bytes int64;Objects int};Records []value}}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 
 ctx:=context.Background();files,values,nils,empty:=0,0,0,0;var wire int64
 for _,panel:=range []struct{ID,Env string}{{"4530","ZS4529_INPUT"},{"4533","ZS4532_INPUT"}}{raw,e:=os.ReadFile("/tmp/zs-resume/studies/"+panel.ID+"/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};for _,q:=range m.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(panel.Env),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b)
  build:=func(maxV,maxTotal int64,maxRecords,maxObjects int)(*HDF5VLenDirectory,error){return BuildHDF5VLenDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,maxV,maxTotal,maxRecords,100,maxObjects)}
  d,e:=build(1<<20,1<<20,2000,2000);if e!=nil{t.Fatal(q.File,e)};if d.Physical.Offset!=q.DescriptorOffset||d.Physical.StoredBytes!=q.DescriptorBytes||d.BaseElementBytes!=q.BaseElementBytes||d.Kind!=q.Kind||d.HeapCollections!=len(q.Heaps)||len(d.Values)!=len(q.Records){t.Fatal("directory",q.File)};objects:=0;for _,h:=range q.Heaps{objects+=h.Objects};if d.HeapObjects!=objects{t.Fatal("heap count")}
  for i,v:=range q.Records{a:=d.Values[i];off:=int64(-1);if v.Offset!=nil{off=*v.Offset};if a.Count!=v.Count||a.Heap!=v.Heap||a.Object!=v.Object||a.Offset!=off||a.Bytes!=v.Bytes||a.SHA!=id(v.SHA){t.Fatal("value receipt",q.File,i)};z,e:=ReadHDF5VLenValue(ctx,r,d,int64(i),a.Bytes);if e!=nil||sha256.Sum256(z)!=a.SHA{t.Fatal("selected payload",q.File,i,e)};if off>=0&&!bytes.Equal(z,b[off:off+a.Bytes]){t.Fatal("exact payload")};if a.Bytes>0{if z,e:=ReadHDF5VLenValue(ctx,r,d,int64(i),a.Bytes-1);e==nil||z!=nil{t.Fatal("value budget")}}else if a.Heap==0{nils++}else{empty++};wire+=a.Bytes;values++
  }
  if z,e:=build(1<<20,d.ValueBytes-1,2000,2000);e==nil||z!=nil{t.Fatal("total value budget")};if z,e:=build(1<<20,1<<20,len(d.Values)-1,2000);e==nil||z!=nil{t.Fatal("descriptor count budget")};if z,e:=build(1<<20,1<<20,2000,d.HeapObjects-1);e==nil||z!=nil{t.Fatal("heap object count budget")}
  for i,v:=range d.Values{if v.Bytes>0{bad:=append([]byte(nil),b...);bad[v.Offset]^=1;if z,e:=ReadHDF5VLenValue(ctx,bytes.NewReader(bad),d,int64(i),v.Bytes);e==nil||z!=nil{t.Fatal("changed heap payload")};break}}
  files++
 }}
 if files!=10||values!=4490||wire!=1011536||nils!=12||empty!=338{t.Fatal("inventory",files,values,wire,nils,empty)};t.Logf("actual files=%d values=%d physical=%d nil=%d stored empty=%d",files,values,wire,nils,empty)
}
