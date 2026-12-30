package main
import("context";"bytes";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeFITSPLIOEncode4366(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type tile struct{Offset,WireBytes,Count int64;Width int;WireSHA,DecodedSHA string}
 var mf []struct{File,SourceSHA string;Tiles []tile}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4268/out/result.json");must(e);must(json.Unmarshal(b,&mf))
 var controls []struct{File,SourceSHA string;tile}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4269/out/result.json");must(e);must(json.Unmarshal(b,&controls))
 n,pixels,wireBytes:=0,int64(0),int64(0)
 var sample []byte;var s tile
 check:=func(dir,file,hash string,ts []tile){b,e:=os.ReadFile(filepath.Join(dir,file));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=hash{t.Fatal("source SHA")}
  for _,q:=range ts{z:=b[q.Offset:q.Offset+q.WireBytes];if fmt.Sprintf("%x",sha256.Sum256(z))!=q.WireSHA{t.Fatal("wire")};h,e:=hex.DecodeString(q.DecodedSHA);must(e);var expected [32]byte;copy(expected[:],h)
   raw,e:=DecodeExactFITSPLIO(ctx,z,q.Width,q.Count,expected,q.Count*int64(q.Width),q.WireBytes);must(e);if int64(len(raw))!=q.Count*int64(q.Width)||sha256.Sum256(raw)!=expected{t.Fatal("raw")}
   wireSHA:=sha256.Sum256(z);legacy:=z[2]==0&&z[3]==0
   got,e:=EncodeExactFITSPLIO(ctx,raw,q.Width,legacy,expected,wireSHA,int64(len(raw)),q.WireBytes);must(e);if !bytes.Equal(got,z){t.Fatal("exact wire")}
   wrong:=wireSHA;wrong[0]^=1
   for _,v:=range []struct{l bool;h [32]byte;r,w int64}{{!legacy,wireSHA,int64(len(raw)),q.WireBytes},{legacy,wrong,int64(len(raw)),q.WireBytes},{legacy,wireSHA,int64(len(raw))-1,q.WireBytes},{legacy,wireSHA,int64(len(raw)),q.WireBytes-1}}{if a,e:=EncodeExactFITSPLIO(ctx,raw,q.Width,v.l,expected,v.h,v.r,v.w);e==nil||a!=nil{t.Fatal("accepted inconsistent output")}}
   n++;pixels+=q.Count;wireBytes+=q.WireBytes
   if sample==nil&&q.WireBytes<128{sample=append([]byte(nil),z...);s=q}
  }
 }
 for _,f:=range mf{check(os.Getenv("ZS4188_INPUT"),f.File,f.SourceSHA,f.Tiles)}
 for _,f:=range controls{check(os.Getenv("ZS4269_INPUT"),f.File,f.SourceSHA,[]tile{f.tile})}
 var legacy []struct{File,SourceSHA string;tile}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4280/out/result.json");must(e);must(json.Unmarshal(b,&legacy))
 for _,f:=range legacy{check(os.Getenv("ZS4280_INPUT"),f.File,f.SourceSHA,[]tile{f.tile})}
 if len(mf)!=6||len(controls)!=5||len(legacy)!=4||n!=603||pixels!=2374340{t.Fatal("actual inventory",n,pixels)}
 var crossed []struct{File,SourceSHA string;Tiles []tile}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4369/out/pmeta.json");must(e);must(json.Unmarshal(b,&crossed))
 for _,f:=range crossed{check(os.Getenv("ZS4369_INPUT"),f.File,f.SourceSHA,f.Tiles)}
 if len(crossed)!=6||n!=1297||pixels!=4621704||wireBytes!=4181774{t.Fatal("crossed actual inventory",n,pixels,wireBytes)}

 h,e:=hex.DecodeString(s.DecodedSHA);must(e);var expected [32]byte;copy(expected[:],h)
 bad:=func(w []byte,width int,count int64,d [32]byte,bytes,wire int64){if a,e:=DecodeExactFITSPLIO(ctx,w,width,count,d,bytes,wire);e==nil||a!=nil{t.Fatal("accepted invalid tile")}}
 for i:=0;i<len(sample);i++{bad(sample[:i],s.Width,s.Count,expected,s.Count*int64(s.Width),s.WireBytes)}
 for _,i:=range []int{0,2,4,6,8,10,12}{w:=append([]byte(nil),sample...);w[i]^=128;bad(w,s.Width,s.Count,expected,s.Count*int64(s.Width),s.WireBytes)}
 bad(append(append([]byte{},sample...),0,0),s.Width,s.Count,expected,s.Count*int64(s.Width),s.WireBytes+2)
 bad(sample,s.Width,s.Count,expected,s.Count*int64(s.Width)-1,s.WireBytes)
 bad(sample,s.Width,s.Count,expected,s.Count*int64(s.Width),s.WireBytes-1)
 wrong:=expected;wrong[0]^=1;bad(sample,s.Width,s.Count,wrong,s.Count*int64(s.Width),s.WireBytes)
 canceled,stop:=context.WithCancel(ctx);stop();if a,e:=DecodeExactFITSPLIO(canceled,sample,s.Width,s.Count,expected,s.Count*int64(s.Width),s.WireBytes);e==nil||a!=nil{t.Fatal("cancel")}
 t.Logf("actual PLIO files=%d producer controls=%d tiles=%d pixels=%d wireBytes=%d",len(mf),len(controls)+len(legacy),n,pixels,wireBytes)
}
