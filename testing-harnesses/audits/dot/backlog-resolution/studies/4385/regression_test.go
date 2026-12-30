package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBComplex4385(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{File,SourceSHA,WireSHA,CodeSHA,MissingSHA,ValueSHA string;WireOffset,WireBytes,Points,Missing,LengthRef,LengthInc,LastLength int64;Groups,RefBits,WidthRef,WidthBits,LengthBits,Mode,Order,Extra,Binary,Decimal int;Ref float64;Dummy []uint64;DescriptorBytes int64}
 var actual item;b,e:=os.ReadFile("/tmp/zs-resume/studies/4380/out/result.json");must(e);must(json.Unmarshal(b,&actual));actual.Mode=1
 fields:=0;var points,missing,wire int64
 check:=func(q item,dir string){
  src,e:=os.ReadFile(filepath.Join(dir,q.File));must(e);if sha256.Sum256(src)!=id(q.SourceSHA){t.Fatal("source")}
  z:=src[q.WireOffset:q.WireOffset+q.WireBytes];p:=GRIBComplexPacking{q.Points,q.Groups,q.RefBits,q.WidthRef,q.WidthBits,q.LengthBits,q.LengthRef,q.LengthInc,q.LastLength,q.Mode,q.Order,q.Extra,q.Binary,q.Decimal,q.Ref,9999}
  wh,ch,mh,vh:=id(q.WireSHA),id(q.CodeSHA),id(q.MissingSHA),id(q.ValueSHA)
  d,e:=DecodeExactGRIBComplex(ctx,z,p,wh,ch,mh,vh,q.WireBytes,q.Points*13,q.Groups);must(e);if int64(len(d.Codes))!=q.Points||len(d.Missing)!=len(d.Codes)||len(d.Values)!=len(d.Codes)||len(d.Recipe.Dummy)!=len(q.Dummy){t.Fatal("field shape",q.File)}
  for i,x:=range q.Dummy{if d.Recipe.Dummy[i]!=x{t.Fatal("original dummy",q.File)}}
  var m int64;for _,x:=range d.Missing{if x!=0{m++}};if m!=q.Missing{t.Fatal("missing semantics")}
  if int64(len(d.Recipe.Descriptor))!=q.DescriptorBytes+int64((q.Order+1)*q.Extra){t.Fatal("descriptor extent")}
  got,e:=EncodeExactGRIBComplex(ctx,d.Codes,d.Missing,d.Recipe,p,ch,mh,wh,q.WireBytes,q.WireBytes,q.Points*5,q.Groups);must(e);if !bytes.Equal(got,z){t.Fatal("wire",q.File)}
  if fields==0{
   if a,e:=DecodeExactGRIBComplex(ctx,z,p,wh,ch,mh,vh,q.WireBytes,q.Points*13-1,q.Groups);e==nil||a.Codes!=nil{t.Fatal("budget")}
   if a,e:=DecodeExactGRIBComplex(ctx,z,p,wh,ch,mh,vh,q.WireBytes,q.Points*13,q.Groups-1);e==nil||a.Codes!=nil{t.Fatal("group budget")}
   wrong:=wh;wrong[0]^=1;if a,e:=EncodeExactGRIBComplex(ctx,d.Codes,d.Missing,d.Recipe,p,ch,mh,wrong,q.WireBytes,q.WireBytes,q.Points*5,q.Groups);e==nil||a!=nil{t.Fatal("wrong wire proof")}
   if a,e:=EncodeExactGRIBComplex(ctx,d.Codes,d.Missing,d.Recipe,p,ch,mh,wh,q.WireBytes,q.WireBytes-1,q.Points*5,q.Groups);e==nil||a!=nil{t.Fatal("wire budget")}
   cx,stop:=context.WithCancel(ctx);stop();if a,e:=DecodeExactGRIBComplex(cx,z,p,wh,ch,mh,vh,q.WireBytes,q.Points*13,q.Groups);e==nil||a.Codes!=nil{t.Fatal("cancel")}
  }
  fields++;points+=q.Points;missing+=m;wire+=q.WireBytes
 }
 check(actual,os.Getenv("ZS4374_INPUT"))
 for _,i:=range []struct{n,env string}{{"4382","ZS4381_INPUT"},{"4384","ZS4383_INPUT"},{"4387","ZS4386_INPUT"},{"4392","ZS4391_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+i.n+"/out/result.json");must(e);var panel struct{Rows []item};must(json.Unmarshal(b,&panel));for _,q:=range panel.Rows{check(q,os.Getenv(i.env))}
 }
 if fields!=65||points!=5968567||missing!=3431512||wire!=464775{t.Fatal("inventory",fields,points,missing,wire)}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4403/out/result.json");must(e);var more struct{Rows []struct{PackingType string;item}};must(json.Unmarshal(b,&more))
 for _,q:=range more.Rows{if q.PackingType=="grid_simple"{continue};check(q.item,os.Getenv("ZS4402_INPUT"))}
 if fields!=86||points!=6542386||missing!=3431512||wire!=1123736{t.Fatal("exact-equivalent inventory",fields,points,missing,wire)}

 t.Logf("actual complex and spatial fields=%d points=%d missing=%d original wire bytes=%d",fields,points,missing,wire)
}
