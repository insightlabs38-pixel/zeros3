package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"math";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBSimple4379(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{Offset,Points,Present,WireOffset,WireBytes int64;Width,Binary,Decimal,Unused int;Reference float64;WireSHA,IntegerSHA,PresentSHA string}
 var panel struct{Rows []struct{File,SHA string;Messages []item}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4378/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 n:=0;var pts,present,wireBytes int64
 check:=func(b []byte,q item){
  p:=GRIBSimplePacking{q.Present,q.Width,q.Unused,q.Binary,q.Decimal,q.Reference};z:=b[q.WireOffset:q.WireOffset+q.WireBytes];wh,ch,vh:=id(q.WireSHA),id(q.IntegerSHA),id(q.PresentSHA)
  d,e:=DecodeExactGRIBSimple(ctx,z,p,wh,ch,vh,q.WireBytes,q.Present*12);must(e);if int64(len(d.Codes))!=q.Present||len(d.Values)!=len(d.Codes){t.Fatal("count")}
  got,e:=EncodeExactGRIBSimple(ctx,d.Codes,p,ch,wh,q.Present*4,q.WireBytes);must(e);if !bytes.Equal(got,z){t.Fatal("wire")}
  inv,e:=RecoverExactGRIBSimpleCodes(ctx,d.Values,p,vh,ch,q.Present*8,q.Present*4);must(e);for i,x:=range inv{if x!=d.Codes[i]{t.Fatal("inverse code")}}
  replay,e:=EncodeExactGRIBSimple(ctx,inv,p,ch,wh,q.Present*4,q.WireBytes);must(e);if !bytes.Equal(replay,z){t.Fatal("inverse original wire")}

  if n<20&&q.WireBytes>0&&q.Present>0{
   wrong:=wh;wrong[0]^=1;if a,e:=DecodeExactGRIBSimple(ctx,z,p,wrong,ch,vh,q.WireBytes,q.Present*12);e==nil||a.Codes!=nil{t.Fatal("wrong digest")}
   if a,e:=DecodeExactGRIBSimple(ctx,z,p,wh,ch,vh,q.WireBytes,q.Present*12-1);e==nil||a.Codes!=nil{t.Fatal("output budget")}
   if a,e:=EncodeExactGRIBSimple(ctx,d.Codes,p,ch,wh,q.Present*4,q.WireBytes-1);e==nil||a!=nil{t.Fatal("wire budget")}
   bad:=p;bad.DecimalScale=32768;if a,e:=DecodeExactGRIBSimple(ctx,z,bad,wh,ch,vh,q.WireBytes,q.Present*12);e==nil||a.Codes!=nil{t.Fatal("decimal domain")}
   bad=p;bad.Count=math.MaxInt64;if a,e:=DecodeExactGRIBSimple(ctx,z,bad,wh,ch,vh,q.WireBytes,math.MaxInt64);e==nil||a.Codes!=nil{t.Fatal("overflow")}
  }
  n++;pts+=q.Points;present+=q.Present;wireBytes+=q.WireBytes
 }
 for _,f:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),f.File));must(e);if sha256.Sum256(b)!=id(f.SHA){t.Fatal("source")};for _,q:=range f.Messages{check(b,q)}}
 if n!=730||pts!=907946||present!=883364||wireBytes!=963764{t.Fatal("actual inventory",n,pts,present,wireBytes)}
 for _,p:=range []struct{study,env string}{{"4388","ZS4381_INPUT"},{"4390","ZS4389_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+p.study+"/out/result.json");must(e);var ext struct{Rows []struct{File,SourceSHA string;item}};must(json.Unmarshal(b,&ext))
  for _,q:=range ext.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(p.env),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("control source")};check(b,q.item)}
 }
 if n!=772||pts!=2117798||present!=2093216||wireBytes!=2752844{t.Fatal("expanded inventory",n,pts,present,wireBytes)}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4403/out/result.json");must(e);var more struct{Rows []struct{File,SourceSHA,PackingType,CodeSHA,ValueSHA string;Ref float64;item}};must(json.Unmarshal(b,&more))
 for _,q:=range more.Rows{if q.PackingType!="grid_simple"{continue};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4402_INPUT"),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("exact-equivalent source")};q.item.Reference=q.Ref;q.item.IntegerSHA=q.CodeSHA;q.item.PresentSHA=q.ValueSHA;q.item.Present=q.item.Points;check(b,q.item)}
 if n!=780||pts!=2311735||present!=2287153||wireBytes!=3102483{t.Fatal("exact-equivalent inventory",n,pts,present,wireBytes)}

 p:=GRIBSimplePacking{1,0,8,0,0,1};z:=[]byte{0x80};h:=sha256.Sum256(z);c:=sha256.Sum256([]byte{0,0,0,0});v:=sha256.Sum256([]byte{0x3f,0xf0,0,0,0,0,0,0})
 if a,e:=DecodeExactGRIBSimple(ctx,z,p,h,c,v,1,12);e==nil||a.Codes!=nil{t.Fatal("unused bits")}
 cx,cancel:=context.WithCancel(ctx);cancel();if a,e:=DecodeExactGRIBSimple(cx,z,p,h,c,v,1,12);e==nil||a.Codes!=nil{t.Fatal("cancel")}
 t.Logf("actual simple fields=%d physical wire bytes=%d exact present values=%d total points=%d",n,wireBytes,present,pts)
}
