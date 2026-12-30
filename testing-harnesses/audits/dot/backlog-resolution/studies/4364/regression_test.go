package main
import("bytes";"context";"crypto/sha256";"encoding/json";"encoding/hex";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeHCompressEncode4364(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type tile struct{Row int;Width int;Shape []int;Count,Offset,WireBytes int64;WireSHA,DecodedSHA string}
 type file struct{File,SourceSHA string;Width int;Tiles []tile}
 type proof struct{Row int;WireSHA,RecipeSHA,Recipe string;WireBytes,RecipeBytes int}
 var panel []file;var witness struct{Rows []struct{File string;Tiles []proof}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4271/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 b,e=os.ReadFile("/tmp/zs-resume/studies/4363/out/result.json");must(e);must(json.Unmarshal(b,&witness))
 recipes:=map[string]map[int]proof{};for _,f:=range witness.Rows{m:=map[int]proof{};for _,q:=range f.Tiles{m[q.Row]=q};recipes[f.File]=m}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 count,pixels,original,plans:=0,int64(0),0,0
 run:=func(name string,z []byte,q tile){
  if len(q.Shape)!=2||sha256.Sum256(z)!=id(q.WireSHA){t.Fatal("wire")}
  p,ok:=recipes[name][q.Row];if !ok||p.WireSHA!=q.WireSHA{t.Fatal("recipe source",name,q.Row)}
  recipe,e:=hex.DecodeString(p.Recipe);must(e);if len(recipe)!=p.RecipeBytes||sha256.Sum256(recipe)!=id(p.RecipeSHA){t.Fatal("recipe identity")}
  rh,wh:=id(q.DecodedSHA),id(q.WireSHA);raw,e:=DecodeExactFITSHCompress(ctx,z,q.Width,q.Shape[0],q.Shape[1],rh,q.Count*int64(q.Width),q.WireBytes,q.Count*18);must(e)
  got,e:=EncodeExactFITSHCompress(ctx,raw,recipe,q.Width,q.Shape[0],q.Shape[1],rh,wh,int64(len(raw)),int64(len(z)),q.Count*18+64);must(e)
  if !bytes.Equal(got,z){t.Fatal("original exact reconstruction",name,q.Row)}
  if name=="4275/byte-odd.bin"{
   bad:=func(r []byte,rh,wh [32]byte,rawMax,wireMax,scratch int64){if out,e:=EncodeExactFITSHCompress(ctx,raw,r,q.Width,q.Shape[0],q.Shape[1],rh,wh,rawMax,wireMax,scratch);e==nil||out!=nil{t.Fatal("invalid admitted")}}
   bad(recipe,rh,wh,int64(len(raw)),int64(len(z))-1,q.Count*18+64);bad(recipe,rh,wh,int64(len(raw)),int64(len(z)),q.Count*18+63)
   wrong:=wh;wrong[0]^=1;bad(recipe,rh,wrong,int64(len(raw)),int64(len(z)),q.Count*18+64)
   r:=append([]byte(nil),recipe...);r[0]=2;bad(r,rh,wh,int64(len(raw)),int64(len(z)),q.Count*18+64)
   bad(recipe[:len(recipe)-1],rh,wh,int64(len(raw)),int64(len(z)),q.Count*18+64)
  }
  count++;pixels+=q.Count;original+=len(z);plans+=len(recipe)
 }
 for _,f:=range panel{
  src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4188_INPUT"),f.File));must(e);if sha256.Sum256(src)!=id(f.SourceSHA){t.Fatal("source")}
  for _,q:=range f.Tiles{if q.Width==0{t.Fatal("width",f.File)};run(f.File,src[q.Offset:q.Offset+q.WireBytes],q)}
 }
 for _,study:=range []struct{n,env string}{{"4275","ZS4275_INPUT"},{"4277","ZS4277_INPUT"},{"4278","ZS4278_INPUT"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+study.n+"/out/result.json");must(e);var entries []struct{File string;tile};must(json.Unmarshal(b,&entries))
  for _,r:=range entries{z,e:=os.ReadFile(filepath.Join(os.Getenv(study.env),r.File));must(e);run(study.n+"/"+r.File,z,r.tile)}
 }
 if count!=2071||pixels!=3137561||original!=1699752||plans!=23828{t.Fatal(count,pixels,original,plans)}
 var crossed []file
 b,e=os.ReadFile("/tmp/zs-resume/studies/4369/out/hmeta.json");must(e);must(json.Unmarshal(b,&crossed))
 var crossedWitness struct{Rows []struct{File,Type string;Tiles []proof}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4371/out/result.json");must(e);must(json.Unmarshal(b,&crossedWitness))
 for _,f:=range crossedWitness.Rows{if f.Type!="HCOMPRESS_1"{continue};m:=map[int]proof{};for _,q:=range f.Tiles{m[q.Row]=q};recipes["crossed/"+f.File]=m}
 for _,f:=range crossed{src,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4369_INPUT"),f.File));must(e);if sha256.Sum256(src)!=id(f.SourceSHA){t.Fatal("crossed source")};for _,q:=range f.Tiles{run("crossed/"+f.File,src[q.Offset:q.Offset+q.WireBytes],q)}}
 if len(crossed)!=8||count!=3434||pixels!=6274885||original!=3357368||plans!=37792{t.Fatal("crossed inventory",count,pixels,original,plans)}

 t.Logf("3434 exact original lossless HCOMPRESS tiles; pixels=%d wire=%d compact mode recipes=%d",pixels,original,plans);fmt.Sprint(count)
}
