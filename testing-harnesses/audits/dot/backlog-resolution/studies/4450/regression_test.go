package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeSZIPRecipe4450(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var total,rawBytes,wireBytes,recipeBytes,legacy int64
 for _,arm:=range []struct{a,b,env string}{{"4443","4444","ZS4443_INPUT"},{"4446","4447","ZS4446_INPUT"}}{
 var ex struct{Rows []struct{File,FileSHA string;Params []int;Chunks []struct{Row,Col,Mask int;Offset,WireBytes,RawBytes int64;WireSHA,RawSHA string}}}
 var ref struct{Rows []struct{File string;Chunks []struct{Row,Col,Recipe int;Stored bool;Count int64;CodeSHA,WireSHA string;ExactRecipe [][]int}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/"+arm.a+"/out/result.json");must(e);must(json.Unmarshal(b,&ex));b,e=os.ReadFile("/tmp/zs-resume/studies/"+arm.b+"/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 for i,q:=range ex.Rows{r:=ref.Rows[i];if q.File!=r.File{t.Fatal("file")};b,e:=os.ReadFile(filepath.Join(os.Getenv(arm.env),q.File));must(e);if sha256.Sum256(b)!=id(q.FileSHA){t.Fatal("source")};for j,c:=range q.Chunks{rr:=r.Chunks[j];if c.Mask&1!=0{continue};z:=b[c.Offset:c.Offset+c.WireBytes];p:=HDF5SZIPProfile{q.Params[0],q.Params[1],q.Params[2],q.Params[3],c.RawBytes};wh,rh,ch:=id(c.WireSHA),id(c.RawSHA),id(rr.CodeSHA);budget:=int64(rr.Recipe)*3
   raw,recipe,e:=ExtractExactHDF5SZIPRecipe(ctx,z,p,wh,rh,ch,c.WireBytes,c.RawBytes,rr.Count*4,budget);must(e);if int64(len(recipe))!=budget||sha256.Sum256(raw)!=rh{t.Fatal("recipe count or raw")}
   if len(rr.ExactRecipe)>0{expect:=make([]byte,0,budget);for _,a:=range rr.ExactRecipe{expect=append(expect,byte(a[0]),byte(a[1]+1),byte(a[2]))};if !bytes.Equal(recipe,expect){t.Fatal("legacy mode identity")};legacy++}
   dh:=sha256.Sum256(recipe);out,e:=ReplayExactHDF5SZIPRecipe(ctx,raw,recipe,p,rh,ch,dh,wh,c.WireBytes,c.WireBytes,c.RawBytes,rr.Count*4,budget);must(e);if !bytes.Equal(out,z){t.Fatal("exact replay",q.File,j)}
   if total==0{if a,b,e:=ExtractExactHDF5SZIPRecipe(ctx,z,p,wh,rh,ch,c.WireBytes,c.RawBytes,rr.Count*4,budget-1);e==nil||a!=nil||b!=nil{t.Fatal("recipe extraction budget")};bad:=append([]byte(nil),recipe...);bad[0]=255;if a,e:=ReplayExactHDF5SZIPRecipe(ctx,raw,bad,p,rh,ch,sha256.Sum256(bad),wh,c.WireBytes,c.WireBytes,c.RawBytes,rr.Count*4,budget);e==nil||a!=nil{t.Fatal("invalid mode")};if a,e:=ReplayExactHDF5SZIPRecipe(ctx,raw,recipe,p,rh,ch,[32]byte{},wh,c.WireBytes,c.WireBytes,c.RawBytes,rr.Count*4,budget);e==nil||a!=nil{t.Fatal("recipe identity")}}
   total++;rawBytes+=c.RawBytes;wireBytes+=c.WireBytes;recipeBytes+=int64(len(recipe))
 }}
 }
 if total!=1156||legacy!=4{t.Fatal("inventory",total,legacy)}
 t.Logf("exact producer-mode replay chunks=%d historical=%d raw=%d original wire=%d uncompressed recipe=%d",total,legacy,rawBytes,wireBytes,recipeBytes)
}
