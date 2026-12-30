package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5StandardPipeline4488(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Filters []struct{ID,Flags uint16;Params []uint32};Chunks []struct{Coordinates []uint64;Offset,WireBytes,RawBytes int64;Mask uint32;WireSHA,RawSHA string}}}
 var ref struct{Rows []struct{File string;Chunks []struct{Held,CanonicalExact bool;OddFletcher int}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4484/out/result.json");must(e);must(json.Unmarshal(b,&panel));b,e=os.ReadFile("/tmp/zs-resume/studies/4487/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 var actual,held,wire,odd,inner int64;trailingTest:=false
 for i,q:=range panel.Rows{r:=ref.Rows[i];if r.File!=q.File{t.Fatal("source order")};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4484_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("source")};var specs []HDF5FilterSpec;for _,f:=range q.Filters{specs=append(specs,HDF5FilterSpec{ID:f.ID,Flags:f.Flags,Parameters:f.Params})}
  for j,c:=range q.Chunks{rr:=r.Chunks[j];z:=b[c.Offset:c.Offset+c.WireBytes];wh,rh:=id(c.WireSHA),id(c.RawSHA);raw,artifact,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,c.RawBytes,c.WireBytes,1<<20,1<<20,wh,rh)
   if rr.Held{if e==nil||raw!=nil||artifact!=nil{t.Fatal("unqualified active filter")};held++;continue};must(e);if sha256.Sum256(raw)!=rh{t.Fatal("raw")}
   out,e:=ReplayExactHDF5StandardPipeline(ctx,raw,artifact,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(out,z){t.Fatal("ordered physical body",q.File,j)}
   if len(artifact)>0{inner++};actual++;wire+=c.WireBytes;odd+=int64(rr.OddFletcher)
   if len(specs)==1&&specs[0].ID==1&&c.Mask==0&&!trailingTest{bad:=append(append([]byte(nil),z...),0);if a,ar,e:=DecodeExactHDF5StandardPipeline(ctx,bad,specs,c.Mask,c.RawBytes,int64(len(bad)),1<<20,1<<20,sha256.Sum256(bad),rh);e==nil||a!=nil||ar!=nil{t.Fatal("trailing deflate stream")};if a,e:=ReplayExactHDF5StandardPipeline(ctx,raw,bad,specs,c.Mask,int64(len(bad)),1<<20,1<<20,rh,wh);e==nil||a!=nil{t.Fatal("bad artifact")};trailingTest=true}
  }
 }
 if actual!=1704||held!=324||wire!=310447||odd!=154||inner!=1296||!trailingTest{t.Fatal("inventory",actual,held,wire,odd,inner)}
 t.Logf("actual exact HDF5 pipeline bodies=%d zlib-stage reused=%d held=%d odd checksum=%d wire=%d",actual,inner,held,odd,wire)
}
