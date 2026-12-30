package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath")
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
