package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5LegacyRank4460(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var panel struct{Rows []struct{File,Name,FileSHA string;TreeNodes,GroupNodes,Bits,Absence int;ObjectHeader,RootGroup,ChunkTree int64;Shape,Chunk []uint64;Params []uint32;Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4462/out/result.json");must(e);must(json.Unmarshal(b,&panel));var chunks,wire,absent,meta int64
 for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4461_INPUT"),q.File));must(e);wh:=id(q.FileSHA);r:=bytes.NewReader(b);d,e:=BuildHDF5LegacySZIPDirectory(ctx,r,int64(len(b)),wh,q.Name,int64(len(b)),1<<20,1<<20,100,1000);must(e)
  if d.ObjectHeader!=q.ObjectHeader||d.RootGroup!=q.RootGroup||d.ChunkTree!=q.ChunkTree||d.TreeNodes!=q.TreeNodes||d.GroupNodes!=q.GroupNodes||int(d.ElementBytes)*8!=q.Bits||len(d.Chunks)!=len(q.Chunks)||len(d.Shape)!=len(q.Shape){t.Fatal("directory",q.File,q.Name)}
  eq:=func(a,b []uint64)bool{if len(a)!=len(b){return false};for i:=range a{if a[i]!=b[i]{return false}};return true};if !eq(d.Shape,q.Shape)||!eq(d.Chunk,q.Chunk){t.Fatal("geometry")};for i:=range q.Params{if q.Params[i]!=d.FilterParameters[i]{t.Fatal("filter")}}
  for i,c:=range q.Chunks{v:=d.Chunks[i];if !eq(v.Coordinates,c.Coordinates)||v.Offset!=c.Offset||v.Bytes!=c.WireBytes||v.FilterMask!=c.Mask||v.SHA!=id(c.WireSHA){t.Fatal("physical chunk")};raw,e:=ReadHDF5LegacyChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(raw,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("original chunk")};wire+=c.WireBytes;chunks++}
  var walk func([]uint64);walk=func(a []uint64){if len(a)==len(q.Shape){found:=false;for _,c:=range q.Chunks{if eq(a,c.Coordinates){found=true;break}};if !found{if v,e:=ReadHDF5LegacyChunkCoordinates(ctx,r,d,a,1<<20);e==nil||v!=nil{t.Fatal("invented absent chunk")};absent++};return};j:=len(a);for x:=uint64(0);x<q.Shape[j];x+=q.Chunk[j]{walk(append(a,x))}};walk(nil)
  if sha256.Sum256(b)!=wh{t.Fatal("source proof")};meta+=d.MetadataBytes
 }
 if len(panel.Rows)!=44||chunks!=132||wire!=15641||absent!=708{t.Fatal("inventory",len(panel.Rows),chunks,wire,absent)}
 t.Logf("actual sparse datasets=%d physical chunks=%d absent=%d selected bytes=%d metadata logical=%d",len(panel.Rows),chunks,absent,wire,meta)
}
