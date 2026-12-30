package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5Group4476(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Datasets []struct{Path string;ObjectHeader int64;Shape,Chunk []uint64;Bits int;Params []uint32;Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4475/out/result.json");must(e);must(json.Unmarshal(b,&panel));var datasets,chunks,wire,meta,unique int64
 for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4474_INPUT"),q.File));must(e);wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);ids:=make(map[int64]bool);var alias,original int64
  for _,v:=range q.Datasets{d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,v.Path,int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);p:=d.Physical;if p.ObjectHeader!=v.ObjectHeader||hdf5LegacyCoordinatesCompare(p.Shape,v.Shape)!=0||hdf5LegacyCoordinatesCompare(p.Chunk,v.Chunk)!=0||int(p.ElementBytes)*8!=v.Bits||len(p.Chunks)!=len(v.Chunks){t.Fatal("path directory",q.File,v.Path)}
   if v.Path=="observations/alias"{alias=p.ObjectHeader};if v.Path=="observations/weather_000"{original=p.ObjectHeader};ids[p.ObjectHeader]=true
   for i,c:=range v.Chunks{x:=p.Chunks[i];if hdf5LegacyCoordinatesCompare(x.Coordinates,c.Coordinates)!=0||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("physical chunk",v.Path)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("source chunk")};chunks++;wire+=c.WireBytes};datasets++;meta+=p.MetadataBytes
  }
  if alias==0||original!=alias{t.Fatal("hard alias")};unique+=int64(len(ids))
  for _,name:=range []string{"observations/soft_alias","observations/not-present","observations/../observations/weather_000"}{if d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,name,int64(len(b)),1<<20,1<<20,100000,1000,20000);e==nil||d!=nil{t.Fatal("unqualified link",name)}}
  if d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"observations/nested/deep_signal",int64(len(b)),1<<20,1<<20,100000,1,20000);e==nil||d!=nil{t.Fatal("path traversal budget")}
 }
 if len(panel.Rows)!=3||datasets!=54||unique!=51||chunks!=216{t.Fatal("inventory",datasets,unique,chunks)}
 t.Logf("modern group exact files=%d selected paths=%d unique objects=%d chunks=%d original bytes=%d metadata logical=%d",len(panel.Rows),datasets,unique,chunks,wire,meta)
}
