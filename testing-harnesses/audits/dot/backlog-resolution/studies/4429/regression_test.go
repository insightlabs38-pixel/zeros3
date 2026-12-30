package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"reflect";"testing")
func TestBacklogNativeJPEG2000Physical4429(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type marker struct{Marker int;Offset,Length int64;SHA string}
 type box struct{Type string;Offset,Header,Length int64;SHA,BodySHA string}
 type part struct{Tile,Part,Total int;Offset,Length,HeaderBytes,BodyOffset,BodyBytes,Psot int64;SHA,HeaderSHA,BodySHA string;Markers []marker}
 type stream struct{Offset,Length int64;SHA,MainSHA string;Size JPEG2000Geometry;Coding JPEG2000Coding;Main []marker;Parts []part}
 type row struct{File,SourceSHA string;Study int;Bytes int64;Boxes,HeaderBoxes []box;Stream stream}
 var full []row;var held []struct{File,SourceSHA string;Study int;Bytes int64}
 for _,n:=range []string{"4427","4430"}{b,e:=os.ReadFile("/tmp/zs-resume/studies/"+n+"/out/result.json");must(e);var x struct{Rows []row;Held []struct{File,SourceSHA string;Study int;Bytes int64}};must(json.Unmarshal(b,&x));full=append(full,x.Rows...);held=append(held,x.Held...)}
 dirs:=map[int]string{4424:"ZS4424_INPUT",4425:"ZS4425_INPUT",4426:"ZS4426_INPUT",4428:"ZS4428_INPUT"}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,q:=range full{b,e:=os.ReadFile(filepath.Join(os.Getenv(dirs[q.Study]),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("source")};data[q.File]=b;must(w.Apply(&FileTreeOp{Op:"put",Path:"/"+q.File,Data:b}))}
 root,e:=w.Commit();must(e);must(w.Close())
 lim:=JPEG2000PhysicalLimits{SourceBytes:32<<20,HeaderBytes:4<<20,TilePartBytes:32<<20,ReadBytes:1<<20,VerifyBytes:32<<20,Tiles:65535,TileParts:20000,Markers:200000,Boxes:10000,Components:1000}
 compareBoxes:=func(g []JPEG2000Box,w []box){if len(g)!=len(w){t.Fatal("box count")};for i,a:=range g{b:=w[i];if a.Type!=b.Type||a.Offset!=b.Offset||a.Header!=b.Header||a.Length!=b.Length||a.SHA!=id(b.SHA)||a.BodySHA!=id(b.BodySHA){t.Fatal("box identity",a,b)}}}
 compareMarkers:=func(g []JPEG2000Marker,w []marker){if len(g)!=len(w){t.Fatal("marker count")};for i,a:=range g{b:=w[i];if a.Marker!=b.Marker||a.Offset!=b.Offset||a.Length!=b.Length||a.SHA!=id(b.SHA){t.Fatal("marker identity")}}}
 parts,boxed:=0,0;var selected,wireBytes int64
 for _,q:=range full{
  b:=data[q.File];v,e:=s.FileTreeOpenJPEG2000Physical(ctx,root.Tree,root.Gen,"/"+q.File,root.Commitment(),id(q.SourceSHA),q.Bytes,lim);must(e);boxes,headers,g:=v.Directory();compareBoxes(boxes,q.Boxes);compareBoxes(headers,q.HeaderBoxes);if len(boxes)>0{boxed++};z:=q.Stream
  if g.Offset!=z.Offset||g.Length!=z.Length||g.SHA!=id(z.SHA)||g.MainSHA!=id(z.MainSHA)||!reflect.DeepEqual(g.Size,z.Size)||g.Coding!=z.Coding||len(g.Parts)!=len(z.Parts){t.Fatal("codestream",q.File,g.Size,z.Size,g.Coding,z.Coding)};compareMarkers(g.Main,z.Main)
  for i,a:=range g.Parts{w:=z.Parts[i];if a.Tile!=w.Tile||a.Part!=w.Part||a.Total!=w.Total||a.Offset!=w.Offset||a.Length!=w.Length||a.HeaderBytes!=w.HeaderBytes||a.BodyOffset!=w.BodyOffset||a.BodyBytes!=w.BodyBytes||a.Psot!=w.Psot||a.SHA!=id(w.SHA)||a.HeaderSHA!=id(w.HeaderSHA)||a.BodySHA!=id(w.BodySHA){t.Fatal("tile-part identity",q.File,i)};compareMarkers(a.Markers,w.Markers)
   for _,body:=range []bool{false,true}{off,n:=a.Offset,a.Length;if body{off,n=a.BodyOffset,a.BodyBytes};lo:=n/3;k:=min(int64(53),n-lo);out,e:=v.ReadTilePart(ctx,i,body,lo,k);must(e);if !bytes.Equal(out,b[off+lo:off+lo+k]){t.Fatal("selected original bytes")};selected+=k};parts++
  }
  g.Parts[0].Offset=-1;_,_,check:=v.Directory();if check.Parts[0].Offset<0{t.Fatal("immutable directory")};must(v.Close());if x,e:=v.ReadTilePart(ctx,0,false,0,0);e==nil||x!=nil{t.Fatal("closed")};wireBytes+=q.Bytes
 }
 for _,q:=range held{b,e:=os.ReadFile(filepath.Join(os.Getenv(dirs[q.Study]),q.File));must(e);if sha256.Sum256(b)!=id(q.SourceSHA){t.Fatal("opaque source")};if v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(b),int64(len(b)),id(q.SourceSHA),lim);e==nil||v!=nil{t.Fatal("malformed geometry admitted")}}
 if len(full)!=28||parts!=418||boxed!=9||wireBytes!=1015330||len(held)!=1{t.Fatal("actual inventory",len(full),parts,boxed,wireBytes,len(held))}
 b:=append([]byte(nil),data[full[0].File]...);v,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),lim);must(e);_,_,d:=v.Directory();x:=d.Parts[0];b[x.BodyOffset+x.BodyBytes-1]^=1;if a,e:=v.ReadTilePart(ctx,0,true,0,1);e==nil||a!=nil{t.Fatal("changed unselected byte")}
 bad:=lim;bad.HeaderBytes=2;if a,e:=OpenJPEG2000Physical(ctx,bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),bad);e==nil||a!=nil{t.Fatal("header budget")}
 t.Logf("actual JPEG2000 files=%d tile parts=%d JP2=%d original bytes=%d selected bytes=%d rejected opaque=%d",len(full),parts,boxed,wireBytes,selected,len(held))
}
