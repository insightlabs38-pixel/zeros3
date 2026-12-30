package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing";"time")
func TestBacklogNativeFITSGzipTile4187(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Name,Algo,OutputSHA string;Bitpix int;TileRows []struct{Offset,WireBytes,PixelCount int64;WireSHA,DecodedSHA string}}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4186/out/result.json");must(e);must(json.Unmarshal(p,&rows))
 count:=0;var dataBytes,wireBytes int64;start:=time.Now()
 for _,f:=range rows{
  if f.Algo!="GZIP_1"&&f.Algo!="GZIP_2"{continue};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4186_FIXTURES"),f.Name));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.OutputSHA{t.Fatal("actual source",f.Name)}
  width:=f.Bitpix/8;shuffled:=f.Algo=="GZIP_2"
  for i,q:=range f.TileRows{
   wire:=b[q.Offset:q.Offset+q.WireBytes];if fmt.Sprintf("%x",sha256.Sum256(wire))!=q.WireSHA{t.Fatal("wire",f.Name,i)}
   d,e:=hex.DecodeString(q.DecodedSHA);must(e);var h [32]byte;copy(h[:],d)
   size:=q.PixelCount*int64(width);p,e:=DecodeExactFITSGzipTile(ctx,wire,width,q.PixelCount,shuffled,h,size);must(e);if int64(len(p))!=size||sha256.Sum256(p)!=h{t.Fatal("exact tile",f.Name,i)}
   if i==0||i==len(f.TileRows)-1{
    for _,bad:=range [][]byte{wire[:len(wire)-1],append(append([]byte{},wire...),0)}{if v,e:=DecodeExactFITSGzipTile(ctx,bad,width,q.PixelCount,shuffled,h,size);e==nil||v!=nil{t.Fatal("invalid gzip")}}
    if v,e:=DecodeExactFITSGzipTile(ctx,wire,width,q.PixelCount,shuffled,[32]byte{1},size);e==nil||v!=nil{t.Fatal("wrong expected hash")}
    if v,e:=DecodeExactFITSGzipTile(ctx,wire,width,q.PixelCount,shuffled,h,size-1);e==nil||v!=nil{t.Fatal("size budget")}
   }
   count++;dataBytes+=size;wireBytes+=q.WireBytes
  }
 }
 if count!=4120||dataBytes!=2*7530280{t.Fatal("inventory",count,dataBytes)}
 t.Logf("actual external GZIP_1/2 tiles=%d decoded=%d compressed=%d elapsedNS=%d",count,dataBytes,wireBytes,time.Since(start).Nanoseconds())
}
