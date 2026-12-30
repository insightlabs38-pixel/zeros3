package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")

func TestBacklogNativeHDF5Legacy4460(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 var panel struct{Rows []struct{File,Name,FileSHA string;SourceStudy,TreeNodes,GroupNodes,Bits int;ObjectHeader,RootGroup,ChunkTree int64;Shape,Chunk []uint64;Params []uint32;Chunks []struct{Row,Col uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4459/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 env:=map[int]string{4443:"ZS4443_INPUT",4451:"ZS4451_INPUT",4446:"ZS4446_INPUT"}
 var meta,wire,files,chunks,nodes int64
 for _,q:=range panel.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(env[q.SourceStudy]),q.File));must(e);wh:=id(q.FileSHA);r:=bytes.NewReader(b);d,e:=BuildHDF5LegacySZIPDirectory(ctx,r,int64(len(b)),wh,q.Name,int64(len(b)),1<<20,1<<20,100,1000);must(e)
  if d.ObjectHeader!=q.ObjectHeader||d.RootGroup!=q.RootGroup||d.ChunkTree!=q.ChunkTree||d.TreeNodes!=q.TreeNodes||d.GroupNodes!=q.GroupNodes||int(d.ElementBytes)*8!=q.Bits||len(d.Chunks)!=len(q.Chunks)||len(d.Shape)!=2||len(d.Chunk)!=2||len(d.FilterParameters)!=4{t.Fatal("directory",q.File)}
  for j:=0;j<2;j++{if d.Shape[j]!=q.Shape[j]||d.Chunk[j]!=q.Chunk[j]{t.Fatal("geometry")}};for j:=0;j<4;j++{if d.FilterParameters[j]!=q.Params[j]{t.Fatal("filter")}}
  for i,c:=range q.Chunks{x:=d.Chunks[i];if x.Coordinates[0]!=c.Row||x.Coordinates[1]!=c.Col||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("original extent",q.File,i)};selected,e:=ReadHDF5LegacyChunk(ctx,r,d,c.Row,c.Col,c.WireBytes);must(e);if !bytes.Equal(selected,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("selected bytes")};chunks++;wire+=c.WireBytes}
  if files==0{c:=q.Chunks[0];bad:=append([]byte(nil),b...);bad[c.Offset]^=1;if a,e:=ReadHDF5LegacyChunk(ctx,bytes.NewReader(bad),d,c.Row,c.Col,c.WireBytes);e==nil||a!=nil{t.Fatal("selected proof")};if a,e:=ReadHDF5LegacyChunk(ctx,r,d,c.Row,c.Col,c.WireBytes-1);e==nil||a!=nil{t.Fatal("selected budget")};if a,e:=BuildHDF5LegacySZIPDirectory(ctx,r,int64(len(b)),wh,q.Name,int64(len(b)),d.MetadataBytes-1,1<<20,100,1000);e==nil||a!=nil{t.Fatal("metadata budget")};if a,e:=BuildHDF5LegacySZIPDirectory(ctx,r,int64(len(b)),wh,"not-present",int64(len(b)),1<<20,1<<20,100,1000);e==nil||a!=nil{t.Fatal("dataset absent")};if a,e:=BuildHDF5LegacySZIPDirectory(ctx,bytes.NewReader(bad),int64(len(b)),wh,q.Name,int64(len(b)),1<<20,1<<20,100,1000);e==nil||a!=nil{t.Fatal("source proof")};if a,e:=ReadHDF5LegacyChunk(ctx,r,d,^uint64(0),0,1<<20);e==nil||a!=nil{t.Fatal("absent chunk")}}
  if sha256.Sum256(b)!=wh{t.Fatal("source")};meta+=d.MetadataBytes;files++;nodes+=int64(d.TreeNodes)
 }
 if files!=113||chunks!=2412||wire!=7295388||nodes!=137{t.Fatal("inventory",files,chunks,wire,nodes)}
 t.Logf("exact original HDF5 files=%d chunks=%d selected bytes=%d metadata logical bytes=%d chunk tree nodes=%d",files,chunks,wire,meta,nodes)
}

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

func TestBacklogNativeHDF5Dense4479(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Targets []struct{Name,WireSHA string;Offset,WireBytes int64};Aliases []struct{Name string;Target int}}}
 var ref struct{Rows []struct{File,FileSHA string;Targets []int64;Links int}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4477/out/result.json");must(e);must(json.Unmarshal(b,&panel));b,e=os.ReadFile("/tmp/zs-resume/studies/4478/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 var paths,meta,full int64
 for i,q:=range panel.Rows{v:=ref.Rows[i];if v.File!=q.File||v.Links!=len(q.Aliases)+len(q.Targets){t.Fatal("reference")};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4477_INPUT"),q.File));must(e);wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};root:=int64(binary.LittleEndian.Uint64(b[36:]));r:=bytes.NewReader(b)
  for j,a:=range q.Targets{d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"observations/"+a.Name,int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);if d.Physical.ObjectHeader!=v.Targets[j]||len(d.Physical.Chunks)==0||d.Physical.Chunks[0].Offset!=a.Offset||d.Physical.Chunks[0].SHA!=id(a.WireSHA){t.Fatal("target physical")};paths++;meta+=d.Physical.MetadataBytes;full+=int64(len(b))}
  for j,a:=range q.Aliases{h:=hdf5LegacyReader{ctx:ctx,r:r,size:int64(len(b)),budget:1<<20,maxNodes:1000};got,e:=h.modernResolvePath(root,"observations/"+a.Name);must(e);if got!=v.Targets[a.Target]{t.Fatal("alias",q.File,a.Name,got,v.Targets[a.Target])};paths++;meta+=h.read;full+=int64(len(b))
   if j%127==0{d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"observations/"+a.Name,int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);target:=q.Targets[a.Target];if d.Physical.ObjectHeader!=got||d.Physical.Chunks[0].Offset!=target.Offset{t.Fatal("alias physical")};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,[]uint64{0,0},target.WireBytes);must(e);if sha256.Sum256(z)!=id(target.WireSHA){t.Fatal("physical proof")}}
  }
  h:=hdf5LegacyReader{ctx:ctx,r:r,size:int64(len(b)),budget:1<<20,maxNodes:1000};if _,e:=h.modernResolvePath(root,"observations/not-present");e==nil{t.Fatal("absent link")}
 }
 if paths!=4616{t.Fatal("inventory",paths)};t.Logf("exact actual dense links=%d selected metadata bytes=%d full-file bytes each lookup baseline=%d",paths,meta,full)
}
func TestBacklogNativeHDF5DenseCollision4479(t *testing.T){
 ctx:=context.Background();var panel struct{Rows []struct{File,FileSHA string;Collision struct{Names []string;Hash uint32};CollisionTargets []int64}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4481/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&panel);e!=nil{t.Fatal(e)};if len(panel.Rows)!=1{t.Fatal("fixture")};q:=panel.Rows[0];b,e=os.ReadFile(filepath.Join(os.Getenv("ZS4480_INPUT"),q.File));if e!=nil{t.Fatal(e)};wh:=sha256.Sum256(b);if hex.EncodeToString(wh[:])!=q.FileSHA||len(q.Collision.Names)!=2||q.CollisionTargets[0]==q.CollisionTargets[1]{t.Fatal("fixture identity")}
 for i,name:=range q.Collision.Names{if hdf5ModernChecksum([]byte(name))!=q.Collision.Hash{t.Fatal("shared name hash")};d,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(b),int64(len(b)),wh,"observations/"+name,int64(len(b)),1<<20,1<<20,100000,1000,20000);if e!=nil||d.Physical.ObjectHeader!=q.CollisionTargets[i]{t.Fatal("distinct colliding hard link",i,e)}}
 t.Log("actual HDF5 name-index equal-hash pair independently resolves distinct target objects")
}
