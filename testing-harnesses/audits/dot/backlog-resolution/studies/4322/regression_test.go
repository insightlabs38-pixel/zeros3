package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeJPEGLSDefaults4322(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{File,RawFile,RawSHA,WireSHA string;Width,Height,RawBytes,WireBytes int;CharlsExact,FfmpegExact bool}
 type ref struct{File string;Shape,EncodedPreset,NormalizedPreset []int;PrefixBytes,SuffixBytes int}
 var rows []row;var refs []ref
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4320/out/result.json");must(e);must(json.Unmarshal(b,&rows));b,e=os.ReadFile("/tmp/zs-resume/studies/4321/out/result.json");must(e);must(json.Unmarshal(b,&refs))
 if len(rows)!=27||len(refs)!=27{t.Fatal("inventory")};rawTotal,wireTotal:=0,0
 for i,r:=range rows{
  q:=refs[i];if q.File!=r.File||!r.CharlsExact||!r.FfmpegExact||len(q.EncodedPreset)!=5{t.Fatal("reference")}
  raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4311_INPUT"),r.RawFile));must(e);z,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4320_INPUT"),r.File));must(e)
  rh,wh:=sha256.Sum256(raw),sha256.Sum256(z);if fmt.Sprintf("%x",rh)!=r.RawSHA||fmt.Sprintf("%x",wh)!=r.WireSHA{t.Fatal("source")}
  var p [5]int;copy(p[:],q.EncodedPreset)
  mx,a,b,c,reset,ok:=jpegLSExactPreset(q.Shape[2],p);if !ok||[5]int{mx,a,b,c,reset}!=([5]int{q.NormalizedPreset[0],q.NormalizedPreset[1],q.NormalizedPreset[2],q.NormalizedPreset[3],q.NormalizedPreset[4]}){t.Fatal("default semantics")}
  got,_,e:=DecodeExactJPEGLS(ctx,z,r.Width,r.Height,2,rh,int64(len(raw)),int64(len(z)));must(e);if !bytes.Equal(got,raw){t.Fatal("raw")}
  rcp:=JPEGLSExactRecipe{Width:r.Width,Height:r.Height,WordBytes:2,Precision:q.Shape[2],Preset:p,Prefix:z[:q.PrefixBytes],Suffix:z[len(z)-q.SuffixBytes:]}
  rebuilt,_,e:=EncodeExactJPEGLS(ctx,raw,rcp,rh,wh,int64(len(raw)),int64(len(z)));must(e);if !bytes.Equal(rebuilt,z){t.Fatal("original default-valued envelope")}
  rawTotal+=len(raw);wireTotal+=len(z)
 }
 if rawTotal!=226980||wireTotal!=154179{t.Fatal(rawTotal,wireTotal)}
 for _,p:=range [][5]int{{65535,3,2,8,64},{65535,1,2,3,2},{255,2,3,4,256},{65536,0,0,0,0}}{if _,_,_,_,_,ok:=jpegLSExactPreset(16,p);ok{t.Fatal("invalid explicit preset",p)}}
 t.Logf("27 actual two-decoder-valid LSE zero-default variants exact raw=%d wire=%d",rawTotal,wireTotal)
}
