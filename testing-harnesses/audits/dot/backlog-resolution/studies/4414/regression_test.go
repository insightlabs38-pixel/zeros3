package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeAEC4414(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{File,SourceSHA,WireSHA,CodeSHA string;Count,WireOffset,WireBytes int64;Width,Block,RSI int}
 n:=0;var samples,wireBytes int64
 for _,a:=range []struct{study,env string}{{"4408","ZS4407_INPUT"},{"4412","ZS4412_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+a.study+"/out/result.json");must(e);var panel struct{Rows []item};must(json.Unmarshal(b,&panel))
  for _,q:=range panel.Rows{
   b,e:=os.ReadFile(filepath.Join(os.Getenv(a.env),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("source")};z:=b[q.WireOffset:q.WireOffset+q.WireBytes];p:=AECUnsignedPredict{q.Count,q.Width,q.Block,q.RSI};wh,ch:=id(q.WireSHA),id(q.CodeSHA)
   v,e:=DecodeExactAECUnsignedPredict(ctx,z,p,wh,ch,q.WireBytes,q.Count*4);must(e);if int64(len(v))!=q.Count{t.Fatal("count")}
   out,e:=EncodeExactAECUnsignedPredict(ctx,v,p,ch,wh,q.WireBytes,q.WireBytes,q.Count*4);must(e);if !bytes.Equal(out,z){t.Fatal("canonical source wire",q.File)}
   if n==0{
    wrong:=wh;wrong[0]^=1;if a,e:=DecodeExactAECUnsignedPredict(ctx,z,p,wrong,ch,q.WireBytes,q.Count*4);e==nil||a!=nil{t.Fatal("source identity")}
    if a,e:=DecodeExactAECUnsignedPredict(ctx,z,p,wh,ch,q.WireBytes,q.Count*4-1);e==nil||a!=nil{t.Fatal("output budget")}
    if a,e:=EncodeExactAECUnsignedPredict(ctx,v,p,ch,wh,q.WireBytes,q.WireBytes-1,q.Count*4);e==nil||a!=nil{t.Fatal("encoded budget")}
    b:=append(append([]byte{},z...),0);if a,e:=DecodeExactAECUnsignedPredict(ctx,b,p,sha256.Sum256(b),ch,int64(len(b)),q.Count*4);e==nil||a!=nil{t.Fatal("extra byte")}
    b=append([]byte{},z[:len(z)-1]...);if a,e:=DecodeExactAECUnsignedPredict(ctx,b,p,sha256.Sum256(b),ch,int64(len(b)),q.Count*4);e==nil||a!=nil{t.Fatal("truncated")}
    cx,cancel:=context.WithCancel(ctx);cancel();if a,e:=DecodeExactAECUnsignedPredict(cx,z,p,wh,ch,q.WireBytes,q.Count*4);e==nil||a!=nil{t.Fatal("cancel")}
   }
   n++;samples+=q.Count;wireBytes+=q.WireBytes
  }
 }
 if n!=47||samples!=351588||wireBytes!=363510{t.Fatal("actual and external inventory",n,samples,wireBytes)}
 t.Logf("exact AEC original canonical wire sources=%d samples=%d wire bytes=%d",n,samples,wireBytes)
}
