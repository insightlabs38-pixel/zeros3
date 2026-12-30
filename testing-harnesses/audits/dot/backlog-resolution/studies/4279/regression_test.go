package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeFITSHCompress4279(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type tile struct{Offset,WireBytes,Count int64;Width int;Shape []int;WireSHA,DecodedSHA string}
 var mf []struct{File,SourceSHA string;Tiles []tile}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4271/out/result.json");must(e);must(json.Unmarshal(b,&mf))
 var controls []struct{File,RawFile string;tile}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4275/out/result.json");must(e);must(json.Unmarshal(b,&controls))
 var count int;var pixels int64;var sample []byte;var s tile
 check:=func(z []byte,q tile){if fmt.Sprintf("%x",sha256.Sum256(z))!=q.WireSHA{t.Fatal("wire")};h,e:=hex.DecodeString(q.DecodedSHA);must(e);var d [32]byte;copy(d[:],h)
  a,e:=DecodeExactFITSHCompress(ctx,z,q.Width,q.Shape[0],q.Shape[1],d,q.Count*int64(q.Width),q.WireBytes,q.Count*18);must(e);if int64(len(a))!=q.Count*int64(q.Width)||sha256.Sum256(a)!=d{t.Fatal("raw output")}
  count++;pixels+=q.Count;if sample==nil&&len(z)>26&&len(z)<128{sample=append([]byte(nil),z...);s=q}
 }
 for _,f:=range mf{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4188_INPUT"),f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("full source")};for _,q:=range f.Tiles{check(b[q.Offset:q.Offset+q.WireBytes],q)}}
 for _,f:=range controls{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4275_INPUT"),f.File));must(e);raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4275_INPUT"),f.RawFile));must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!=f.DecodedSHA{t.Fatal("control source")};check(b,f.tile)}
 for _,extra:=range []struct{study,env string}{{"4277","ZS4277_INPUT"},{"4278","ZS4278_INPUT"}}{b,e:=os.ReadFile("/tmp/zs-resume/studies/"+extra.study+"/out/result.json");must(e);var f []struct{File string;tile};must(json.Unmarshal(b,&f));for _,q:=range f{z,e:=os.ReadFile(filepath.Join(os.Getenv(extra.env),q.File));must(e);check(z,q.tile)}}
 if count!=2071||pixels!=3137561{t.Fatal("inventory",count,pixels)}
 h,e:=hex.DecodeString(s.DecodedSHA);must(e);var d [32]byte;copy(d[:],h)
 bad:=func(z []byte,w,h int,sha [32]byte,maxBytes,maxWire,maxScratch int64){if a,e:=DecodeExactFITSHCompress(ctx,z,s.Width,w,h,sha,maxBytes,maxWire,maxScratch);e==nil||a!=nil{t.Fatal("accepted invalid source")}}
 for i:=0;i<len(sample);i++{bad(sample[:i],s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width),s.WireBytes,s.Count*18)}
 for _,i:=range []int{0,2,6,10,14,22,23,24}{b:=append([]byte(nil),sample...);b[i]^=128;bad(b,s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width),s.WireBytes,s.Count*18)}
 bad(append(append([]byte{},sample...),0),s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width),s.WireBytes+1,s.Count*18)
 bad(sample,s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width)-1,s.WireBytes,s.Count*18)
 bad(sample,s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width),s.WireBytes-1,s.Count*18)
 bad(sample,s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width),s.WireBytes,s.Count*18-1)
 wrong:=d;wrong[0]^=1;bad(sample,s.Shape[0],s.Shape[1],wrong,s.Count*int64(s.Width),s.WireBytes,s.Count*18)
 canceled,stop:=context.WithCancel(ctx);stop();if a,e:=DecodeExactFITSHCompress(canceled,sample,s.Width,s.Shape[0],s.Shape[1],d,s.Count*int64(s.Width),s.WireBytes,s.Count*18);e==nil||a!=nil{t.Fatal("cancel")}
 t.Logf("actual lossless HCOMPRESS files=%d independent producer controls=%d tiles=%d exact pixels=%d",len(mf),len(controls)+6,count,pixels)
}
