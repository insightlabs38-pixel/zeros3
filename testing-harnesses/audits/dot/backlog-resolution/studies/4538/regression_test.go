package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath")
type hdfRagged4538Read struct{r *bytes.Reader;calls,bytes int64}
func (r *hdfRagged4538Read) ReadAt(b []byte,off int64)(int,error){n,e:=r.r.ReadAt(b,off);r.calls++;r.bytes+=int64(n);return n,e}
func TestHDF5RaggedCoalesced4538(t *testing.T){
 type obs struct{Calls,Bytes int64};var m struct{Rows []struct{Study int;File string;Queries [][2]int64;Modes map[string][]obs}};var ref struct{Rows []struct{Study int;File,FileSHA string}}
 read:=func(path string)[]byte{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return b};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4537/out/result.json"),&m);e!=nil{t.Fatal(e)};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4534/out/result.json"),&ref);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};ctx:=context.Background();var calls,bytesN,stockCalls,stockBytes,queries int64
 equal:=func(a,b *HDF5RaggedBuffers)bool{return a.Kind==b.Kind&&a.ElementBytes==b.ElementBytes&&a.Signed==b.Signed&&a.Rows==b.Rows&&bytes.Equal(a.Offsets,b.Offsets)&&bytes.Equal(a.Values,b.Values)&&bytes.Equal(a.NilDescriptor,b.NilDescriptor)}
 for i,q:=range m.Rows{v:=ref.Rows[i];if v.Study!=q.Study||v.File!=q.File{t.Fatal("reference")};env:="ZS4529_INPUT";if q.Study==4532{env="ZS4532_INPUT"};b:=read(filepath.Join(os.Getenv(env),q.File));wh:=id(v.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);d,e:=BuildHDF5VLenDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,2<<20,2000,100,2000);if e!=nil{t.Fatal(e)}
  for j,x:=range q.Queries{a:=&hdfRagged4538Read{r:bytes.NewReader(b)};stock,e:=ReadHDF5VLenRaggedRows(ctx,a,d,x[0],x[1],x[1],2<<20);if e!=nil{t.Fatal(e)};want:=q.Modes["64"][j];c:=&hdfRagged4538Read{r:bytes.NewReader(b)};z,e:=ReadHDF5VLenRaggedRowsCoalesced(ctx,c,d,x[0],x[1],x[1],2<<20,want.Bytes);if e!=nil||!equal(stock,z)||c.calls!=want.Calls||c.bytes!=want.Bytes{t.Fatal("coalesced exact value and actual read geometry",q.File,j,e,c.calls,c.bytes,want)}
   source:=q.Modes["0"][j];if want.Bytes>source.Bytes{fallback:=&hdfRagged4538Read{r:bytes.NewReader(b)};z,e:=ReadHDF5VLenRaggedRowsCoalesced(ctx,fallback,d,x[0],x[1],x[1],2<<20,source.Bytes);if e!=nil||!equal(stock,z)||fallback.calls!=source.Calls||fallback.bytes!=source.Bytes{t.Fatal("budget fallback",e)}}
   if source.Bytes>0{deny:=&hdfRagged4538Read{r:bytes.NewReader(b)};if z,e:=ReadHDF5VLenRaggedRowsCoalesced(ctx,deny,d,x[0],x[1],x[1],2<<20,source.Bytes-1);e==nil||z!=nil||deny.calls!=0{t.Fatal("read budget refusal")}}
   calls+=c.calls;bytesN+=c.bytes;stockCalls+=a.calls;stockBytes+=a.bytes;queries++
  }
  for i,v:=range d.Values{if v.Bytes>0{bad:=append([]byte(nil),b...);bad[v.Offset]^=1;if z,e:=ReadHDF5VLenRaggedRowsCoalesced(ctx,bytes.NewReader(bad),d,int64(i),1,1,2<<20,v.Bytes);e==nil||z!=nil{t.Fatal("selected altered payload")};break}}
 }
 if queries!=320||calls!=366||bytesN!=1847212||stockCalls!=7870||stockBytes!=1693516{t.Fatal("inventory",queries,calls,bytesN,stockCalls,stockBytes)};t.Logf("actual queries=%d stock calls=%d bytes=%d coalesced calls=%d bytes=%d",queries,stockCalls,stockBytes,calls,bytesN)
}
