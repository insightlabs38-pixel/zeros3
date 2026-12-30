package main
import("crypto/sha256";"context";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBPNG4420(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var r [32]byte;copy(r[:],b);return r}
 type item struct{File,SourceSHA,WireSHA,CodeSHA,ValueSHA,RawSHA,FilteredSHA string;Count,WireOffset,WireBytes int64;Width,Binary,Decimal,ImageWidth,ImageHeight,Depth,Color int;Ref float64;Filters []int}
 n:=0;var points,wireBytes int64
 for _,a:=range []struct{study,env string}{{"4418","ZS4407_INPUT"},{"4422","ZS4421_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+a.study+"/out/result.json");must(e);var panel struct{Rows []item};must(json.Unmarshal(b,&panel))
  for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(a.env),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("source")};z:=b[q.WireOffset:q.WireOffset+q.WireBytes];p:=GRIBPNGParams{q.Count,q.Width,q.Binary,q.Decimal,q.Ref};wh,ch,vh,rh,fh:=id(q.WireSHA),id(q.CodeSHA),id(q.ValueSHA),id(q.RawSHA),id(q.FilteredSHA)
   out,e:=DecodeExactGRIBPNG(ctx,z,p,wh,ch,vh,rh,fh,q.WireBytes,q.Count*12+int64(q.ImageHeight),8<<20);must(e);if len(out.Codes)!=int(q.Count)||out.ImageWidth!=q.ImageWidth||out.ImageHeight!=q.ImageHeight||out.Depth!=q.Depth||out.Color!=q.Color||len(out.Filters)!=len(q.Filters){t.Fatal("exact image geometry")}
   for i,x:=range out.Filters{if int(x)!=q.Filters[i]{t.Fatal("original row filters")}}
   if n==0{
    wrong:=wh;wrong[0]^=1;if a,e:=DecodeExactGRIBPNG(ctx,z,p,wrong,ch,vh,rh,fh,q.WireBytes,q.Count*12+int64(q.ImageHeight),8<<20);e==nil||a.Codes!=nil{t.Fatal("wire digest")}
    if a,e:=DecodeExactGRIBPNG(ctx,z,p,wh,ch,vh,rh,fh,q.WireBytes,q.Count*12-1,8<<20);e==nil||a.Codes!=nil{t.Fatal("output budget")}
    if a,e:=DecodeExactGRIBPNG(ctx,z,p,wh,ch,vh,rh,fh,q.WireBytes,q.Count*12+int64(q.ImageHeight),1);e==nil||a.Codes!=nil{t.Fatal("scratch budget")}
    b:=append([]byte(nil),z...);b[len(b)-1]^=1;if a,e:=DecodeExactGRIBPNG(ctx,b,p,sha256.Sum256(b),ch,vh,rh,fh,int64(len(b)),q.Count*12+int64(q.ImageHeight),8<<20);e==nil||a.Codes!=nil{t.Fatal("CRC")}
    b=append(append([]byte{},z...),0);if a,e:=DecodeExactGRIBPNG(ctx,b,p,sha256.Sum256(b),ch,vh,rh,fh,int64(len(b)),q.Count*12+int64(q.ImageHeight),8<<20);e==nil||a.Codes!=nil{t.Fatal("tail")}
    cx,cancel:=context.WithCancel(ctx);cancel();if a,e:=DecodeExactGRIBPNG(cx,z,p,wh,ch,vh,rh,fh,q.WireBytes,q.Count*12+int64(q.ImageHeight),8<<20);e==nil||a.Codes!=nil{t.Fatal("cancel")}
   }
   n++;points+=q.Count;wireBytes+=q.WireBytes
  }
 }
 if n!=13||points!=203849||wireBytes!=229782{t.Fatal("actual/control inventory",n,points,wireBytes)}
 t.Logf("PNG source/control exact fields=%d raw integer values=%d original PNG bytes=%d",n,points,wireBytes)
}
