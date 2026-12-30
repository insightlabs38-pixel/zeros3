package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeFITSAlternativeTiles4272(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type tile struct{Row,Offset,WireBytes,Count int64;Width int;WireSHA string;Shape []int64;DC int64;Planes []byte}
 type file struct{File,SourceSHA string;Axes,Tile []int64;Tiles []tile;Algorithm string}
 var rows []file
 for _,p:=range []struct{Path,Algorithm string}{{"4268","PLIO_1"},{"4271","HCOMPRESS_1"}}{
  b,e:=os.ReadFile("/tmp/zs-resume/studies/"+p.Path+"/out/result.json");must(e)
  var f []file;must(json.Unmarshal(b,&f));for i:=range f{f[i].Algorithm=p.Algorithm};rows=append(rows,f...)
 }
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4188_INPUT"),f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("source")};data[f.File]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close());lim:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 count,wide:=0,0
 for _,f:=range rows{raw:=data[f.File];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),sha256.Sum256(raw),int64(len(raw)),lim);must(e);d,e:=v.CompressedTiles(ctx,1,999,999);must(e)
  if d.Algorithm()!=f.Algorithm||d.Rows()!=int64(len(f.Tiles))||d.Bitpix()!=f.Tiles[0].Width*8{t.Fatal("algorithm or width")}
  axes,tile,grid:=d.Geometry();if len(axes)!=2||axes[0]!=f.Axes[0]||axes[1]!=f.Axes[1]||tile[0]!=f.Tile[0]||tile[1]!=f.Tile[1]{t.Fatal("geometry")}
  for _,q:=range f.Tiles{i,e:=d.Info(q.Row);must(e);x,y:=q.Row%grid[0]*tile[0],q.Row/grid[0]*tile[1];if i.Pixels!=q.Count||i.Origin[0]!=x||i.Origin[1]!=y||i.Shape[0]!=min(tile[0],axes[0]-x)||i.Shape[1]!=min(tile[1],axes[1]-y){t.Fatal("tile")}
   desc,e:=d.Part(ctx,q.Row,"COMPRESSED_DATA");must(e);if desc.Size!=q.WireBytes{t.Fatal("element byte width",f.Algorithm,desc.Size,q.WireBytes)}
   p,e:=d.ReadPart(ctx,q.Row,"COMPRESSED_DATA",0,q.WireBytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=q.WireSHA||!bytes.Equal(p,raw[q.Offset:q.Offset+q.WireBytes]){t.Fatal("wire")}
   if f.Algorithm=="HCOMPRESS_1"{head,e:=d.ReadPart(ctx,q.Row,"COMPRESSED_DATA",0,25);must(e);if head[0]!=0xdd||head[1]!=0x99||int64(binary.BigEndian.Uint32(head[2:]))!=i.Shape[1]||int64(binary.BigEndian.Uint32(head[6:]))!=i.Shape[0]||binary.BigEndian.Uint32(head[10:])!=0||int64(binary.BigEndian.Uint64(head[14:]))!=q.DC||!bytes.Equal(head[22:25],q.Planes){t.Fatal("exact HCOMP header")};if q.DC < -(1<<31)||q.DC>=1<<31{wide++}} else {head,e:=d.ReadPart(ctx,q.Row,"COMPRESSED_DATA",0,14);must(e);if binary.BigEndian.Uint16(head[4:])!=65436||int64(binary.BigEndian.Uint16(head[6:]))+32768*int64(binary.BigEndian.Uint16(head[8:]))!=q.WireBytes/2{t.Fatal("exact PLIO header")}}
   count++
  }
  must(v.Close());if _,e:=d.ReadPart(ctx,0,"COMPRESSED_DATA",0,1);e==nil{t.Fatal("closed")}
 }
 if len(rows)!=14||count!=2654||wide!=1401{t.Fatal("actual inventory",count,wide)}
 t.Logf("actual PLIO/HCOMPRESS sources=%d exact raw tile extents=%d 64-bit DC=%d",len(rows),count,wide)
}
