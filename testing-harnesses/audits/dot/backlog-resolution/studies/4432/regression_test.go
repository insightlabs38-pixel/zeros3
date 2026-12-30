package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeJPEG2000TileView4432(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var p struct{Rows []struct{File,SourceSHA string;Study int;WholeBytes int64;Views []struct{Tile int;Rect [4]int64;WireSHA string;WireBytes int64;Parts []string;SelectedPartBytes int64}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4431/out/result.json");must(e);must(json.Unmarshal(b,&p))
 dirs:=map[int]string{4425:"ZS4425_INPUT",4426:"ZS4426_INPUT",4428:"ZS4428_INPUT"}
 lim:=JPEG2000PhysicalLimits{SourceBytes:32<<20,HeaderBytes:4<<20,TilePartBytes:32<<20,ReadBytes:1<<20,VerifyBytes:32<<20,Tiles:65535,TileParts:20000,Markers:200000,Boxes:10000,Components:1000}
 n:=0;var wireBytes,selectedBytes int64
 for _,r:=range p.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(dirs[r.Study]),r.File));must(e);if sha256.Sum256(b)!=id(r.SourceSHA){t.Fatal("source")};v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(b),int64(len(b)),id(r.SourceSHA),lim);must(e)
  for _,q:=range r.Views{
   a,e:=v.TileCodestream(ctx,q.Tile,q.WireBytes);must(e);if int64(len(a.Bytes))!=q.WireBytes||sha256.Sum256(a.Bytes)!=id(q.WireSHA)||[4]int64{a.X,a.Y,a.Width,a.Height}!=q.Rect||len(a.SourcePartSHA)!=len(q.Parts){t.Fatal("derivative identity",r.File,q.Tile)}
   for j,h:=range q.Parts{if a.SourcePartSHA[j]!=id(h){t.Fatal("part source identity")}}
   // New codestream is itself exactly physically valid and single-tile.
   av,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(a.Bytes),int64(len(a.Bytes)),id(q.WireSHA),lim);must(e);_,_,d:=av.Directory();if d.Size.Grid!=[2]int64{1,1}||d.Size.Width!=a.Width||d.Size.Height!=a.Height{t.Fatal("single tile geometry")}
   if x,e:=v.TileCodestream(ctx,q.Tile,q.WireBytes-1);e==nil||x.Bytes!=nil{t.Fatal("output budget")}
   n++;wireBytes+=q.WireBytes;selectedBytes+=q.SelectedPartBytes
  }
  must(v.Close());if a,e:=v.TileCodestream(ctx,0,1<<20);e==nil||a.Bytes!=nil{t.Fatal("closed")}
 }
 if n!=409||wireBytes!=908585||len(p.Rows)!=19{t.Fatal("actual tile inventory",n,wireBytes)}
 t.Logf("actual tile derivative views=%d complete original-wire-derived bytes=%d selected original compressed parts=%d",n,wireBytes,selectedBytes)
}
