package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeGRIBBitmap4406(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var p struct{Rows []struct{File,BitmapSHA,MaskSHA string;BitmapOffset,BitmapBytes,Points,Present int64;Ranges []struct{Lo,Hi,PackedLo,PackedHi int64};Select []struct{Rank,Point int64}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4405/out/result.json");must(e);must(json.Unmarshal(b,&p))
 ranges,selects:=0,0;var points,present int64
 for _,q:=range p.Rows{
  b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),q.File));must(e);z:=b[q.BitmapOffset:q.BitmapOffset+q.BitmapBytes]
  for _,stride:=range []int64{64,256,512,1024,4096}{
   v,e:=OpenGRIBBitmapIndex(ctx,z,q.Points,id(q.BitmapSHA),stride,q.BitmapBytes,q.Points,q.Points/stride);must(e)
   if v.Points()!=q.Points||v.PresentCount()!=q.Present||int64(v.Checkpoints())!=(q.Points-1)/stride{t.Fatal("bitmap geometry")}
   mask:=make([]byte,int(q.Points));for i:=range mask{has,e:=v.Present(int64(i));must(e);if has{mask[i]=1}};if sha256.Sum256(mask)!=id(q.MaskSHA){t.Fatal("actual mask")}
   for _,r:=range q.Ranges{a,b,e:=v.PackedRange(r.Lo,r.Hi);must(e);if a!=r.PackedLo||b!=r.PackedHi{t.Fatal("packed range")};ranges++}
   for _,r:=range q.Select{i,e:=v.Select(r.Rank);must(e);if i!=r.Point{t.Fatal("rank select")};selects++}
   if _,e:=v.Select(q.Present);e==nil{t.Fatal("out-of-range select")};if _,e:=v.RankBefore(q.Points+1);e==nil{t.Fatal("out-of-range rank")}
  }
  points+=q.Points;present+=q.Present
 }
 if len(p.Rows)!=76||points!=36081||present!=11499||ranges!=4540||selects!=9750{t.Fatal("actual inventory",ranges,selects)}
 raw:=[]byte{0x81,0x00,0xff,0xf0};v,e:=OpenGRIBBitmapIndex(ctx,raw,28,sha256.Sum256(raw),8,4,28,3);must(e);if v.PresentCount()!=14{t.Fatal("cross-block test")};raw[0]=0;if has,e:=v.Present(0);e!=nil||!has{t.Fatal("immutable source")}
 // Repeated zero-population blocks and trailing unused-bit refusal.
 for _,q:=range []struct{b []byte;n int64}{{[]byte{0x80,1},9},{[]byte{0},9}}{if a,e:=OpenGRIBBitmapIndex(ctx,q.b,q.n,sha256.Sum256(q.b),8,2,32,4);e==nil||a!=nil{t.Fatal("bad bitmap")}}
 t.Logf("actual bitmap point range queries=%d select queries=%d across five strides; points=%d present=%d",ranges,selects,points,present)
}
