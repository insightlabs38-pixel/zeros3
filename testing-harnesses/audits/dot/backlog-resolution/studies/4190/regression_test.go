package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing";"math/rand")
func TestBacklogNativeFITSTileDirectory4190(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var rows []struct{Name,Algo,OutputSHA string;Bitpix int;Axes,Geometry []int64;TileRows []struct{Row,WireBytes,PixelCount int64;WireSHA string;Offset int64}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4186/out/result.json");must(e);must(json.Unmarshal(b,&rows))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4186_FIXTURES"),f.Name));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.OutputSHA{t.Fatal("actual source")};data[f.Name]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.Name,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close());l:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 rng:=rand.New(rand.NewSource(4190));count:=0
 for _,f:=range rows{raw:=data[f.Name];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.Name,root.Commitment(),sha256.Sum256(raw),int64(len(raw)),l);must(e);d,e:=v.CompressedTiles(ctx,1,999,999);must(e)
  if d.Algorithm()!=f.Algo||d.Bitpix()!=f.Bitpix||d.Rows()!=int64(len(f.TileRows)){t.Fatal("tile layout",f.Name)}
  a,tile,g:=d.Geometry();if len(a)!=2||a[0]!=f.Axes[0]||a[1]!=f.Axes[1]||tile[0]!=f.Geometry[0]||tile[1]!=f.Geometry[1]{t.Fatal("geometry",f.Name)}
  for _,q:=range f.TileRows{i,e:=d.Info(q.Row);must(e);x,y:=q.Row%g[0]*tile[0],q.Row/g[0]*tile[1];if i.Pixels!=q.PixelCount||i.Origin[0]!=x||i.Origin[1]!=y||i.Shape[0]!=min(tile[0],a[0]-x)||i.Shape[1]!=min(tile[1],a[1]-y){t.Fatal("tile extent")}
   desc,e:=d.Part(ctx,q.Row,"COMPRESSED_DATA");must(e);if desc.Size!=q.WireBytes{t.Fatal("raw part")}
   p,e:=d.ReadPart(ctx,q.Row,"COMPRESSED_DATA",0,q.WireBytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(p))!=q.WireSHA||!bytes.Equal(p,raw[q.Offset:q.Offset+q.WireBytes]){t.Fatal("wire SHA",f.Name,q.Row)}
   off:=rng.Int63n(q.WireBytes);n:=min(int64(128),q.WireBytes-off);z,e:=d.ReadPart(ctx,q.Row,"COMPRESSED_DATA",off,n);must(e);if !bytes.Equal(z,p[off:off+n]){t.Fatal("range")};count++
  }
  if _,e:=d.Info(d.Rows());e==nil{t.Fatal("row")};if _,e:=d.Part(ctx,0,"UNKNOWN_DATA");e==nil{t.Fatal("part name")}
  must(v.Close());if _,e:=d.ReadPart(ctx,0,"COMPRESSED_DATA",0,1);e==nil{t.Fatal("closed")}
 }
 if count!=6180{t.Fatal("actual tile count",count)}
 t.Logf("actual compressed derived sources=%d exact raw tile extents=%d plus selected raw ranges",len(rows),count)
}
