package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestHDF5UserblockPhysical(t *testing.T){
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
