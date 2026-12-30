package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5BTree2_4470(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;SourceStudy,Depth int;MetadataBytes int64;Nodes []json.RawMessage;Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4469/out/result.json");must(e);must(json.Unmarshal(b,&panel));var files,nodes,chunks,wire int64;maxDepth:=0
 for _,q:=range panel.Rows{env:="ZS4463_INPUT";if q.SourceStudy==4468{env="ZS4468_INPUT"};b,e:=os.ReadFile(filepath.Join(os.Getenv(env),q.File));must(e);wh:=id(q.FileSHA);r:=bytes.NewReader(b);d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);p:=d.Physical
  if d.IndexType!=5||p.TreeNodes!=len(q.Nodes)||len(p.Chunks)!=len(q.Chunks)||d.IndexMetadataBytes!=q.MetadataBytes{t.Fatal("tree geometry",q.File,p.TreeNodes,len(q.Nodes),d.IndexMetadataBytes,q.MetadataBytes)}
  for i,c:=range q.Chunks{x:=p.Chunks[i];if hdf5LegacyCoordinatesCompare(x.Coordinates,c.Coordinates)!=0||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("physical record",q.File,i)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("stored chunk")};chunks++;wire+=c.WireBytes}
  if q.Depth>0{if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,len(q.Nodes)-1,20000);e==nil||a!=nil{t.Fatal("node budget")};if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,1000,len(q.Chunks)-1);e==nil||a!=nil{t.Fatal("record budget")}}
  if files==0{bad:=append([]byte(nil),b...);bad[d.IndexAddress+34]^=1;if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(bad),int64(len(bad)),sha256.Sum256(bad),"weather",int64(len(bad)),1<<20,1<<20,100000,1000,20000);e==nil||a!=nil{t.Fatal("index checksum")}}
  files++;nodes+=int64(len(q.Nodes));maxDepth=max(maxDepth,q.Depth)
 }
 if files!=4||nodes!=73||chunks!=4400||maxDepth!=2{t.Fatal("inventory",files,nodes,chunks,maxDepth)}
 t.Logf("exact modern B-tree2 files=%d nodes=%d depth=%d chunks=%d original payload=%d",files,nodes,maxDepth,chunks,wire)
}

func TestBacklogNativeHDF5Modern4467(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a};eq:=func(a,b []uint64)bool{return hdf5LegacyCoordinatesCompare(a,b)==0}
 var files,chunks,wire,metadata,held int64
 for _,arm:=range []struct{study,env string}{{"4464","ZS4463_INPUT"},{"4466","ZS4465_INPUT"}}{
 var ref struct{Rows []struct{File,FileSHA string;Root,ObjectHeader,IndexAddr,MetadataBytes int64;IndexType byte;Pages,Bits int;InitializedPages []int;Shape,Maxdims,Chunk []uint64;Params []uint32;Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/"+arm.study+"/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 for _,q:=range ref.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(arm.env),q.File));must(e);wh:=id(q.FileSHA);r:=bytes.NewReader(b);d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,64,20000)
  if q.IndexType==4||q.IndexType==5{continue};must(e);p:=d.Physical
  if d.IndexType!=q.IndexType||p.RootGroup!=q.Root||p.ObjectHeader!=q.ObjectHeader||int(p.ElementBytes)*8!=q.Bits||!eq(p.Shape,q.Shape)||!eq(d.MaxShape,q.Maxdims)||!eq(p.Chunk,q.Chunk)||len(p.FilterParameters)!=len(q.Params)||len(p.Chunks)!=len(q.Chunks){t.Fatal("directory",q.File)}
  if q.IndexType==3&&d.IndexAddress!=q.IndexAddr{t.Fatal("array address")};if arm.study=="4466"&&(d.Pages!=q.Pages||d.InitializedPages!=len(q.InitializedPages)||d.IndexMetadataBytes!=q.MetadataBytes){t.Fatal("paged physical proof",q.File,d.Pages,d.InitializedPages,d.IndexMetadataBytes,q.MetadataBytes)}
  for i,x:=range q.Params{if p.FilterParameters[i]!=x{t.Fatal("params")}}
  for i,c:=range q.Chunks{x:=p.Chunks[i];if !eq(x.Coordinates,c.Coordinates)||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("physical extent",q.File,i)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("stored payload")};chunks++;wire+=c.WireBytes}
  if q.IndexType==3&&arm.study=="4466"{if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,q.Pages-1,20000);e==nil||a!=nil{t.Fatal("page budget")};if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),p.MetadataBytes-1,1<<20,100000,64,20000);e==nil||a!=nil{t.Fatal("metadata budget")}}
  if files==0{bad:=append([]byte(nil),b...);bad[44]^=1;if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(bad),int64(len(bad)),sha256.Sum256(bad),"weather",int64(len(bad)),1<<20,1<<20,100000,64,20000);e==nil||a!=nil{t.Fatal("superblock checksum")};c:=q.Chunks[0];bad=append([]byte(nil),b...);bad[c.Offset]^=1;if a,e:=ReadHDF5ModernChunkCoordinates(ctx,bytes.NewReader(bad),d,c.Coordinates,c.WireBytes);e==nil||a!=nil{t.Fatal("selected proof")}}
  files++;metadata+=p.MetadataBytes
 }}
 if files!=12||chunks!=510||wire!=89366||held!=0{t.Fatal("inventory",files,chunks,wire,held)}
 t.Logf("modern exact files=%d stored chunks=%d original bytes=%d metadata logical bytes=%d held dynamic files=%d",files,chunks,wire,metadata,held)
}

func TestBacklogNativeHDF5Userblock4510(t *testing.T){
 type rec struct{Coordinates []uint64;Offset,WireBytes int64;WireSHA string;Mask uint32}
 type row struct{File,FileSHA string;Userblock,OffsetSize int;IndexType byte;Chunks []rec}
 var m struct{Rows []row};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4508/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();files,chunks:=0,0;var wire int64
 for _,q:=range m.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4508_INPUT"),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b)
  d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,1000,20000)
  if q.OffsetSize!=8{if e==nil||d!=nil{t.Fatal("unqualified 4-byte width")};continue}
  if e!=nil{t.Fatal(q.File,e)};if d.IndexType!=q.IndexType||d.Physical.SourceBytes!=int64(len(b))||d.Physical.SourceSHA!=wh||d.Physical.RootGroup<int64(q.Userblock)||d.Physical.ObjectHeader<int64(q.Userblock)||len(d.Physical.Chunks)!=len(q.Chunks){t.Fatal("directory",q.File)}
  for i,c:=range q.Chunks{v:=d.Physical.Chunks[i];if hdf5LegacyCoordinatesCompare(v.Coordinates,c.Coordinates)!=0||v.Offset!=c.Offset||v.Bytes!=c.WireBytes||v.FilterMask!=c.Mask||v.SHA!=id(c.WireSHA){t.Fatal("physical receipt",q.File,i)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);if e!=nil||!bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("absolute selected read",q.File,i,e)};chunks++;wire+=c.WireBytes}
  changed:=append([]byte(nil),b...);changed[0]^=1;if p,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(changed),int64(len(changed)),wh,"weather",int64(len(changed)),1<<20,1<<20,100000,1000,20000);e==nil||p!=nil{t.Fatal("source userblock identity")};if p,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),48,1<<20,100000,1000,20000);e==nil||p!=nil{t.Fatal("signature discovery budget")}
  files++
 }
 if files!=12{t.Fatal("external file inventory",files)};t.Logf("actual original userblocks files=%d physical chunks=%d original bytes=%d",files,chunks,wire)
}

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
