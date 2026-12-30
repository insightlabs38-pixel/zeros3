package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeJPEG2000ReducedImage4440(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var panel struct{Rows []struct{File,SourceSHA string;Study int;OriginalCodestreamBytes int64;Views []struct{Reduce,Retained,Omitted int;WireBytes,SourceRead int64;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4439/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 lim:=JPEG2000PhysicalLimits{SourceBytes:32<<20,HeaderBytes:4<<20,TilePartBytes:32<<20,ReadBytes:1<<20,VerifyBytes:32<<20,Tiles:65535,TileParts:20000,Markers:200000,Boxes:10000,Components:1000}
 n:=0;var original,result,sourceRead int64
 for _,r:=range panel.Rows{env:="ZS4426_INPUT";if r.Study==4428{env="ZS4428_INPUT"};raw,e:=os.ReadFile(filepath.Join(os.Getenv(env),r.File));must(e);if sha256.Sum256(raw)!=id(r.SourceSHA){t.Fatal("source")};v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(raw),int64(len(raw)),id(r.SourceSHA),lim);must(e);_,_,s:=v.Directory()
  dirs:=make([]*JPEG2000PacketDirectory,len(s.Parts));for i,p:=range s.Parts{d,e:=v.PacketDirectory(ctx,i,100,p.BodyBytes);must(e);dirs[len(dirs)-1-i]=d} // order deliberately reversed
  for _,w:=range r.Views{a,e:=v.ReducedImage(ctx,dirs,w.Reduce,w.WireBytes,w.SourceRead);must(e);if int64(len(a.Bytes))!=w.WireBytes||sha256.Sum256(a.Bytes)!=id(w.WireSHA)||a.Retained!=w.Retained||a.Omitted!=w.Omitted||a.VerifiedSourceBytes!=w.SourceRead{t.Fatal("whole derivative identity",r.File,w.Reduce)}
   child,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(a.Bytes),int64(len(a.Bytes)),id(w.WireSHA),lim);must(e);_,_,g:=child.Directory();if g.Size.Width!=s.Size.Width||g.Size.Height!=s.Size.Height||len(g.Parts)!=len(s.Parts){t.Fatal("derived geometry")}
   if a,e:=v.ReducedImage(ctx,dirs,w.Reduce,w.WireBytes,w.SourceRead-1);e==nil||a.Bytes!=nil{t.Fatal("read budget")}
   n++;original+=r.OriginalCodestreamBytes;result+=w.WireBytes;sourceRead+=w.SourceRead
  }
  if len(dirs)>1{dup:=append([]*JPEG2000PacketDirectory(nil),dirs...);dup[0]=dup[1];if a,e:=v.ReducedImage(ctx,dup,1,1<<20,1<<20);e==nil||a.Bytes!=nil{t.Fatal("duplicate directory")}}
  must(v.Close())
 }
 if n!=30||original!=1387392||result!=286217||sourceRead!=275141{t.Fatal("inventory",n,original,result,sourceRead)}
 t.Logf("actual whole previews=%d original bytes=%d preview bytes=%d verified selective bytes=%d",n,original,result,sourceRead)
}
