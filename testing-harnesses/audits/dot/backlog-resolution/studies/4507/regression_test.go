package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5ExplicitScale4507(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type chunk struct{Offset,WireBytes int64;Mask uint32;WireSHA,RawSHA,RawHex string};var p struct{Rows []struct{File,FileSHA string;Params []uint32;InputEquivalent bool;Chunks []chunk}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4505/out/result.json");must(e);must(json.Unmarshal(b,&p));var actual,historical,lossy int64
 run:=func(file,env,sourceSHA string,params []uint32,cs []chunk,old,inputEquivalent bool){b,e:=os.ReadFile(filepath.Join(os.Getenv(env),file));must(e);if sha256.Sum256(b)!=id(sourceSHA){t.Fatal("source")};specs:=[]HDF5FilterSpec{{ID:6,Flags:1,Parameters:params}}
  for _,c:=range cs{z:=b[c.Offset:c.Offset+c.WireBytes];wh,rh:=id(c.WireSHA),id(c.RawSHA);expect,e:=hex.DecodeString(c.RawHex);must(e);raw,artifact,e:=DecodeExactHDF5StandardPipeline(ctx,z,specs,c.Mask,int64(len(expect)),c.WireBytes,1<<20,1<<20,wh,rh);must(e);if !bytes.Equal(raw,expect)||len(artifact)!=0{t.Fatal("stored logical output")};out,e:=ReplayExactHDF5StandardPipeline(ctx,raw,nil,specs,c.Mask,c.WireBytes,1<<20,1<<20,rh,wh);must(e);if !bytes.Equal(out,z){t.Fatal("original explicit scale stage",file)};if old{historical++}else{actual++;if !inputEquivalent{lossy++}}
  }
 }
 for _,q:=range p.Rows{run(q.File,"ZS4505_INPUT",q.FileSHA,q.Params,q.Chunks,false,q.InputEquivalent)}
 var hist struct{Rows []struct{File,FileSHA string;Datasets []struct{Filters []struct{ID uint16;Params []uint32};Chunks []chunk}}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4494/out/result.json");must(e);must(json.Unmarshal(b,&hist));for _,q:=range hist.Rows{for _,d:=range q.Datasets{if len(d.Filters)==1&&d.Filters[0].ID==6{run(q.File,"ZS4493_INPUT",q.FileSHA,d.Filters[0].Params,d.Chunks,true,false)}}}
 if actual!=144||historical!=8||lossy!=96{t.Fatal("inventory",actual,historical,lossy)}
 t.Logf("explicit integer scale exact stored bodies=%d historical=%d intentionally lossy input controls=%d",actual,historical,lossy)
}
