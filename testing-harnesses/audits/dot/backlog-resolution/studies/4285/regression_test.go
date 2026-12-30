package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing";"math/rand")
func TestBacklogNativeFITSCompressedTable4285(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{File,SourceSHA string;Rows,RowBytes,Tile int64;Columns []struct{Index int;Code string;Width,Offset int64};Tiles []struct{Row,Start,Count int64;Parts []struct{Column int;Algorithm string;Offset,WireBytes,RawBytes,Width,Rows int64;WireSHA string}};Dir string}
 var rows []fixture
 for _,p:=range []struct{path,dir string}{{"studies/4283/out/result.json",os.Getenv("ZS4282_INPUT")},{"studies/4284/out/column-reference.json",os.Getenv("ZS4284_INPUT")}}{
  b,e:=os.ReadFile("/tmp/zs-resume/"+p.path);must(e);var f []fixture;must(json.Unmarshal(b,&f));for i:=range f{f[i].Dir=p.dir};rows=append(rows,f...)
 }
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);data:=map[string][]byte{}
 for _,f:=range rows{b,e:=os.ReadFile(filepath.Join(f.Dir,f.File));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=f.SourceSHA{t.Fatal("source")};data[f.File]=b;op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 type ctrl struct{path string;raw []byte;accept bool}
 var controls []ctrl
 for _,spec:=range []struct{key,value string;accept bool}{{"ZTABLE","F",false},{"ZNAXIS2","1",false},{"ZTILELEN","0",false},{"ZFORM1","'B'",false},{"ZCTYP1","''",false},{"ZCTYP1","'UNKNOWN'",true}}{
  b:=append([]byte(nil),data[rows[0].File]...);needle:=[]byte(fmt.Sprintf("%-8s= ",spec.key));at:=bytes.Index(b,needle);if at<0||at%80!=0{t.Fatal("source header card",spec.key)}
  card:=fmt.Sprintf("%-8s= %20s",spec.key,spec.value);copy(b[at:at+80],[]byte(fmt.Sprintf("%-80s",card)));path:=fmt.Sprintf("/control-%d",len(controls));controls=append(controls,ctrl{path,b,spec.accept});op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op))
 }
 root,e:=w.Commit();must(e);must(w.Close());lim:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 rng:=rand.New(rand.NewSource(4285));count:=0;var rawBytes,wireBytes int64
 for _,f:=range rows{raw:=data[f.File];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),sha256.Sum256(raw),int64(len(raw)),lim);must(e);d,e:=v.CompressedTable(ctx,1,999);must(e)
  n,rb,pc,heap:=d.OriginalGeometry();if n!=f.Rows||rb!=f.RowBytes||pc!=0||heap!=n*rb||d.Columns()!=20||d.Tiles()!=int64(len(f.Tiles)){t.Fatal("original geometry")}
  for _,c:=range f.Columns{q,e:=d.Column(c.Index);must(e);if q.Original.Index!=c.Index||q.Original.Offset!=c.Offset||q.Original.Size!=c.Width||string(q.Original.Code)!=c.Code{t.Fatal("original column")}}
  for _,tr:=range f.Tiles{ti,e:=d.Tile(tr.Row);must(e);if ti.OriginalStart!=tr.Start||ti.OriginalRows!=tr.Count||ti.OriginalStart!=tr.Row*f.Tile{t.Fatal("tile")}
   for _,p:=range tr.Parts{c,e:=d.Column(p.Column);must(e);alg:=p.Algorithm;if alg==""{alg="GZIP_2"};if c.Algorithm!=alg||c.Original.Size!=p.Width||p.RawBytes!=p.Rows*p.Width{t.Fatal("column algorithm or raw geometry")}
    desc,e:=d.Part(ctx,tr.Row,p.Column);must(e);if desc.Size!=p.WireBytes{t.Fatal("wire extent")}
    b,e:=d.ReadPart(ctx,tr.Row,p.Column,0,p.WireBytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=p.WireSHA||!bytes.Equal(b,raw[p.Offset:p.Offset+p.WireBytes]){t.Fatal("wire")}
    off:=rng.Int63n(p.WireBytes);sz:=min(int64(128),p.WireBytes-off);a,e:=d.ReadPart(ctx,tr.Row,p.Column,off,sz);must(e);if !bytes.Equal(a,b[off:off+sz]){t.Fatal("selected wire")}
    count++;rawBytes+=p.RawBytes;wireBytes+=p.WireBytes
   }
  }
  if _,e:=d.Tile(d.Tiles());e==nil{t.Fatal("tile bounds")};if _,e:=d.Column(d.Columns());e==nil{t.Fatal("column bounds")}
  must(v.Close());if _,e:=d.ReadPart(ctx,0,0,0,1);e==nil{t.Fatal("closed")}
 }
 for _,q:=range controls{v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,q.path,root.Commitment(),sha256.Sum256(q.raw),int64(len(q.raw)),lim);must(e);d,e:=v.CompressedTable(ctx,1,999)
  if !q.accept{if e==nil||d!=nil{t.Fatal("accepted invalid logical schema",q.path)}}else{must(e);c,e:=d.Column(0);must(e);if c.Algorithm!="UNKNOWN"{t.Fatal("unknown opaque algorithm")};p:=rows[0].Tiles[0].Parts[0];b,e:=d.ReadPart(ctx,0,0,0,p.WireBytes);must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=p.WireSHA{t.Fatal("unknown wire not preserved")}}
  must(v.Close())
 }
 if len(rows)!=12||count!=8200||rawBytes!=60225600{t.Fatal("actual inventory",count,rawBytes)}
 t.Logf("actual compressed table sources=%d exact tile-column wires=%d originalBytes=%d wireBytes=%d",len(rows),count,rawBytes,wireBytes)
}
