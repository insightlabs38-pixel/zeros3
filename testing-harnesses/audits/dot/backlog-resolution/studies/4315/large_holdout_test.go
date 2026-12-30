package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeJPEGLSCustom4318(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Name,File,Raw,WireSHA,RawSHA string;Width,Height,Bits,Word,Near int;Preset []int}
 type ref struct{Name string;Shape,Preset []int;OpaqueNear bool;FFmpegDifferenceCount,PrefixBytes,SuffixBytes int}
 var producer struct{Rows []row};var refs []ref
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4317/out/result.json");must(e);must(json.Unmarshal(b,&producer));b,e=os.ReadFile("/tmp/zs-resume/studies/4318/out/result.json");must(e);must(json.Unmarshal(b,&refs))
 var positives,opaque,disagreement int
 for _,r:=range producer.Rows{
  if r.File==""{continue}
  var q ref;for _,v:=range refs{if v.Name==r.Name{q=v;break}};if q.Name==""{t.Fatal("missing reference")}
  z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4317_INPUT"),r.File));must(e);a,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4317_INPUT"),r.Raw));must(e)
  rawSHA,wireSHA:=sha256.Sum256(a),sha256.Sum256(z);if fmt.Sprintf("%x",rawSHA)!=r.RawSHA||fmt.Sprintf("%x",wireSHA)!=r.WireSHA{t.Fatal("source")}
  got,_,e:=DecodeExactJPEGLS(ctx,z,r.Width,r.Height,r.Word,rawSHA,int64(len(a)),int64(len(z)))
  if q.OpaqueNear||q.FFmpegDifferenceCount>0{
   if e==nil||got!=nil{t.Fatal("unqualified source admitted",r.Name)}
   if q.OpaqueNear{opaque++}else{disagreement++};continue
  }
  must(e);if string(got)!=string(a){t.Fatal(r.Name)}
  p:=JPEGLSExactRecipe{Width:r.Width,Height:r.Height,WordBytes:r.Word,Precision:r.Bits,Prefix:z[:q.PrefixBytes],Suffix:z[len(z)-q.SuffixBytes:]}
  if len(q.Preset)!=5{t.Fatal("preset")};copy(p.Preset[:],q.Preset)
  recovered,_,e:=EncodeExactJPEGLS(ctx,a,p,rawSHA,wireSHA,int64(len(a)),int64(len(z)));must(e);if string(recovered)!=string(z){t.Fatal(r.Name)};positives++
 }
 if positives!=3||opaque!=1||disagreement!=2{t.Fatal(positives,opaque,disagreement)}
 t.Logf("three exact custom full-precision presets, one legitimate near-lossless opaque, two non-full-max producer-disagreement sources refused")
}
