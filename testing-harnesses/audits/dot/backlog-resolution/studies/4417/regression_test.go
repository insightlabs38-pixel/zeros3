package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeAECProfile4417(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{File,SourceSHA,WireSHA,CodeSHA,Status string;Count,WireOffset,WireBytes int64;Width,Block,RSI,Flags int}
 n:=0;var points,wireBytes int64
 for _,a:=range []struct{study,env string}{{"4408","ZS4407_INPUT"},{"4412","ZS4412_INPUT"},{"4415","ZS4415_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+a.study+"/out/result.json");must(e);var panel struct{Rows []item};must(json.Unmarshal(b,&panel))
  for _,q:=range panel.Rows{
   if q.Status=="external refused"{continue};b,e:=os.ReadFile(filepath.Join(os.Getenv(a.env),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("source")};z:=b[q.WireOffset:q.WireOffset+q.WireBytes];p:=AECProfile{q.Count,q.Width,q.Block,q.RSI,q.Flags&1!=0,q.Flags&8!=0,q.Flags&16!=0};wh,ch:=id(q.WireSHA),id(q.CodeSHA)
   v,e:=DecodeExactAECProfile(ctx,z,p,wh,ch,q.WireBytes,q.Count*4);must(e);if int64(len(v))!=q.Count{t.Fatal("count")}
   out,e:=EncodeExactAECProfile(ctx,v,p,ch,wh,q.WireBytes,q.WireBytes,q.Count*4);must(e);if !bytes.Equal(out,z){t.Fatal("canonical wire",q.File,p)}
   if a.study!="4415"{v,e:=DecodeExactAECUnsignedPredict(ctx,z,AECUnsignedPredict{q.Count,q.Width,q.Block,q.RSI},wh,ch,q.WireBytes,q.Count*4);must(e);out,e:=EncodeExactAECUnsignedPredict(ctx,v,AECUnsignedPredict{q.Count,q.Width,q.Block,q.RSI},ch,wh,q.WireBytes,q.WireBytes,q.Count*4);must(e);if !bytes.Equal(out,z){t.Fatal("old API")}}
   n++;points+=q.Count;wireBytes+=q.WireBytes
  }
 }
 t.Logf("AEC profile original wire sources=%d exact logical samples=%d data bytes=%d",n,points,wireBytes)
 if n!=79||points!=422852{t.Fatal("inventory",n,points,wireBytes)}
}
