package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath";"encoding/binary")
func TestHDF5Ragged4535(t *testing.T){
 type row struct{Study int;File,FileSHA,Mode,Endian,OffsetSHA,ValuesSHA,NilSHA string;Rows,LogicalBytes,OffsetBytes,NilBitmapBytes int64}
 var m struct{Rows []row};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4534/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();var rows,wire,queries int64
 for _,q:=range m.Rows{env:="ZS4529_INPUT";if q.Study==4532{env="ZS4532_INPUT"};b,e:=os.ReadFile(filepath.Join(os.Getenv(env),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);d,e:=BuildHDF5VLenDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,2<<20,2000,100,2000);if e!=nil{t.Fatal(e)}
  total:=q.LogicalBytes+q.OffsetBytes+q.NilBitmapBytes;full,e:=ReadHDF5VLenRaggedRows(ctx,r,d,0,q.Rows,q.Rows,total);if e!=nil{t.Fatal(q.File,e)};if sha256.Sum256(full.Offsets)!=id(q.OffsetSHA)||sha256.Sum256(full.Values)!=id(q.ValuesSHA)||sha256.Sum256(full.NilDescriptor)!=id(q.NilSHA)||full.Rows!=q.Rows{t.Fatal("external canonical buffers",q.File)}
  for j:=int64(0);j<32;j++{start:=(j*29+j*j*7)%q.Rows;n:=min(1+j%21,q.Rows-start);z,e:=ReadHDF5VLenRaggedRows(ctx,r,d,start,n,n,total);if e!=nil{t.Fatal("selected",e)};first,last:=int64(binary.LittleEndian.Uint64(full.Offsets[start*8:])),int64(binary.LittleEndian.Uint64(full.Offsets[(start+n)*8:]));unit:=int64(full.ElementBytes);if !bytes.Equal(z.Values,full.Values[first*unit:last*unit]){t.Fatal("selected values",q.File,j)}
   for k:=int64(0);k<=n;k++{if binary.LittleEndian.Uint64(z.Offsets[k*8:])!=binary.LittleEndian.Uint64(full.Offsets[(start+k)*8:])-uint64(first){t.Fatal("selected offset")};if k<n&&(z.NilDescriptor[k/8]>>uint(k%8)&1)!=(full.NilDescriptor[(start+k)/8]>>uint((start+k)%8)&1){t.Fatal("nil provenance")}}
   queries++
  }
  if z,e:=ReadHDF5VLenRaggedRows(ctx,r,d,0,q.Rows,q.Rows,total-1);e==nil||z!=nil{t.Fatal("buffer budget")};if z,e:=ReadHDF5VLenRaggedRows(ctx,r,d,0,q.Rows,q.Rows-1,total);e==nil||z!=nil{t.Fatal("row budget")}
  rows+=q.Rows;wire+=q.LogicalBytes
 }
 if rows!=4490||wire!=1011536||queries!=320{t.Fatal("inventory")};t.Logf("actual Arrow-compatible rows=%d logical bytes=%d exact selected ranges=%d",rows,wire,queries)
}
