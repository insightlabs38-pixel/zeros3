package main
import("encoding/binary";"bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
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

func TestBacklogNativeHDF5Modern4467(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a};eq:=func(a,b []uint64)bool{return hdf5LegacyCoordinatesCompare(a,b)==0}
 var files,chunks,wire,metadata,held int64
 for _,arm:=range []struct{study,env string}{{"4464","ZS4463_INPUT"},{"4466","ZS4465_INPUT"}}{
 var ref struct{Rows []struct{File,FileSHA string;Root,ObjectHeader,IndexAddr,MetadataBytes int64;IndexType byte;Pages,Bits int;InitializedPages []int;Shape,Maxdims,Chunk []uint64;Params []uint32;Chunks []struct{Coordinates []uint64;Offset,WireBytes int64;Mask uint32;WireSHA string}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/"+arm.study+"/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 for _,q:=range ref.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(arm.env),q.File));must(e);wh:=id(q.FileSHA);r:=bytes.NewReader(b);d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,64,20000)
  if q.IndexType==4||q.IndexType==5{if e==nil||d!=nil{t.Fatal("unqualified dynamic index")};held++;continue};must(e);p:=d.Physical
  if d.IndexType!=q.IndexType||p.RootGroup!=q.Root||p.ObjectHeader!=q.ObjectHeader||int(p.ElementBytes)*8!=q.Bits||!eq(p.Shape,q.Shape)||!eq(d.MaxShape,q.Maxdims)||!eq(p.Chunk,q.Chunk)||len(p.FilterParameters)!=len(q.Params)||len(p.Chunks)!=len(q.Chunks){t.Fatal("directory",q.File)}
  if q.IndexType==3&&d.IndexAddress!=q.IndexAddr{t.Fatal("array address")};if arm.study=="4466"&&(d.Pages!=q.Pages||d.InitializedPages!=len(q.InitializedPages)||d.IndexMetadataBytes!=q.MetadataBytes){t.Fatal("paged physical proof",q.File,d.Pages,d.InitializedPages,d.IndexMetadataBytes,q.MetadataBytes)}
  for i,x:=range q.Params{if p.FilterParameters[i]!=x{t.Fatal("params")}}
  for i,c:=range q.Chunks{x:=p.Chunks[i];if !eq(x.Coordinates,c.Coordinates)||x.Offset!=c.Offset||x.Bytes!=c.WireBytes||x.FilterMask!=c.Mask||x.SHA!=id(c.WireSHA){t.Fatal("physical extent",q.File,i)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);must(e);if !bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("stored payload")};chunks++;wire+=c.WireBytes}
  if q.IndexType==3&&arm.study=="4466"{if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,q.Pages-1,20000);e==nil||a!=nil{t.Fatal("page budget")};if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),p.MetadataBytes-1,1<<20,100000,64,20000);e==nil||a!=nil{t.Fatal("metadata budget")}}
  if files==0{bad:=append([]byte(nil),b...);bad[44]^=1;if a,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(bad),int64(len(bad)),sha256.Sum256(bad),"weather",int64(len(bad)),1<<20,1<<20,100000,64,20000);e==nil||a!=nil{t.Fatal("superblock checksum")};c:=q.Chunks[0];bad=append([]byte(nil),b...);bad[c.Offset]^=1;if a,e:=ReadHDF5ModernChunkCoordinates(ctx,bytes.NewReader(bad),d,c.Coordinates,c.WireBytes);e==nil||a!=nil{t.Fatal("selected proof")}}
  files++;metadata+=p.MetadataBytes
 }}
 if files!=12||chunks!=510||wire!=89366||held!=4{t.Fatal("inventory",files,chunks,wire,held)}
 t.Logf("modern exact files=%d stored chunks=%d original bytes=%d metadata logical bytes=%d held dynamic files=%d",files,chunks,wire,metadata,held)
}

type dense4521Read struct{r *bytes.Reader;read int64}
func (r *dense4521Read) ReadAt(b []byte,off int64)(int,error){n,e:=r.r.ReadAt(b,off);r.read+=int64(n);return n,e}
func TestHDF5Dense4521(t *testing.T){
 type row struct{Study int;File,Path,FileSHA,Status,WireSHA string;Shape []uint64;ElementBytes uint32;Layout byte;ObjectHeader int64;Offset *int64;WireBytes int64;Pages []string}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();files,unallocated,external:=0,0,0;var wire,selected,read int64
 for _,n:=range []string{"4518","4520"}{var p struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/"+n+"/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&p);e!=nil{t.Fatal(e)}
 for _,q:=range p.Rows{env:=map[int]string{4516:"ZS4516_INPUT",4517:"ZS4517_INPUT",4519:"ZS4519_INPUT"}[q.Study];b,e:=os.ReadFile(filepath.Join(os.Getenv(env),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b)
  d,e:=BuildHDF5DensePhysicalDirectory(ctx,r,int64(len(b)),wh,q.Path,int64(len(b)),1<<20,32<<20,4096,3000,1000,1000)
  if q.Status=="external-held"{if e==nil||d!=nil{t.Fatal("external layout accepted")};external++;continue}
  if e!=nil{t.Fatal(q.File,q.Path,e)};if d.SourceSHA!=wh||d.SourceBytes!=int64(len(b))||d.ObjectHeader!=q.ObjectHeader||d.Layout!=q.Layout||d.ElementBytes!=q.ElementBytes||hdf5LegacyCoordinatesCompare(d.Shape,q.Shape)!=0{t.Fatal("directory",q.File,q.Path)}
  if q.Status=="unallocated"{if d.Allocated||d.StoredBytes!=0||d.Offset!=-1||len(d.Pages)!=0{t.Fatal("manufactured unallocated bytes")};if z,e:=ReadHDF5DensePhysicalRange(ctx,r,d,0,1,1,4096);e==nil||z!=nil{t.Fatal("unallocated physical read")};unallocated++;continue}
  if !d.Allocated||q.Offset==nil||d.Offset!=*q.Offset||d.StoredBytes!=q.WireBytes||d.LogicalBytes!=q.WireBytes{t.Fatal("physical geometry",q.File,q.Path)}
  original:=b[d.Offset:d.Offset+d.StoredBytes];if sha256.Sum256(original)!=id(q.WireSHA){t.Fatal("wire digest")};for i,h:=range q.Pages{if d.Pages[i]!=id(h){t.Fatal("page digest")}}
  for i:=0;i<32;i++{off:=(int64(i)*103081+int64(i*i*17))%d.StoredBytes;n:=min(int64(73+i*19),d.StoredBytes-off);x:=&dense4521Read{r:bytes.NewReader(b)};z,e:=ReadHDF5DensePhysicalRange(ctx,x,d,off,n,n,8192);if e!=nil||!bytes.Equal(z,original[off:off+n]){t.Fatal("selected read",q.File,q.Path,e)};if x.read>8192{t.Fatal("read amplification budget")};reject:=&dense4521Read{r:bytes.NewReader(b)};if y,e:=ReadHDF5DensePhysicalRange(ctx,reject,d,off,n,n,x.read-1);e==nil||y!=nil||reject.read!=0{t.Fatal("physical budget")};selected+=n;read+=x.read}
  bad:=append([]byte(nil),b...);bad[d.Offset]^=1;if z,e:=ReadHDF5DensePhysicalRange(ctx,bytes.NewReader(bad),d,0,1,1,4096);e==nil||z!=nil{t.Fatal("page corruption")}
  if len(d.Pages)>1{if z,e:=BuildHDF5DensePhysicalDirectory(ctx,r,int64(len(b)),wh,q.Path,int64(len(b)),1<<20,32<<20,4096,len(d.Pages)-1,1000,1000);e==nil||z!=nil{t.Fatal("page count budget")};if z,e:=ReadHDF5DensePhysicalRange(ctx,r,d,4090,20,20,8192);e!=nil||!bytes.Equal(z,original[4090:4110]){t.Fatal("cross-page exact")}}
  files++;wire+=d.StoredBytes
 }}
 if files!=38||unallocated!=4||external!=1||wire!=16798984{t.Fatal("inventory",files,unallocated,external,wire)};t.Logf("actual exact dense=%d unallocated=%d external held=%d wire=%d selected=%d physical read=%d",files,unallocated,external,wire,selected,read)
}

func TestHDF5VLenNative4531(t *testing.T){
 type value struct{Index int;Count,Object uint32;Heap int64;Offset *int64;Bytes int64;SHA string}
 var m struct{Rows []struct{File,FileSHA string;DescriptorOffset,DescriptorBytes int64;BaseElementBytes uint32;Kind byte;Heaps []struct{Offset,Bytes int64;Objects int};Records []value}}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 
 ctx:=context.Background();files,values,nils,empty:=0,0,0,0;var wire int64
 for _,panel:=range []struct{ID,Env string}{{"4530","ZS4529_INPUT"},{"4533","ZS4532_INPUT"}}{raw,e:=os.ReadFile("/tmp/zs-resume/studies/"+panel.ID+"/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};for _,q:=range m.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(panel.Env),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b)
  build:=func(maxV,maxTotal int64,maxRecords,maxObjects int)(*HDF5VLenDirectory,error){return BuildHDF5VLenDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,maxV,maxTotal,maxRecords,100,maxObjects)}
  d,e:=build(1<<20,1<<20,2000,2000);if e!=nil{t.Fatal(q.File,e)};if d.Physical.Offset!=q.DescriptorOffset||d.Physical.StoredBytes!=q.DescriptorBytes||d.BaseElementBytes!=q.BaseElementBytes||d.Kind!=q.Kind||d.HeapCollections!=len(q.Heaps)||len(d.Values)!=len(q.Records){t.Fatal("directory",q.File)};objects:=0;for _,h:=range q.Heaps{objects+=h.Objects};if d.HeapObjects!=objects{t.Fatal("heap count")}
  for i,v:=range q.Records{a:=d.Values[i];off:=int64(-1);if v.Offset!=nil{off=*v.Offset};if a.Count!=v.Count||a.Heap!=v.Heap||a.Object!=v.Object||a.Offset!=off||a.Bytes!=v.Bytes||a.SHA!=id(v.SHA){t.Fatal("value receipt",q.File,i)};z,e:=ReadHDF5VLenValue(ctx,r,d,int64(i),a.Bytes);if e!=nil||sha256.Sum256(z)!=a.SHA{t.Fatal("selected payload",q.File,i,e)};if off>=0&&!bytes.Equal(z,b[off:off+a.Bytes]){t.Fatal("exact payload")};if a.Bytes>0{if z,e:=ReadHDF5VLenValue(ctx,r,d,int64(i),a.Bytes-1);e==nil||z!=nil{t.Fatal("value budget")}}else if a.Heap==0{nils++}else{empty++};wire+=a.Bytes;values++
  }
  if z,e:=build(1<<20,d.ValueBytes-1,2000,2000);e==nil||z!=nil{t.Fatal("total value budget")};if z,e:=build(1<<20,1<<20,len(d.Values)-1,2000);e==nil||z!=nil{t.Fatal("descriptor count budget")};if z,e:=build(1<<20,1<<20,2000,d.HeapObjects-1);e==nil||z!=nil{t.Fatal("heap object count budget")}
  for i,v:=range d.Values{if v.Bytes>0{bad:=append([]byte(nil),b...);bad[v.Offset]^=1;if z,e:=ReadHDF5VLenValue(ctx,bytes.NewReader(bad),d,int64(i),v.Bytes);e==nil||z!=nil{t.Fatal("changed heap payload")};break}}
  files++
 }}
 if files!=10||values!=4490||wire!=1011536||nils!=12||empty!=338{t.Fatal("inventory",files,values,wire,nils,empty)};t.Logf("actual files=%d values=%d physical=%d nil=%d stored empty=%d",files,values,wire,nils,empty)
}

func TestHDF5Ragged4535(t *testing.T){
 type row struct{Study int;File,FileSHA,Mode,Endian,OffsetSHA,ValuesSHA,NilSHA string;Rows,LogicalBytes,OffsetBytes,NilBitmapBytes int64}
 var m struct{Rows []row};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4534/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();var rows,wire,queries int64
 for _,q:=range m.Rows{env:="ZS4529_INPUT";if q.Study==4532{env="ZS4532_INPUT"};b,e:=os.ReadFile(filepath.Join(os.Getenv(env),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);d,e:=BuildHDF5VLenDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,2<<20,2000,100,2000);if e!=nil{t.Fatal(e)}
  total:=q.LogicalBytes+q.OffsetBytes+q.NilBitmapBytes;full,e:=ReadHDF5VLenRaggedRows(ctx,r,d,0,q.Rows,q.Rows,total);if e!=nil{t.Fatal(q.File,e)};if sha256.Sum256(full.Offsets)!=id(q.OffsetSHA)||sha256.Sum256(full.Values)!=id(q.ValuesSHA)||sha256.Sum256(full.NilDescriptor)!=id(q.NilSHA)||full.Rows!=q.Rows{t.Fatal("external canonical buffers",q.File)}
  for j:=int64(0);j<32;j++{start:=(j*29+j*j*7)%q.Rows;n:=min(1+j%21,q.Rows-start);z,e:=ReadHDF5VLenRaggedRows(ctx,r,d,start,n,n,total);if e!=nil{t.Fatal("selected",e)};first,last:=int64(binary.LittleEndian.Uint64(full.Offsets[start*8:])),int64(binary.LittleEndian.Uint64(full.Offsets[(start+n)*8:]));unit:=int64(full.ElementBytes);if !bytes.Equal(z.Values,full.Values[first*unit:last*unit]){t.Fatal("selected values",q.File,j)}
   for k:=int64(0);k<=n;k++{if binary.LittleEndian.Uint64(z.Offsets[k*8:])!=binary.LittleEndian.Uint64(full.Offsets[(start+k)*8:])-uint64(first){t.Fatal("selected offset")};if k<n&&(z.NilDescriptor[k/8]>>uint(k%8)&1)!=(full.NilDescriptor[(start+k)/8]>>uint((start+k)%8)&1){t.Fatal("nil provenance")}}
   queries++
  }
  if z,e:=ReadHDF5VLenRaggedRows(ctx,r,d,0,q.Rows,q.Rows,total-1);e==nil||z!=nil{t.Fatal("buffer budget")};if z,e:=ReadHDF5VLenRaggedRows(ctx,r,d,0,q.Rows,q.Rows-1,total);e==nil||z!=nil{t.Fatal("row budget")}
  rows+=q.Rows;wire+=q.LogicalBytes
 }
 if rows!=4490||wire!=1011536||queries!=320{t.Fatal("inventory")};t.Logf("actual Arrow-compatible rows=%d logical bytes=%d exact selected ranges=%d",rows,wire,queries)
}
