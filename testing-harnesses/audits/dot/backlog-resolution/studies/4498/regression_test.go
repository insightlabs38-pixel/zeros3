package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5HistoricalLayout4498(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Datasets []struct{Path,Status string;ObjectHeader int64;Shape,Chunk []uint64;Params []struct{ID,Flags uint16;Params []uint32};Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4497/out/result.json");must(e);must(json.Unmarshal(b,&panel));var datasets,chunks,wire int64
 for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4493_INPUT"),q.File));must(e);wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);for _,v:=range q.Datasets{if v.Status!="exact"{t.Fatal("historical source proof")};d,e:=BuildHDF5LegacyPhysicalDirectory(ctx,r,int64(len(b)),wh,v.Path,int64(len(b)),1<<20,1<<20,1000,20000);must(e);if d.ObjectHeader!=v.ObjectHeader||hdf5LegacyCoordinatesCompare(d.Shape,v.Shape)!=0||hdf5LegacyCoordinatesCompare(d.Chunk,v.Chunk)!=0||len(d.Filters)!=len(v.Params)||len(d.Chunks)!=len(v.Chunks){t.Fatal("directory",q.File,v.Path)}
  for i,f:=range v.Params{x:=d.Filters[i];if x.ID!=f.ID||x.Flags!=f.Flags||len(x.Parameters)!=len(f.Params){t.Fatal("filter identity")};for j,p:=range f.Params{if x.Parameters[j]!=p{t.Fatal("filter metadata")}}}
  for i,c:=range v.Chunks{x:=d.Chunks[i];if hdf5LegacyCoordinatesCompare(x.Coordinates,c.Coordinates)!=0||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("original physical")};z,e:=ReadHDF5LegacyChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("stored bytes")};chunks++;wire+=c.WireBytes};datasets++
 }}
 if datasets!=26||chunks!=102||wire!=36766{t.Fatal("inventory",datasets,chunks,wire)}
 t.Logf("actual original upstream HDF5 files=%d datasets=%d chunks=%d stored bytes=%d",len(panel.Rows),datasets,chunks,wire)
}
