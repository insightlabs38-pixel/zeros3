package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeFITSFloatGzip4192(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Name,Algo,OutputSHA string;Bitpix int;Control,RawExact bool;DifferentWords int;TileRows []struct{Offset,WireBytes,PixelCount int64;WireSHA,DecodedSHA string}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4191/out/result.json");must(e);must(json.Unmarshal(p,&rows));if len(rows)!=18{t.Fatal("actual inventory")}
 count,ordinary,controls:=0,0,0
 for _,f:=range rows{
  b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4191_FIXTURES"),f.Name));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.OutputSHA{t.Fatal("source",f.Name)}
  w:=-f.Bitpix/8;shuffle:=f.Algo=="GZIP_2"
  for _,q:=range f.TileRows{wire:=b[q.Offset:q.Offset+q.WireBytes];if fmt.Sprintf("%x",sha256.Sum256(wire))!=q.WireSHA{t.Fatal("wire")}
   h,e:=hex.DecodeString(q.DecodedSHA);must(e);var expected [32]byte;copy(expected[:],h)
   p,e:=DecodeExactFITSGzipTile(ctx,wire,w,q.PixelCount,shuffle,expected,q.PixelCount*int64(w));must(e);if sha256.Sum256(p)!=expected{t.Fatal("stored bits")}
   count++
  }
  if f.Control{
   if f.RawExact||f.DifferentWords!=80{t.Fatal("external producer special-bit classification")}
   controls++
  }else{if !f.RawExact{t.Fatal("actual finite stored bit preservation")};ordinary++}
 }
 if count!=866||ordinary!=14||controls!=4{t.Fatal("inventory")}
 t.Logf("actual and controlled float tiles=%d ordinary exact source files=%d controlled CFITSIO normalized bits files=%d (decoder preserves actual stored bits)",count,ordinary,controls)
}
