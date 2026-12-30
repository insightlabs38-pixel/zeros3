package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5EA4473(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;SourceStudy,Pages int;Logical uint64;MetadataBytes int64;Nodes []json.RawMessage;Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4472/out/result.json");must(e);must(json.Unmarshal(b,&panel));var files,chunks,wire,nodes,pages int64
 for _,q:=range panel.Rows{env:="ZS4463_INPUT";if q.SourceStudy==4471{env="ZS4471_INPUT"};b,e:=os.ReadFile(filepath.Join(os.Getenv(env),q.File));must(e);wh:=id(q.FileSHA);r:=bytes.NewReader(b);d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,200000,1000,20000);must(e);p:=d.Physical
  if d.IndexType!=4||p.TreeNodes!=len(q.Nodes)||len(p.Chunks)!=len(q.Chunks)||d.IndexMetadataBytes!=q.MetadataBytes||d.InitializedPages!=q.Pages{t.Fatal("EA geometry",q.File,p.TreeNodes,len(q.Nodes),d.IndexMetadataBytes,q.MetadataBytes,d.InitializedPages,q.Pages)}
  for i,c:=range q.Chunks{x:=p.Chunks[i];if hdf5LegacyCoordinatesCompare(x.Coordinates,c.Coordinates)!=0||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("physical record",q.File,i)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("original stored chunk")};chunks++;wire+=c.WireBytes}
  if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,int64(q.Logical)-1,1000,20000);e==nil||a!=nil{t.Fatal("logical budget")}
  if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,200000,len(q.Nodes)-1,20000);e==nil||a!=nil{t.Fatal("node budget")}
  if q.Pages>0{bad:=append([]byte(nil),b...);bad[d.IndexAddress+68]^=1;if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(bad),int64(len(bad)),sha256.Sum256(bad),"weather",int64(len(bad)),1<<20,1<<20,200000,1000,20000);e==nil||a!=nil{t.Fatal("header checksum")}}
  files++;nodes+=int64(len(q.Nodes));pages+=int64(q.Pages)
 }
 if files!=5||chunks!=90||wire!=8127||nodes!=77||pages!=8{t.Fatal("inventory",files,chunks,wire,nodes,pages)}
 t.Logf("EA original exact files=%d stored chunks=%d original bytes=%d index nodes=%d initialized pages=%d",files,chunks,wire,nodes,pages)
}
