package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5FilterDirectory4486(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Modern bool;IndexType byte;Shape,Chunk []uint64;Bits int;Filters []struct{ID,Flags uint16;Params []uint32};Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4485/out/result.json");must(e);must(json.Unmarshal(b,&panel));var files,chunks,wire,filters int64
 for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4484_INPUT"),q.File));must(e);wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);var d *HDF5LegacyDirectory
  if q.Modern{p,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);if p.IndexType!=q.IndexType{t.Fatal("modern index")};d=p.Physical}else{d,e=BuildHDF5LegacyPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,1000,20000);must(e);if a,e:=BuildHDF5LegacySZIPDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,1000,20000);e==nil||a!=nil{t.Fatal("old SZIP wrapper semantics")}}
  if len(d.Filters)!=len(q.Filters)||len(d.Chunks)!=len(q.Chunks)||int(d.ElementBytes)*8!=q.Bits||hdf5LegacyCoordinatesCompare(d.Shape,q.Shape)!=0||hdf5LegacyCoordinatesCompare(d.Chunk,q.Chunk)!=0{t.Fatal("directory",q.File)}
  for i,v:=range q.Filters{f:=d.Filters[i];if f.ID!=v.ID||f.Flags!=v.Flags||len(f.Parameters)!=len(v.Params){t.Fatal("filter identity")};for j,x:=range v.Params{if f.Parameters[j]!=x{t.Fatal("filter params")}};filters++}
  for i,c:=range q.Chunks{v:=d.Chunks[i];if hdf5LegacyCoordinatesCompare(v.Coordinates,c.Coordinates)!=0||v.Offset!=c.Offset||v.Bytes!=c.WireBytes||v.FilterMask!=c.Mask||v.SHA!=id(c.WireSHA){t.Fatal("stored physical",q.File,i)};z,e:=ReadHDF5LegacyChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("stored bytes")};chunks++;wire+=c.WireBytes};files++
 }
 if files!=42||chunks!=2028||wire!=359301{t.Fatal("inventory",files,chunks,wire)}
 // Unknown filter ID: inspect opaque metadata only, never execute it.
 f,e:=hdf5PhysicalFilterSpecs([]byte{2,1,0x20,0x03,0,0,0,0,0,0},2);must(e);if len(f)!=1||f[0].ID!=800||!hdf5PhysicalMaskValid(1,1)||hdf5PhysicalMaskValid(2,1){t.Fatal("opaque filter metadata")}
 t.Logf("actual HDF5 pipeline files=%d physical chunks=%d original bytes=%d ordered filters=%d",files,chunks,wire,filters)
}
