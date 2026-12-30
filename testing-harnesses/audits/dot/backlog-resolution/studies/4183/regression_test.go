package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing";"time")
func TestBacklogNativeFITSRice4183(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var count,pixels,wireBytes,rawBytes int64;start:=time.Now()
 for _,name:=range []string{"fixture-manifest.json","control-manifest.json"}{
  var rows []struct{Name,Wire,Decoded,WireSHA,DecodedSHA string;Width,Block int;Count int64}
  b,e:=os.ReadFile(filepath.Join("/tmp/zs-resume/studies/4182/out",name));must(e);must(json.Unmarshal(b,&rows))
  for _,q:=range rows{
   read:=func(p,h string)[]byte{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4182_FIXTURES"),p));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=h{t.Fatal("fixture",q.Name)};return b}
   wire,raw:=read(q.Wire,q.WireSHA),read(q.Decoded,q.DecodedSHA)
   p,e:=DecodeExactFITSRice(ctx,wire,q.Width,q.Block,q.Count,sha256.Sum256(raw),int64(len(raw)));must(e);if !bytes.Equal(p,raw){t.Fatal("decoded",q.Name)}
   p,e=EncodeExactFITSRice(ctx,raw,q.Width,q.Block,sha256.Sum256(wire),int64(len(wire)));must(e);if !bytes.Equal(p,wire){t.Fatal("original exact",q.Name)}
   if p,e:=DecodeExactFITSRice(ctx,wire,q.Width,q.Block,q.Count,[32]byte{1},int64(len(raw)));e==nil||p!=nil{t.Fatal("wrong source digest",q.Name)}
   if p,e:=EncodeExactFITSRice(ctx,raw,q.Width,q.Block,sha256.Sum256(wire),int64(len(wire)-1));e==nil||p!=nil{t.Fatal("wire budget",q.Name)}
   if p,e:=DecodeExactFITSRice(ctx,wire[:len(wire)-1],q.Width,q.Block,q.Count,sha256.Sum256(raw),int64(len(raw)));e==nil||p!=nil{t.Fatal("truncated",q.Name)}
   count++;pixels+=q.Count;wireBytes+=int64(len(wire));rawBytes+=int64(len(raw))
  }
 }
 if count!=826||pixels!=345092+22950{t.Fatal("inventory",count,pixels)}
 // Explicit cancellation, overlong pad and invalid split controls.
 c,cancel:=context.WithCancel(ctx);cancel();if _,e:=DecodeExactFITSRice(c,[]byte{0,0},1,32,1,[32]byte{1},1);e==nil{t.Fatal("cancel")}
 if _,e:=DecodeExactFITSRice(ctx,[]byte{0,0xe0},1,32,1,[32]byte{1},1);e==nil{t.Fatal("invalid wire")}
 t.Logf("actual+controlled official Rice count=%d pixels=%d compressed=%d originalRaw=%d exact original replay elapsedNS=%d",count,pixels,wireBytes,rawBytes,time.Since(start).Nanoseconds())
}
