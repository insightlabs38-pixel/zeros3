package main
import("context";"crypto/sha256";"encoding/json";"encoding/hex";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeDICOMRLERecipe4324(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type frame struct{Frame,WireOffset,WireBytes,RawBytes int;WireSHA,RawSHA string}
 type fixture struct{File,SourceSHA string;Rows,Cols,Samples,Width int;Frames []frame;Dir string}
 type ref struct{File string;Frame int;RecipeSHA string;RecipeBytes int}
 var files []fixture;var proofs struct{Rows []ref}
 for _,p:=range []struct{f,d string}{{"4300",filepath.Join(os.Getenv("ZS4296_INPUT"),"vendor/pydicom/data/test_files")},{"4301",os.Getenv("ZS4301_INPUT")}}{b,e:=os.ReadFile("/tmp/zs-resume/studies/"+p.f+"/out/result.json");must(e);var v []fixture;must(json.Unmarshal(b,&v));for i:=range v{v[i].Dir=p.d};files=append(files,v...)}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4323/out/result.json");must(e);must(json.Unmarshal(b,&proofs))
 n,rawTotal,wireTotal,planTotal:=0,0,0,0
 for _,f:=range files{
  src,e:=os.ReadFile(filepath.Join(f.Dir,f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(src))!=f.SourceSHA{t.Fatal("source")}
  for _,g:=range f.Frames{
   q:=proofs.Rows[n];if q.File!=f.File||q.Frame!=g.Frame{t.Fatal("reference order")}
   wire:=src[g.WireOffset:g.WireOffset+g.WireBytes];wh:=sha256.Sum256(wire)
   if fmt.Sprintf("%x",wh)!=g.WireSHA{t.Fatal("wire")}
   // Recover the independently known stored raw digest from the external proof.
   var rh [32]byte;hx,e:=hex.DecodeString(g.RawSHA);must(e);if len(hx)!=32{t.Fatal("raw digest")};copy(rh[:],hx)
   raw,_,e:=DecodeExactDICOMRLE(ctx,wire,f.Rows,f.Cols,f.Samples,f.Width,rh,int64(g.RawBytes),int64(g.WireBytes));must(e)
   plan,e:=BuildExactDICOMRLERecipe(ctx,wire,raw,f.Rows,f.Cols,f.Samples,f.Width,rh,wh,int64(len(raw)),int64(len(wire)),int64(q.RecipeBytes));must(e)
   ph:=sha256.Sum256(plan);if len(plan)!=q.RecipeBytes||fmt.Sprintf("%x",ph)!=q.RecipeSHA{t.Fatal("recipe bytes",f.File,g.Frame)}
   got,e:=RebuildExactDICOMRLE(ctx,plan,raw,f.Rows,f.Cols,f.Samples,f.Width,rh,ph,wh,int64(len(raw)),int64(len(wire)),int64(len(plan)));must(e)
   if string(got)!=string(wire){t.Fatal("original encoded identity")}
   if f.File=="rle-controlled.dcm"&&g.Frame==0{
    bad:=func(p,a []byte,rh,ph,wh [32]byte,maxRaw,maxWire,maxPlan int64){if v,e:=RebuildExactDICOMRLE(ctx,p,a,f.Rows,f.Cols,f.Samples,f.Width,rh,ph,wh,maxRaw,maxWire,maxPlan);e==nil||v!=nil{t.Fatal("invalid accepted")}}
    bad(plan,raw,rh,ph,wh,int64(len(raw)),int64(len(wire))-1,int64(len(plan)))
    bad(plan,raw,rh,ph,wh,int64(len(raw)),int64(len(wire)),int64(len(plan))-1)
    z:=append([]byte(nil),plan...);z[64]^=128;bad(z,raw,rh,sha256.Sum256(z),wh,int64(len(raw)),int64(len(wire)),int64(len(z)))
    wrong:=wh;wrong[0]^=1;bad(plan,raw,rh,ph,wrong,int64(len(raw)),int64(len(wire)),int64(len(plan)))
    a:=append([]byte(nil),raw...);a[0]^=1;bad(plan,a,sha256.Sum256(a),ph,wh,int64(len(a)),int64(len(wire)),int64(len(plan)))
    if v,e:=BuildExactDICOMRLERecipe(ctx,wire,raw,f.Rows,f.Cols,f.Samples,f.Width,rh,wh,int64(len(raw)),int64(len(wire)),int64(len(plan))-1);e==nil||v!=nil{t.Fatal("build budget")}
    c,stop:=context.WithCancel(ctx);stop();if v,e:=RebuildExactDICOMRLE(c,plan,raw,f.Rows,f.Cols,f.Samples,f.Width,rh,ph,wh,int64(len(raw)),int64(len(wire)),int64(len(plan)));e==nil||v!=nil{t.Fatal("cancel")}
   }
   n++;rawTotal+=len(raw);wireTotal+=len(wire);planTotal+=len(plan)
  }
 }
 if n!=29||rawTotal!=644628||wireTotal!=24728||planTotal!=10476{t.Fatal(n,rawTotal,wireTotal,planTotal)}
 t.Logf("29 actual RLE frames exact raw=%d original=%d retained recipe=%d",rawTotal,wireTotal,planTotal)
}
