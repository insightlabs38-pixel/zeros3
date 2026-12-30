package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5NBit4501(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type rec struct{Offset,WireBytes,RawBytes int64;Mask uint32;WireSHA,RawSHA,RawHex string}
 var derived struct{Rows []struct{File,FileSHA string;Params []uint32;Chunks []rec}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4499/out/result.json");must(e);must(json.Unmarshal(b,&derived))
 var controls,original,noop,wire int64
 run:=func(file,env,sourceSHA string,p []uint32,cs []rec,isOriginal bool){b,e:=os.ReadFile(filepath.Join(os.Getenv(env),file));must(e);if sha256.Sum256(b)!=id(sourceSHA){t.Fatal("source")};specs:=[]HDF5FilterSpec{{ID:5,Flags:1,Parameters:p}}
  for _,c:=range cs{z:=b[c.Offset:c.Offset+c.WireBytes];rawExpected,e:=hex.DecodeString(c.RawHex);must(e);wh,rh:=id(c.WireSHA),id(c.RawSHA);v,a,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,int64(len(rawExpected)),c.WireBytes,1<<20,1<<20,wh,rh);must(e);if len(a)!=0||!bytes.Equal(v,rawExpected){t.Fatal("raw atomic bitfield",file)};out,e:=ReplayExactHDF5StandardPipeline(ctx,v,nil,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(out,z){t.Fatal("exact original",file)};if p[1]!=0{noop++};wire+=c.WireBytes;if isOriginal{original++}else{controls++}
   if controls==1{bad:=append([]byte(nil),z...);bad[len(bad)-1]|=1;if a,ar,e:=DecodeExactHDF5StandardPipeline(ctx,bad,specs,c.Mask,int64(len(rawExpected)),int64(len(bad)),1<<20,1<<20,sha256.Sum256(bad),rh);e==nil||a!=nil||ar!=nil{t.Fatal("padding proof")}}
  }
 }
 for _,q:=range derived.Rows{run(q.File,"ZS4499_INPUT",q.FileSHA,q.Params,q.Chunks,false)}
 var historical struct{Rows []struct{File,FileSHA string;Datasets []struct{Filters []struct{ID uint16;Params []uint32};Chunks []rec}}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4494/out/result.json");must(e);must(json.Unmarshal(b,&historical));for _,q:=range historical.Rows{for _,d:=range q.Datasets{if len(d.Filters)==1&&d.Filters[0].ID==5{run(q.File,"ZS4493_INPUT",q.FileSHA,d.Filters[0].Params,d.Chunks,true)}}}
 if controls!=256||original!=12||noop!=64{t.Fatal("inventory",controls,original,noop)}
 t.Logf("actual atomic Nbit controls=%d original upstream chunks=%d no-op=%d original wire=%d",controls,original,noop,wire)
}
