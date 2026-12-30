package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeJPEG2000GridView4434(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var p struct{Rows []struct{File,SourceSHA string;Study int;WholeBytes int64;Views []struct{Lo,Hi [2]int64;Rect [4]int64;WireSHA string;WireBytes int64;Parts []string;SelectedPartBytes int64}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4433/out/result.json");must(e);must(json.Unmarshal(b,&p));dirs:=map[int]string{4425:"ZS4425_INPUT",4426:"ZS4426_INPUT",4428:"ZS4428_INPUT"}
 lim:=JPEG2000PhysicalLimits{SourceBytes:32<<20,HeaderBytes:4<<20,TilePartBytes:32<<20,ReadBytes:1<<20,VerifyBytes:32<<20,Tiles:65535,TileParts:20000,Markers:200000,Boxes:10000,Components:1000}
 n:=0;var result,selected int64
 for _,r:=range p.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(dirs[r.Study]),r.File));must(e);if sha256.Sum256(b)!=id(r.SourceSHA){t.Fatal("source")};v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(b),int64(len(b)),id(r.SourceSHA),lim);must(e)
  for _,q:=range r.Views{a,e:=v.TileGridCodestream(ctx,q.Lo[0],q.Lo[1],q.Hi[0],q.Hi[1],q.WireBytes);must(e);if sha256.Sum256(a.Bytes)!=id(q.WireSHA)||int64(len(a.Bytes))!=q.WireBytes||[4]int64{a.X,a.Y,a.Width,a.Height}!=q.Rect||len(a.SourcePartSHA)!=len(q.Parts){t.Fatal("derived wire identity",r.File,q.Lo,q.Hi)}
   for j,h:=range q.Parts{if a.SourcePartSHA[j]!=id(h){t.Fatal("source part")}}
   child,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(a.Bytes),int64(len(a.Bytes)),id(q.WireSHA),lim);must(e);_,_,g:=child.Directory();if g.Size.Grid!=[2]int64{q.Hi[0]-q.Lo[0],q.Hi[1]-q.Lo[1]}||g.Size.Width!=a.Width||g.Size.Height!=a.Height{t.Fatal("derived geometry")}
   if q.Hi[0]-q.Lo[0]==1&&q.Hi[1]-q.Lo[1]==1{_,_,g:=v.Directory();x,e:=v.TileCodestream(ctx,int(q.Lo[1]*g.Size.Grid[0]+q.Lo[0]),q.WireBytes);must(e);if sha256.Sum256(x.Bytes)!=id(q.WireSHA){t.Fatal("old API")}}
   if x,e:=v.TileGridCodestream(ctx,q.Lo[0],q.Lo[1],q.Hi[0],q.Hi[1],q.WireBytes-1);e==nil||x.Bytes!=nil{t.Fatal("budget")}
   n++;result+=q.WireBytes;selected+=q.SelectedPartBytes
  }
  if a,e:=v.TileGridCodestream(ctx,0,0,0,1,1<<20);e==nil||a.Bytes!=nil{t.Fatal("empty rect")}
  must(v.Close())
 }
 t.Logf("actual derivative grids=%d result bytes=%d selected original part bytes=%d",n,result,selected)
 if len(p.Rows)!=19||n!=152||result!=3139854||selected!=3123470{t.Fatal("inventory",n)}
}
