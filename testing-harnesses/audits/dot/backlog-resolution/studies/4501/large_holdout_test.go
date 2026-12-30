package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5StandardPipeline4488(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Filters []struct{ID,Flags uint16;Params []uint32};Chunks []struct{Coordinates []uint64;Offset,WireBytes,RawBytes int64;Mask uint32;WireSHA,RawSHA string}}}
 var ref struct{Rows []struct{File string;Chunks []struct{Held,CanonicalExact bool;OddFletcher int}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4484/out/result.json");must(e);must(json.Unmarshal(b,&panel));b,e=os.ReadFile("/tmp/zs-resume/studies/4487/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 var actual,held,wire,odd,inner int64;trailingTest:=false
 for i,q:=range panel.Rows{r:=ref.Rows[i];if r.File!=q.File{t.Fatal("source order")};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4484_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("source")};var specs []HDF5FilterSpec;for _,f:=range q.Filters{specs=append(specs,HDF5FilterSpec{ID:f.ID,Flags:f.Flags,Parameters:f.Params})}
  for j,c:=range q.Chunks{rr:=r.Chunks[j];if rr.Held{held++;continue};z:=b[c.Offset:c.Offset+c.WireBytes];wh,rh:=id(c.WireSHA),id(c.RawSHA);raw,artifact,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,c.RawBytes,c.WireBytes,1<<20,1<<20,wh,rh)
   must(e);if sha256.Sum256(raw)!=rh{t.Fatal("raw")}
   out,e:=ReplayExactHDF5StandardPipeline(ctx,raw,artifact,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(out,z){t.Fatal("ordered physical body",q.File,j)}
   if len(artifact)>0{inner++};actual++;wire+=c.WireBytes;odd+=int64(rr.OddFletcher)
   if len(specs)==1&&specs[0].ID==1&&c.Mask==0&&!trailingTest{bad:=append(append([]byte(nil),z...),0);if a,ar,e:=DecodeExactHDF5StandardPipeline(ctx,bad,specs,c.Mask,c.RawBytes,int64(len(bad)),1<<20,1<<20,sha256.Sum256(bad),rh);e==nil||a!=nil||ar!=nil{t.Fatal("trailing deflate stream")};if a,e:=ReplayExactHDF5StandardPipeline(ctx,raw,bad,specs,c.Mask,int64(len(bad)),1<<20,1<<20,rh,wh);e==nil||a!=nil{t.Fatal("bad artifact")};trailingTest=true}
  }
 }
 if actual!=1704||held!=324||wire!=310447||odd!=154||inner!=1296||!trailingTest{t.Fatal("inventory",actual,held,wire,odd,inner)}
 t.Logf("actual exact HDF5 pipeline bodies=%d zlib-stage reused=%d held=%d odd checksum=%d wire=%d",actual,inner,held,odd,wire)
}

func TestBacklogNativeHDF5IntegerScale4492(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var a struct{Rows []struct{File,FileSHA string;Filters []struct{ID,Flags uint16;Params []uint32};Chunks []struct{Offset,WireBytes,RawBytes int64;Mask uint32;WireSHA,RawSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4484/out/result.json");must(e);must(json.Unmarshal(b,&a));var actual,controls,held,full,zero int64
 for _,q:=range a.Rows{if len(q.Filters)==0||q.Filters[0].ID!=6{continue};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4484_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("source")};var specs []HDF5FilterSpec;for _,f:=range q.Filters{specs=append(specs,HDF5FilterSpec{ID:f.ID,Flags:f.Flags,Parameters:f.Params})}
  for _,c:=range q.Chunks{z:=b[c.Offset:c.Offset+c.WireBytes];wh,rh:=id(c.WireSHA),id(c.RawSHA);raw,artifact,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,c.RawBytes,c.WireBytes,1<<20,1<<20,wh,rh);must(e);v,e:=ReplayExactHDF5StandardPipeline(ctx,raw,artifact,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(v,z){t.Fatal("scale/gzip exact wire")};actual++}
 }
 var p struct{Rows []struct{File,FileSHA string;Bits int;LogicalExact bool;Params []uint32;Chunks []struct{Offset,WireBytes int64;Mask uint32;WireSHA,RawSHA,RawHex string}}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4490/out/result.json");must(e);must(json.Unmarshal(b,&p))
 for _,q:=range p.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4490_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("edge source")};specs:=[]HDF5FilterSpec{{ID:6,Flags:1,Parameters:q.Params}}
  for _,c:=range q.Chunks{z:=b[c.Offset:c.Offset+c.WireBytes];wh,rh:=id(c.WireSHA),id(c.RawSHA);expected,e:=hex.DecodeString(c.RawHex);must(e);v,artifact,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,int64(len(expected)),c.WireBytes,1<<20,1<<20,wh,rh);must(e);if !bytes.Equal(v,expected)||len(artifact)!=0{t.Fatal("edge raw")};out,e:=ReplayExactHDF5StandardPipeline(ctx,v,nil,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(out,z){t.Fatal("edge original stage",q.File)};controls++;if !q.LogicalExact{held++};if int(z[0])==q.Bits{full++};if z[0]==0{zero++}
   if controls==1{bad:=append([]byte(nil),z...);bad[len(bad)-1]|=1;if a,ar,e:=DecodeExactHDF5StandardPipeline(ctx,bad,specs,c.Mask,int64(len(expected)),int64(len(bad)),1<<20,1<<20,sha256.Sum256(bad),rh);e==nil||a!=nil||ar!=nil{t.Fatal("padding proof")};if a,e:=ReplayExactHDF5StandardPipeline(ctx,v,nil,specs,c.Mask,c.WireBytes,c.WireBytes-1,1<<20,rh,wh);e==nil||a!=nil{t.Fatal("intermediate budget")}}
  }
 }
 if actual!=324||controls!=640||held!=144||full!=128||zero!=64{t.Fatal("inventory",actual,controls,held,full,zero)}
 t.Logf("actual scale/gzip chunks=%d direct controls=%d full-width=%d zero-bit=%d external file read held=%d",actual,controls,full,zero,held)
}
