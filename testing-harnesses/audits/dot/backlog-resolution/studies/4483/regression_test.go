package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"strings";"testing")
func TestBacklogNativeHDF5Receipt4483(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var fixtures []struct{File,SourceSHA string;SourceBytes int64;Shape,Chunk []uint64;Entries []struct{Coordinates []uint64;Offset,Bytes int64;Mask uint32;SHA string};Variants []struct{Group,IndexBytes,ArchiveBytes int;DirectorySHA,ArchiveSHA string}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4483/out/fixtures.json");must(e);must(json.Unmarshal(b,&fixtures));sources:=map[string][]byte{}
 var records,queries,receiptBytes int64
 for qi,q:=range fixtures{source:=sources[q.File];if source==nil{for _,dir:=range strings.Split(os.Getenv("ZS4483_ROOTS"),":"){z,e:=os.ReadFile(filepath.Join(dir,q.File));if e==nil&&sha256.Sum256(z)==id(q.SourceSHA){source=z;break}};if source==nil{t.Fatal("source file",q.File)};sources[q.File]=source}
  d:=&HDF5LegacyDirectory{Shape:q.Shape,Chunk:q.Chunk,SourceSHA:id(q.SourceSHA),SourceBytes:q.SourceBytes};if int64(len(source))!=d.SourceBytes||sha256.Sum256(source)!=d.SourceSHA{t.Fatal("source identity")}
  for _,c:=range q.Entries{h:=id(c.SHA);if sha256.Sum256(source[c.Offset:c.Offset+c.Bytes])!=h{t.Fatal("original wire")};d.Chunks=append(d.Chunks,HDF5LegacyChunk{c.Coordinates,c.Offset,c.Bytes,c.Mask,h});records++}
  for _,v:=range q.Variants{archive,dirSHA,e:=BuildHDF5PhysicalReceipt(ctx,d,v.Group,len(d.Chunks),int64(v.ArchiveBytes));must(e);if len(archive)!=v.ArchiveBytes||dirSHA!=id(v.DirectorySHA)||sha256.Sum256(archive)!=id(v.ArchiveSHA){t.Fatal("exact directory",q.File,v.Group,len(archive),v.ArchiveBytes)};receiptBytes+=int64(len(archive))
   for _,c:=range d.Chunks{got,read,e:=LookupHDF5PhysicalReceipt(ctx,bytes.NewReader(archive),int64(len(archive)),dirSHA,d.SourceSHA,d.SourceBytes,c.Coordinates,int64(v.IndexBytes),int64(len(archive)),len(d.Chunks),1000);must(e);if got==nil||got.Offset!=c.Offset||got.Bytes!=c.Bytes||got.FilterMask!=c.FilterMask||got.SHA!=c.SHA||read<int64(v.IndexBytes)||read>int64(len(archive)){t.Fatal("selected receipt")};queries++}
   // Search a genuine unallocated coordinate if one exists.
   coords:=make([]uint64,len(q.Shape));expected:=false;for _,c:=range d.Chunks{if hdf5LegacyCoordinatesCompare(c.Coordinates,coords)==0{expected=true;break}}
   got,_,e:=LookupHDF5PhysicalReceipt(ctx,bytes.NewReader(archive),int64(len(archive)),dirSHA,d.SourceSHA,d.SourceBytes,coords,int64(v.IndexBytes),int64(len(archive)),len(d.Chunks),1000);must(e);if (got!=nil)!=expected{t.Fatal("sparse absent")}
   if qi==0&&len(d.Chunks)>0{c:=d.Chunks[0];if a,_,e:=LookupHDF5PhysicalReceipt(ctx,bytes.NewReader(archive),int64(len(archive)),dirSHA,d.SourceSHA,d.SourceBytes,c.Coordinates,int64(v.IndexBytes)-1,int64(len(archive)),len(d.Chunks),1000);e==nil||a!=nil{t.Fatal("directory budget")};if a,e2,e:=BuildHDF5PhysicalReceipt(ctx,d,v.Group,len(d.Chunks),int64(v.ArchiveBytes)-1);e==nil||a!=nil||e2!=([32]byte{}){t.Fatal("build budget")};bad:=append([]byte(nil),archive...);bad[v.IndexBytes]^=1;if a,_,e:=LookupHDF5PhysicalReceipt(ctx,bytes.NewReader(bad),int64(len(bad)),dirSHA,d.SourceSHA,d.SourceBytes,c.Coordinates,int64(v.IndexBytes),int64(len(bad)),len(d.Chunks),1000);e==nil||a!=nil{t.Fatal("page proof")}}
  }
 }
 if len(fixtures)!=229||records!=7748||queries!=23244||receiptBytes!=1025512{t.Fatal("inventory",len(fixtures),records,queries,receiptBytes)}
 t.Logf("exact HDF5 receipts datasets=%d original physical records=%d selected queries=%d aggregate receipt bytes=%d",len(fixtures),records,queries,receiptBytes)
}
