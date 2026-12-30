package main
import("bytes";"compress/gzip";"compress/zlib";"context";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing";"time")
func TestBacklogNativeFITSGzipRecipeReference4195(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Name,Algo,OutputSHA string;TileRows []struct{Offset,WireBytes,PixelCount int64;WireSHA,DecodedSHA string}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4186/out/result.json");must(e);must(json.Unmarshal(p,&rows))
 total,okCount,failed:=0,0,0;var wireTotal,recipeTotal,compressedTotal,sourceBytes,retainedRaw int64;start:=time.Now()
 for _,f:=range rows{
  if f.Algo!="GZIP_1"&&f.Algo!="GZIP_2"{continue}
  b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4186_FIXTURES"),f.Name));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.OutputSHA{t.Fatal("source",f.Name)}
  var recipes bytes.Buffer;var fileWire,fileRecipe,fileRaw int64;successful,rejected:=0,0;reasons:=map[string]int{}
  for _,q:=range f.TileRows{
   total++;wire:=b[q.Offset:q.Offset+q.WireBytes];h:=sha256.Sum256(wire);if fmt.Sprintf("%x",h)!=q.WireSHA{t.Fatal("wire")}
   gz,e:=gzip.NewReader(bytes.NewReader(wire));must(e);source,e:=io.ReadAll(gz);must(e);must(gz.Close());sourceBytes+=int64(len(source));wireTotal+=q.WireBytes;fileWire+=q.WireBytes
   sh:=sha256.Sum256(source);decl:=CompositeByteSource{Kind:"raw",Path:fmt.Sprintf("/tile-%x",sh),Size:int64(len(source)),SHA:sh}
   lim:=ExactGzipSourceLimits{WireBytes:1<<20,RecipeBytes:4<<20,SourceBytes:1<<20}
   recipe,e:=EncodeExactGzipSourceRecipe(ctx,bytes.NewReader(wire),int64(len(wire)),h,decl,lim)
   if e!=nil{failed++;rejected++;retainedRaw+=q.WireBytes;fileRaw+=q.WireBytes;reasons[e.Error()]++;continue}
   var r ExactGzipSourceRecipe;must(json.Unmarshal(recipe,&r));v:=ExactGzipSourceView{source:bytes.NewReader(source),recipe:r}
   var dst bytes.Buffer;n,e:=v.write(ctx,&dst);must(e);if n!=q.WireBytes||!bytes.Equal(dst.Bytes(),wire){t.Fatal("original byte replay",f.Name)}
   recipeTotal+=int64(len(recipe));fileRecipe+=int64(len(recipe));recipes.Write(recipe);successful++;okCount++
  }
  var packed bytes.Buffer;zw,e:=zlib.NewWriterLevel(&packed,3);must(e);_,e=zw.Write(recipes.Bytes());must(e);must(zw.Close());compressedTotal+=int64(packed.Len())
  t.Logf("file=%s codec=%s actualTiles=%d exact=%d held=%d originalWire=%d jsonRecipe=%d recipeZlib3=%d retainedRaw=%d reasons=%v",f.Name,f.Algo,len(f.TileRows),successful,rejected,fileWire,fileRecipe,packed.Len(),fileRaw,reasons)
 }
 if total!=4120||okCount+failed!=total||okCount==0{t.Fatal("coverage",total,okCount,failed)}
 t.Logf("native source recipe reference total=%d exact=%d held=%d originalWire=%d decodedRepresentation=%d jsonRecipe=%d recipeZlib3=%d retainedRaw=%d totalNS=%d",total,okCount,failed,wireTotal,sourceBytes,recipeTotal,compressedTotal,retainedRaw,time.Since(start).Nanoseconds())
}
