package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeJPEG2000ReducedTile4438(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var p struct{Rows []struct{File,SourceSHA string;Study int;Tiles []struct{Tile int;Resolutions []int;FullBytes int64;Views []struct{Reduce,Retained int;PacketBytes,WireBytes int64;WireSHA,NormalizedWireSHA string}}};Held []struct{File string;Tile int}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4437/out/result.json");must(e);must(json.Unmarshal(b,&p))
 lim:=JPEG2000PhysicalLimits{SourceBytes:32<<20,HeaderBytes:4<<20,TilePartBytes:32<<20,ReadBytes:1<<20,VerifyBytes:32<<20,Tiles:65535,TileParts:20000,Markers:200000,Boxes:10000,Components:1000}
 n:=0;var derived,full,read int64
 for _,r:=range p.Rows{
  env:="ZS4426_INPUT";if r.Study==4428{env="ZS4428_INPUT"};raw,e:=os.ReadFile(filepath.Join(os.Getenv(env),r.File));must(e);if sha256.Sum256(raw)!=id(r.SourceSHA){t.Fatal("source")};v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(raw),int64(len(raw)),id(r.SourceSHA),lim);must(e);_,_,s:=v.Directory()
  for _,t0:=range r.Tiles{pi:=-1;for i,p0:=range s.Parts{if p0.Tile==t0.Tile{pi=i;break}};if pi<0{t.Fatal("tile part")};part:=s.Parts[pi];pd,e:=v.PacketDirectory(ctx,pi,100,part.BodyBytes);must(e);if len(pd.Packets())!=len(t0.Resolutions){t.Fatal("packet mapping")}
   for _,w:=range t0.Views{
    sourceBytes:=s.Parts[0].Offset-s.Offset+part.HeaderBytes+w.PacketBytes
    for _,normalize:=range []bool{false,true}{d,e:=pd.ReducedTile(ctx,w.Reduce,normalize,w.WireBytes,sourceBytes);must(e);want:=w.WireSHA;if normalize{want=w.NormalizedWireSHA};if int64(len(d.Bytes))!=w.WireBytes||sha256.Sum256(d.Bytes)!=id(want)||d.Retained!=w.Retained||d.VerifiedSourceBytes!=sourceBytes||d.Normalized!=normalize{t.Fatal("preview derivative",r.File,t0.Tile,w.Reduce,normalize,d.Retained,d.VerifiedSourceBytes)}
     child,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(d.Bytes),int64(len(d.Bytes)),id(want),lim);must(e);_,_,j:=child.Directory();if j.Size.Grid!=[2]int64{1,1}{t.Fatal("preview geometry")}
    }
    if a,e:=pd.ReducedTile(ctx,w.Reduce,true,w.WireBytes,sourceBytes-1);e==nil||a.Bytes!=nil{t.Fatal("source read budget")}
    n++;derived+=w.WireBytes;full+=t0.FullBytes;read+=sourceBytes
   }
  }
  for _,h:=range p.Held{if h.File!=r.File{continue};for i,q:=range s.Parts{if q.Tile!=h.Tile{continue};d,e:=v.PacketDirectory(ctx,i,100,q.BodyBytes);must(e);if a,e:=d.ReducedTile(ctx,1,true,1<<20,1<<20);e==nil||a.Bytes!=nil{t.Fatal("unaligned phase")};break}}
 }
 if n!=117||len(p.Held)!=21||derived!=59862||full!=250815{t.Fatal("inventory",n,len(p.Held),derived,full)}
 t.Logf("actual reduced tile derivatives=%d original tile bytes=%d preview bytes=%d verified source read=%d held phases=%d",n,full,derived,read,len(p.Held))
}
