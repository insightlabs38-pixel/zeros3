package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath")
type hdfExternal4527Read struct{r *bytes.Reader;read int64}
func(r *hdfExternal4527Read) ReadAt(b []byte,o int64)(int,error){n,e:=r.r.ReadAt(b,o);r.read+=int64(n);return n,e}
func TestHDF5External4527(t *testing.T){
 type raw struct{Name,SHA string;Bytes int64};type row struct{Folder,FileSHA,ValueSHA string;LogicalBytes int64;Sources []raw;Segments []struct{Name string;Offset int64;Reserved uint64}}
 type refPart struct{Name,PhysicalSHA string;LogicalOffset,SourceOffset,Bytes,PhysicalBytes,ZeroBytes int64;Pages []string}
 var p struct{Rows []row};var q struct{Rows []struct{Folder,ValueSHA string;Parts []refPart}}
 read:=func(path string)[]byte{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return b};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4525/out/result.json"),&p);e!=nil{t.Fatal(e)};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/4526/out/result.json"),&q);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();files,parts:=0,0;var selected,physical,zeros int64
 for i,r:=range p.Rows{ref:=q.Rows[i];if ref.Folder!=r.Folder{t.Fatal("reference")};folder:=filepath.Join(os.Getenv("ZS4525_INPUT"),r.Folder);b:=read(filepath.Join(folder,"source.h5"));wh:=id(r.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")}
  sources:=map[string]HDF5ExternalSource{};original:=map[string][]byte{};counters:=map[string]*hdfExternal4527Read{};var budget int64
  for _,s:=range r.Sources{z:=read(filepath.Join(folder,s.Name));if int64(len(z))!=s.Bytes||sha256.Sum256(z)!=id(s.SHA){t.Fatal("raw source")};counter:=&hdfExternal4527Read{r:bytes.NewReader(z)};sources[s.Name]=HDF5ExternalSource{counter,s.Bytes,id(s.SHA)};original[s.Name]=z;counters[s.Name]=counter;budget+=s.Bytes}
  build:=func(s map[string]HDF5ExternalSource,maxSource int64,maxPages int)(*HDF5ExternalPhysicalDirectory,error){return BuildHDF5ExternalPhysicalDirectory(ctx,bytes.NewReader(b),int64(len(b)),wh,"weather",s,int64(len(b)),1<<20,1<<20,maxSource,1024,20,1000,1000,maxPages)}
  d,e:=build(sources,budget,1000);if e!=nil{t.Fatal(r.Folder,e)};if d.SourceSHA!=wh||d.LogicalBytes!=r.LogicalBytes||len(d.Parts)!=len(ref.Parts){t.Fatal("directory")};assembled:=make([]byte,d.LogicalBytes)
  for i,p:=range d.Parts{v:=ref.Parts[i];if p.Name!=v.Name||p.LogicalOffset!=v.LogicalOffset||p.SourceOffset!=v.SourceOffset||p.Bytes!=v.Bytes||p.PhysicalBytes!=v.PhysicalBytes||len(p.Physical.Pages)!=len(v.Pages){t.Fatal("segment receipt",r.Folder,i)};for j,x:=range v.Pages{if p.Physical.Pages[j]!=id(x){t.Fatal("segment page")}};copy(assembled[p.LogicalOffset:p.LogicalOffset+p.PhysicalBytes],original[p.Name][p.SourceOffset:p.SourceOffset+p.PhysicalBytes]);zeros+=v.ZeroBytes;parts++}
  if sha256.Sum256(assembled)!=id(r.ValueSHA){t.Fatal("external exact semantics")};for j:=0;j<64;j++{off:=(int64(j)*173+int64(j*j*59))%d.LogicalBytes;n:=min(int64(177+j*13),d.LogicalBytes-off);if j==0{off,n=4187,87};if j==1{off,n=d.LogicalBytes-321,321};for _,x:=range counters{x.read=0};z,e:=ReadHDF5ExternalPhysicalRange(ctx,d,off,n,n,4096);if e!=nil||!bytes.Equal(z,assembled[off:off+n]){t.Fatal("selected",r.Folder,j,e)};var read int64;for _,x:=range counters{read+=x.read;x.read=0};if read>0{if z,e:=ReadHDF5ExternalPhysicalRange(ctx,d,off,n,n,read-1);e==nil||z!=nil{t.Fatal("budget")};for _,x:=range counters{if x.read!=0{t.Fatal("budget preflight made read")}}};selected+=n;physical+=read}
  if z,e:=build(map[string]HDF5ExternalSource{},budget,1000);e==nil||z!=nil{t.Fatal("missing explicit source")};if z,e:=build(sources,budget-1,1000);e==nil||z!=nil{t.Fatal("source budget")};if z,e:=build(sources,budget,1);e==nil||z!=nil{t.Fatal("page budget")}
  first:=d.Parts[0];s:=sources[first.Name];bad:=append([]byte(nil),original[first.Name]...);bad[first.SourceOffset]^=1;s.Reader=bytes.NewReader(bad);d.Bindings[first.Name]=s;if z,e:=ReadHDF5ExternalPhysicalRange(ctx,d,0,1,1,1024);e==nil||z!=nil{t.Fatal("changed physical page")};sources[first.Name]=s;if z,e:=build(sources,budget,1000);e==nil||z!=nil{t.Fatal("raw source changed")};files++
 }
 if files!=6||parts!=18||zeros!=642{t.Fatal("inventory",files,parts,zeros)};t.Logf("actual files=%d parts=%d zero tail=%d selected=%d read=%d",files,parts,zeros,selected,physical)
}
