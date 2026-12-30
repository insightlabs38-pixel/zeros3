package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeMiniSEED3SteimRecipe4335(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{File,Kind,SourceSHA,DerivedSHA,RawSHA,WireSHA,PayloadSHA,RecipeSHA string;Record,RecipeBytes,PayloadOffset,Samples,WireBytes,RawBytes,TailDiffs,NonzeroOpaqueWords int;Encoding uint8;FirstDifference int32}
 var standard struct{Rows []row};var derived []row;var physical struct{Rows []struct{File,SourceSHA string;Records []struct{PayloadOffset,PayloadBytes int}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4333/out/result.json");must(e);must(json.Unmarshal(b,&standard))
 b,e=os.ReadFile("/tmp/zs-resume/studies/4334/out/result.json");must(e);must(json.Unmarshal(b,&derived))
 b,e=os.ReadFile("/tmp/zs-resume/studies/4326/out/result.json");must(e);must(json.Unmarshal(b,&physical))
 identity:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var d [32]byte;copy(d[:],b);return d}
 for i:=range standard.Rows{r:=&standard.Rows[i];for _,f:=range physical.Rows{if f.File==r.File{r.SourceSHA=f.SourceSHA;r.PayloadOffset=f.Records[r.Record].PayloadOffset;if r.WireBytes!=f.Records[r.Record].PayloadBytes{t.Fatal("extent")};break}};if r.SourceSHA==""{t.Fatal("source link")}}
 count,wireTotal,recipeTotal,tail,opaque:=0,0,0,0,0
 for _,set:=range []struct{Rows []row;Base string;Derived bool}{{standard.Rows,os.Getenv("ZS4325_INPUT"),false},{derived,os.Getenv("ZS4334_INPUT"),true}}{
  for _,r:=range set.Rows{
   src,e:=os.ReadFile(filepath.Join(set.Base,r.File));must(e);s:=r.SourceSHA;w:=r.WireSHA
   if set.Derived{s=r.DerivedSHA;w=r.PayloadSHA}
   if sha256.Sum256(src)!=identity(s){t.Fatal("source")}
   wire:=src[r.PayloadOffset:r.PayloadOffset+r.WireBytes];wh,rh,ph:=identity(w),identity(r.RawSHA),identity(r.RecipeSHA)
   if sha256.Sum256(wire)!=wh{t.Fatal("wire")}
   raw,st,e:=DecodeMiniSEED3ExactSamples(ctx,wire,r.Encoding,uint32(r.Samples),rh,int64(r.Samples*4));must(e)
   if set.Derived&&(st.FirstDifference!=r.FirstDifference||st.AvailableDifferences!=int64(r.Samples+r.TailDiffs)){t.Fatal("control counters")}
   p,e:=BuildMiniSEED3ExactSteimRecipe(ctx,wire,raw,r.Encoding,uint32(r.Samples),rh,wh,int64(len(raw)),int64(len(wire)),int64(r.RecipeBytes));must(e)
   if len(p)!=r.RecipeBytes||sha256.Sum256(p)!=ph{t.Fatal("exact original recipe",r.File,r.Record,len(p),r.RecipeBytes)}
   got,e:=RebuildMiniSEED3ExactSteim(ctx,p,raw,rh,ph,wh,int64(len(raw)),int64(len(wire)),int64(len(p)));must(e);if string(got)!=string(wire){t.Fatal("wire identity")}
   if set.Derived&&r.Kind=="tail"&&r.Encoding==11{
    bad:=func(p,a []byte,rh,ph,wh [32]byte,maxRaw,maxWire,maxPlan int64){if v,e:=RebuildMiniSEED3ExactSteim(ctx,p,a,rh,ph,wh,maxRaw,maxWire,maxPlan);e==nil||v!=nil{t.Fatal("invalid accepted")}}
    bad(p,raw,rh,ph,wh,int64(len(raw)),int64(len(wire))-1,int64(len(p)));bad(p,raw,rh,ph,wh,int64(len(raw)),int64(len(wire)),int64(len(p))-1)
    z:=append([]byte(nil),p...);z[13]^=128;bad(z,raw,rh,sha256.Sum256(z),wh,int64(len(raw)),int64(len(wire)),int64(len(z)))
    wrong:=wh;wrong[0]^=1;bad(p,raw,rh,ph,wrong,int64(len(raw)),int64(len(wire)),int64(len(p)))
    a:=append([]byte(nil),raw...);a[0]^=1;bad(p,a,sha256.Sum256(a),ph,wh,int64(len(a)),int64(len(wire)),int64(len(p)))
    if got,e:=BuildMiniSEED3ExactSteimRecipe(ctx,wire,raw,r.Encoding,uint32(r.Samples),rh,wh,int64(len(raw)),int64(len(wire)),int64(len(p))-1);e==nil||got!=nil{t.Fatal("build budget")}
   }
   count++;wireTotal+=len(wire);recipeTotal+=len(p);tail+=r.TailDiffs;opaque+=r.NonzeroOpaqueWords
  }
 }
 if count!=138||wireTotal!=75904||recipeTotal!=23485||tail!=6||opaque!=2{t.Fatal(count,wireTotal,recipeTotal,tail,opaque)}
 t.Logf("138 exact original and derived Steim payloads wire=%d recipe=%d tail=%d opaque=%d",wireTotal,recipeTotal,tail,opaque);fmt.Sprint(count)
}
