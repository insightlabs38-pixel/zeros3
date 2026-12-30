package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5RecursiveNBit4504(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Params []uint32;LogicalExact bool;Chunks []struct{Offset,WireBytes int64;Mask uint32;WireSHA,RawSHA,RawHex string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4502/out/result.json");must(e);must(json.Unmarshal(b,&panel));var exact,held,wire int64
 for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4502_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("source")};specs:=[]HDF5FilterSpec{{ID:5,Flags:1,Parameters:q.Params}}
  for _,c:=range q.Chunks{z:=b[c.Offset:c.Offset+c.WireBytes];expected,e:=hex.DecodeString(c.RawHex);must(e);wh,rh:=id(c.WireSHA),id(c.RawSHA);v,a,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,int64(len(expected)),c.WireBytes,1<<20,1<<20,wh,rh)
   if !q.LogicalExact{if e==nil||v!=nil||a!=nil{t.Fatal("truncated producer body cannot restore missing field")};if q,e:=ReplayExactHDF5StandardPipeline(ctx,expected,nil,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);e==nil||q!=nil{t.Fatal("refuse claiming missing original bits")};held++;continue}
   must(e);if len(a)!=0||!bytes.Equal(v,expected){t.Fatal("recursive raw",q.File)};out,e:=ReplayExactHDF5StandardPipeline(ctx,v,nil,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(out,z){t.Fatal("recursive original wire")};exact++;wire+=c.WireBytes
   if exact==1{bad:=append([]uint32(nil),q.Params...);bad[3]=99;if a,b,e:=DecodeExactHDF5StandardPipeline(ctx,z,[]HDF5FilterSpec{{ID:5,Parameters:bad}},c.Mask,int64(len(expected)),c.WireBytes,1<<20,1<<20,wh,rh);e==nil||a!=nil||b!=nil{t.Fatal("invalid descriptor")}}
  }
 }
 if exact!=16||held!=4||wire!=2484{t.Fatal("inventory",exact,held,wire)}
 t.Logf("actual recursive Nbit valid chunks=%d original wire=%d incomplete external source held=%d",exact,wire,held)
}
